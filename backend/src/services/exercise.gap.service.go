package services

import (
	"errors"
	"math/rand"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"termorize/src/ai"
	"termorize/src/data/db"
	"termorize/src/enums"
	"termorize/src/integrations/openrouter"
	"termorize/src/logger"
	"termorize/src/models"

	"golang.org/x/text/unicode/norm"
	"gorm.io/gorm"
)

const (
	gapTypedKnowledge    = 70
	maxGapOptionRunes    = 80
	maxGapPromptExamples = 8
)

var (
	ErrGapGenerationFailed = errors.New("fill the gap generation failed")
	ErrInvalidGapAnswer    = errors.New("invalid fill the gap option")
	gapBoundary            = regexp.MustCompile(`(^|[^\pL\pN\pM])___([^\pL\pN\pM]|$)`)
	gapLetter              = regexp.MustCompile(`\pL`)
	gapInvalidChars        = regexp.MustCompile(`[\pC\p{Zl}\p{Zp}]`)
)

func gapWords(v *models.Vocabulary) (*models.Word, *models.Word) {
	if v.User == nil || v.Translation == nil || v.Translation.Original == nil || v.Translation.Translation == nil {
		return nil, nil
	}
	language := v.User.Settings.MainLearningLanguage
	word, translation := v.Translation.Original, v.Translation.Translation
	if translation.Language == language {
		word, translation = translation, word
	}
	if word.Language != language || !enums.IsSupportedLanguage(language) || !validGapOption(word.Word) {
		return nil, nil
	}
	return word, translation
}

func gapMode(progress models.ProgressEntries) enums.ExerciseType {
	for _, entry := range progress {
		if entry.Type == enums.KnowledgeTypeTranslation && entry.Knowledge >= gapTypedKnowledge {
			return enums.ExerciseTypeGapTyped
		}
	}
	return enums.ExerciseTypeGapChoice
}

func addGapCandidate(options map[enums.ExerciseType][]exerciseChoiceCandidate, vocabulary *models.Vocabulary) {
	if word, _ := gapWords(vocabulary); word != nil {
		options[gapMode(vocabulary.Progress)] = []exerciseChoiceCandidate{{VocabularyID: vocabulary.ID}}
	}
}

func newGapState(gap *models.WordGap, word *models.Word, mode enums.ExerciseType) *models.GapState {
	state := &models.GapState{Answer: word.Word, Language: word.Language, Sentence: gap.Sentence, Options: []string{}}
	if mode == enums.ExerciseTypeGapChoice {
		state.Options = append([]string{word.Word}, gap.Distractors...)
		rand.Shuffle(len(state.Options), func(i, j int) { state.Options[i], state.Options[j] = state.Options[j], state.Options[i] })
	}
	return state
}

func gapSentenceKey(sentence string, language enums.Language) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r) || r == '_' {
			return r
		}
		return -1
	}, normalizeGapAnswer(sentence, language))
}

// Keep the learner lock until the exercise snapshot commits. The same word
// can occur in several translations, in both clients and in either answer mode.
func lockGapHistory(tx *gorm.DB, userID uint, word *models.Word) error {
	return tx.Exec("SELECT pg_advisory_xact_lock(?, hashtext(?))", userID, word.ID.String()).Error
}

func nextWordGap(tx *gorm.DB, userID uint, word, translation *models.Word) (*models.WordGap, error) {
	var previous []string
	if err := tx.Raw(`
		SELECT gap_state->>'sentence' FROM exercises
		WHERE user_id = ? AND gap_state IS NOT NULL
		  AND gap_state->>'language' = ? AND gap_state->>'answer' = ?
		ORDER BY created_at DESC, id DESC
	`, userID, word.Language, word.Word).Scan(&previous).Error; err != nil {
		return nil, err
	}

	seen := make(map[string]bool, len(previous))
	var examples []string
	for _, sentence := range previous {
		key := gapSentenceKey(sentence, word.Language)
		if !seen[key] && len(examples) < maxGapPromptExamples {
			examples = append(examples, sentence)
		}
		seen[key] = true
	}

	load := func() (*models.WordGap, error) {
		var variants []models.WordGap
		if err := tx.Where("word_id = ? AND translation_word_id = ?", word.ID, translation.ID).
			Order("created_at, sentence").Find(&variants).Error; err != nil {
			return nil, err
		}
		for i := range variants {
			gap := &variants[i]
			key := gapSentenceKey(gap.Sentence, word.Language)
			if seen[key] {
				continue
			}
			if validGapContent(word, &openrouter.GeneratedGap{Sentence: gap.Sentence, Distractors: gap.Distractors}) {
				return gap, nil
			}
			seen[key] = true
		}
		return nil, nil
	}
	if gap, err := load(); err != nil || gap != nil {
		return gap, err
	}

	// Only cache misses wait for another learner's in-flight generation.
	key := "word-gap:" + word.ID.String() + ":" + translation.ID.String()
	if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtext(?))", key).Error; err != nil {
		return nil, err
	}
	if gap, err := load(); err != nil || gap != nil {
		return gap, err
	}
	client, setting, err := openrouter.ClientFor(ai.GapGeneration)
	if err != nil {
		return nil, err
	}
	generated, err := generateValidatedGap(word, translation, client, examples, seen)
	if err != nil {
		return nil, err
	}
	gap := &models.WordGap{
		WordID: word.ID, TranslationWordID: translation.ID, Model: setting.Model,
		Sentence: generated.Sentence, Distractors: generated.Distractors,
	}
	return gap, tx.Create(gap).Error
}

func generateValidatedGap(word, translation *models.Word, client openrouter.Client, examples []string, seen map[string]bool) (*openrouter.GeneratedGap, error) {
	target := openrouter.GapTarget{
		Answer: word.Word, Language: word.Language.DisplayName(), Idiom: word.Type == enums.TypeIdiom,
		Translation: translation.Word, TranslationLanguage: translation.Language.DisplayName(),
		PreviousSentences: examples,
	}
	gap, err := client.GenerateGap(target)
	if err != nil || gap == nil {
		return nil, errors.Join(ErrGapGenerationFailed, err)
	}
	if seen[gapSentenceKey(gap.Sentence, word.Language)] {
		// The first attempt may have repeated an older sentence outside the prompt window.
		target.PreviousSentences = append([]string{gap.Sentence}, examples...)
		gap, err = client.GenerateGap(target)
		if err != nil || gap == nil {
			return nil, errors.Join(ErrGapGenerationFailed, err)
		}
	}
	gap.Sentence = strings.TrimSpace(gap.Sentence)
	for i, option := range gap.Distractors {
		gap.Distractors[i] = strings.TrimSpace(option)
	}
	if !validGapContent(word, gap) || seen[gapSentenceKey(gap.Sentence, word.Language)] {
		return nil, ErrGapGenerationFailed
	}
	valid, err := client.ValidateGap(target, *gap)
	if err != nil || !valid {
		return nil, errors.Join(ErrGapGenerationFailed, err)
	}
	completed := strings.Replace(gap.Sentence, models.GapMarker, word.Word, 1)
	language, supported, err := DetectLanguage(completed)
	if err != nil || !supported || language != word.Language {
		return nil, errors.Join(ErrGapGenerationFailed, err)
	}
	return gap, nil
}

func validGapOption(s string) bool {
	return utf8.RuneCountInString(s) <= maxGapOptionRunes && gapLetter.MatchString(s) &&
		!strings.Contains(s, "_") && !gapInvalidChars.MatchString(s)
}

func normalizeGapAnswer(s string, language enums.Language) string {
	s = norm.NFC.String(strings.Join(strings.Fields(s), " "))
	s = strings.ReplaceAll(s, "’", "'")
	if language == enums.LanguageTr {
		s = strings.ToLowerSpecial(unicode.TurkishCase, s)
	}
	return normalizeAnswer(s)
}

func validGapContent(word *models.Word, gap *openrouter.GeneratedGap) bool {
	sentence := gap.Sentence
	if utf8.RuneCountInString(sentence) > maxDescriptionRunes || gapInvalidChars.MatchString(sentence) ||
		strings.Count(sentence, "_") != len(models.GapMarker) || !gapBoundary.MatchString(sentence) ||
		!gapLetter.MatchString(sentence) || len(gap.Distractors) != choiceExerciseVocabularyCount-1 {
		return false
	}
	answer := normalizeGapAnswer(word.Word, word.Language)
	if descriptionMentionsAnswer(normalizeGapAnswer(sentence, word.Language), answer) {
		return false
	}
	seen := map[string]bool{answer: true}
	for _, option := range gap.Distractors {
		normalized := normalizeGapAnswer(option, word.Language)
		if !validGapOption(option) || seen[normalized] || descriptionMentionsAnswer(normalized, answer) {
			return false
		}
		seen[normalized] = true
	}
	return true
}

func replaceUnavailableGap(tx, pending *gorm.DB, exercise PendingExercise, generationFailed bool) error {
	var stored models.Exercise
	if err := pending.Take(&stored).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	} else if err != nil {
		return err
	}
	result := pending.Delete(&models.Exercise{})
	if result.Error != nil || result.RowsAffected == 0 || stored.ScheduledFor == nil {
		return result.Error
	}
	_, err := createReplacementPendingExerciseWithConfig(tx, exercise.UserID, *stored.ScheduledFor, false, generationFailed)
	return err
}

func PreparePendingGap(exercise PendingExercise) (*models.GapState, error) {
	vocabulary, err := loadExerciseVocabulary(exercise.VocabularyID)
	if err != nil {
		return nil, err
	}
	if vocabulary.UserID != exercise.UserID || !exercise.ExerciseType.IsGap() {
		return nil, ErrExerciseNotFound
	}
	var state *models.GapState
	err = db.DB.Transaction(func(tx *gorm.DB) error {
		pending := tx.Model(&models.Exercise{}).
			Where("id = ? AND type = ? AND status = ?", exercise.ExerciseID, exercise.ExerciseType, enums.ExerciseStatusPending).
			Where("id IN (?)", tx.Model(&models.ExerciseVocabulary{}).Select("exercise_id").
				Where("vocabulary_id = ? AND is_correct", vocabulary.ID)).Session(&gorm.Session{})
		if !slices.Contains(vocabulary.User.Settings.TelegramExerciseTypes, gapMode(vocabulary.Progress)) {
			return replaceUnavailableGap(tx, pending, exercise, false)
		}
		word, translation := gapWords(vocabulary)
		var gap *models.WordGap
		var prepared *models.GapState
		if word != nil {
			if err := lockGapHistory(tx, exercise.UserID, word); err != nil {
				return err
			}
			var stored models.Exercise
			if err := pending.Select("gap_state").Take(&stored).Error; errors.Is(err, gorm.ErrRecordNotFound) {
				return nil
			} else if err != nil {
				return err
			}
			// A send retry still belongs to the same exercise, including button order.
			if prior := stored.GapState; prior != nil && prior.Language == word.Language && prior.Answer == word.Word &&
				gapMode(vocabulary.Progress) == exercise.ExerciseType {
				prepared = prior
			} else {
				gap, err = nextWordGap(tx, exercise.UserID, word, translation)
				if err != nil && !errors.Is(err, ErrGapGenerationFailed) {
					return err
				}
			}
		}
		if word == nil || err != nil {
			// Keep the scheduled slot and target. The next runner tick delivers a translation instead.
			fallback := enums.ExerciseTypeBasicDirect
			if vocabulary.Translation.Original.Language == vocabulary.User.Settings.MainLearningLanguage {
				fallback = enums.ExerciseTypeBasicReversed
			}
			if err != nil {
				logger.L().Warnw("replacing unavailable gap exercise", "exercise_id", exercise.ExerciseID, "error", err)
			}
			if !slices.Contains(vocabulary.User.Settings.TelegramExerciseTypes, fallback) {
				return replaceUnavailableGap(tx, pending, exercise, err != nil)
			}
			return pending.Updates(map[string]any{"type": fallback, "gap_state": nil}).Error
		}
		current, err := refreshExerciseTarget(tx, vocabulary, nil)
		if errors.Is(err, ErrNoExerciseTypeAvailable) {
			return nil
		}
		if err != nil {
			return err
		}
		if current.User.Settings.MainLearningLanguage != word.Language {
			return nil
		}
		mode := gapMode(current.Progress)
		if !slices.Contains(current.User.Settings.TelegramExerciseTypes, mode) {
			return replaceUnavailableGap(tx, pending, exercise, false)
		}
		if prepared == nil {
			prepared = newGapState(gap, word, mode)
		} else if mode != exercise.ExerciseType {
			return nil
		}
		// A settings change may have cancelled even a previously prepared delivery.
		saved := pending.Updates(models.Exercise{Type: mode, GapState: prepared})
		if saved.Error == nil && saved.RowsAffected > 0 {
			state = prepared
		}
		return saved.Error
	})
	return state, err
}
