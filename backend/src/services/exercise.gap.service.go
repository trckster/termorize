package services

import (
	"errors"
	"math/rand"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"termorize/src/config"
	"termorize/src/data/db"
	"termorize/src/enums"
	"termorize/src/integrations/openrouter"
	"termorize/src/logger"
	"termorize/src/models"

	"golang.org/x/text/unicode/norm"
	"gorm.io/gorm"
)

const (
	gapTypedKnowledge = 70
	maxGapOptionRunes = 80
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

func getOrCreateWordGap(word, translation *models.Word) (*models.WordGap, error) {
	var gap models.WordGap
	load := func(conn *gorm.DB) error {
		err := conn.Where("word_id = ? AND translation_word_id = ?", word.ID, translation.ID).Take(&gap).Error
		if err == nil && !validGapContent(word, &openrouter.GeneratedGap{Sentence: gap.Sentence, Distractors: gap.Distractors}) {
			return ErrGapGenerationFailed
		}
		return err
	}
	if err := load(db.DB); err == nil {
		return &gap, nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	err := db.DB.Transaction(func(tx *gorm.DB) error {
		key := "word-gap:" + word.ID.String() + ":" + translation.ID.String()
		if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtext(?))", key).Error; err != nil {
			return err
		}
		if err := load(tx); !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		generated, err := generateValidatedGap(word, translation, openrouter.NewClient())
		if err != nil {
			return err
		}
		gap = models.WordGap{
			WordID: word.ID, TranslationWordID: translation.ID, Model: config.GetOpenRouterModel(),
			Sentence: generated.Sentence, Distractors: generated.Distractors,
		}
		return tx.Create(&gap).Error
	})
	return &gap, err
}

func generateValidatedGap(word, translation *models.Word, client openrouter.Client) (*openrouter.GeneratedGap, error) {
	target := openrouter.GapTarget{
		Answer: word.Word, Language: word.Language.DisplayName(), Idiom: word.Type == enums.TypeIdiom,
		Translation: translation.Word, TranslationLanguage: translation.Language.DisplayName(),
	}
	gap, err := client.GenerateGap(target)
	if err != nil || gap == nil {
		return nil, errors.Join(ErrGapGenerationFailed, err)
	}
	gap.Sentence = strings.TrimSpace(gap.Sentence)
	for i, option := range gap.Distractors {
		gap.Distractors[i] = strings.TrimSpace(option)
	}
	if !validGapContent(word, gap) {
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

// A learner can change settings or finish another question while AI content is generated.
func currentGapMode(tx *gorm.DB, vocabulary *models.Vocabulary, language enums.Language, collection bool) (enums.ExerciseType, error) {
	var current models.Vocabulary
	err := tx.Select("id", "user_id", "progress", "mastered_at").
		Preload("User", func(tx *gorm.DB) *gorm.DB { return tx.Select("id", "settings") }).
		Where("id = ? AND user_id = ? AND deleted_at IS NULL", vocabulary.ID, vocabulary.UserID).Take(&current).Error
	if errors.Is(err, gorm.ErrRecordNotFound) && collection {
		return "", ErrCollectionPracticeVocabularyUnavailable
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", errNoExerciseTypeAvailable
	}
	if err != nil {
		return "", err
	}
	if current.User == nil || (!collection && current.MasteredAt != nil) {
		return "", errNoExerciseTypeAvailable
	}
	if current.User.Settings.MainLearningLanguage != language {
		return "", nil
	}
	return gapMode(current.Progress), nil
}

func PreparePendingGap(exercise PendingExercise) (*models.GapState, error) {
	vocabulary, err := loadExerciseVocabulary(exercise.VocabularyID)
	if err != nil {
		return nil, err
	}
	if vocabulary.UserID != exercise.UserID || !exercise.ExerciseType.IsGap() {
		return nil, ErrExerciseNotFound
	}
	pending := db.DB.Model(&models.Exercise{}).
		Where("id = ? AND type = ? AND status = ?", exercise.ExerciseID, exercise.ExerciseType, enums.ExerciseStatusPending).
		Where("id IN (?)", db.DB.Model(&models.ExerciseVocabulary{}).Select("exercise_id").
			Where("vocabulary_id = ? AND is_correct", vocabulary.ID))
	word, translation := gapWords(vocabulary)
	var gap *models.WordGap
	if word != nil {
		gap, err = getOrCreateWordGap(word, translation)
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
		return nil, pending.Updates(map[string]any{"type": fallback, "gap_state": nil}).Error
	}
	mode, err := currentGapMode(db.DB, vocabulary, word.Language, false)
	if errors.Is(err, errNoExerciseTypeAvailable) || (err == nil && mode == "") {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	state := newGapState(gap, word, mode)
	saved := pending.Updates(models.Exercise{Type: mode, GapState: state})
	if saved.Error != nil || saved.RowsAffected == 0 {
		return nil, saved.Error
	}
	return state, nil
}
