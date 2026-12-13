package services

import (
	"errors"
	"math/rand"
	"slices"
	"strings"
	"termorize/src/data/db"
	"termorize/src/enums"
	"termorize/src/models"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type RandomExerciseResult struct {
	ExerciseID                   uuid.UUID
	Type                         enums.ExerciseType
	QuestionWord                 string
	Language                     enums.Language
	AnswerLanguage               enums.Language
	QuestionWordID               *uuid.UUID
	AudioWordID                  *uuid.UUID
	Options                      []string
	Cards                        []ExerciseMatchCard
	Description                  string
	ShowIgnoreLanguageSuggestion bool
}

func CreateRandomExercise(userID uint) (*RandomExerciseResult, error) {
	return createRandomExerciseOfTypes(userID, nil, false)
}

func CreateRandomExerciseExcludingAudio(userID uint) (*RandomExerciseResult, error) {
	return createRandomExerciseOfTypes(userID, nil, true)
}

// CreateRandomExerciseOfTypes creates an exercise using only the requested
// concrete types. Selection between the available requested types is random.
func CreateRandomExerciseOfTypes(userID uint, exerciseTypes ...enums.ExerciseType) (*RandomExerciseResult, error) {
	if len(exerciseTypes) == 0 {
		return nil, ErrNoExerciseTypeAvailable
	}

	return createRandomExerciseOfTypes(userID, exerciseTypes, false)
}

var errGeneratedExerciseUnavailable = errors.New("generated exercise unavailable")

func createRandomExerciseOfTypes(userID uint, exerciseTypes []enums.ExerciseType, excludeAudio bool) (*RandomExerciseResult, error) {
	var ids []uuid.UUID
	var err error
	if len(exerciseTypes) > 0 {
		ids, err = getEligibleVocabularyIDs(userID, 64)
	} else {
		ids, err = exerciseCandidateIDs(db.DB, userID, 64, candidateFilter{excludeAudio: excludeAudio})
	}
	if err != nil {
		return nil, err
	}

	generationFailures := 0
	for _, id := range ids {
		result, createErr := createRandomExerciseForVocabulary(userID, id, exerciseTypes, excludeAudio, generationFailures >= 3)
		if !errors.Is(createErr, ErrNoExerciseTypeAvailable) {
			return result, createErr
		}
		if errors.Is(createErr, errGeneratedExerciseUnavailable) {
			generationFailures++
		}
	}
	if len(exerciseTypes) == 0 {
		// The last eligible word may have been mastered or deleted during generation.
		remaining, err := getEligibleVocabularyIDs(userID, 1)
		if err != nil {
			return nil, err
		}
		if len(remaining) > 0 {
			return nil, ErrNoExerciseTypeAvailable
		}
	}
	if len(ids) == 0 || len(exerciseTypes) == 0 {
		hasVocabulary, err := userHasVocabulary(userID)
		if err != nil {
			return nil, err
		}
		if hasVocabulary {
			return nil, ErrAllVocabularyMastered
		}
	}
	return nil, ErrNoVocabularyForExercise
}

func userHasVocabulary(userID uint) (bool, error) {
	var count int64

	err := db.DB.
		Model(&models.Vocabulary{}).
		Where("user_id = ?", userID).
		Where("deleted_at IS NULL").
		Count(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func createRandomExerciseForVocabulary(userID uint, vocabularyID uuid.UUID, requestedTypes []enums.ExerciseType, excludeAudio, excludeGenerated bool) (*RandomExerciseResult, error) {
	vocabulary, err := loadExerciseVocabulary(vocabularyID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNoExerciseTypeAvailable
	}
	if err != nil {
		return nil, err
	}
	enabled := requestedTypes
	if len(enabled) == 0 {
		enabled = vocabulary.User.Settings.QuizExerciseTypes
	}
	includeMatch := slices.Contains(enabled, enums.ExerciseTypeMatchPairs)
	available, err := buildExerciseOptionsByTypeWithDB(db.DB, userID, vocabulary, includeMatch, enabled)
	if err != nil {
		return nil, err
	}
	if excludeGenerated {
		removeGeneratedOptions(available)
	}
	return createWebExercise(userID, vocabulary, nil, available, requestedTypes, excludeAudio)
}

func removeGeneratedOptions(available map[enums.ExerciseType][]exerciseChoiceCandidate) {
	for kind := range available {
		if kind.IsGap() || isDescriptionExerciseType(kind) {
			delete(available, kind)
		}
	}
}

// Generation can outlast a settings change, deletion or another answer. Only
// lock the refreshed target once the network calls have finished.
func refreshExerciseTarget(tx *gorm.DB, vocabulary *models.Vocabulary, collectionID *uuid.UUID) (*models.Vocabulary, error) {
	query := eligibleVocabularyQuery(tx, vocabulary.UserID)
	if collectionID != nil {
		if _, err := getAccessibleCollection(tx, vocabulary.UserID, *collectionID); err != nil {
			return nil, err
		}
		query = tx.Model(&models.Vocabulary{}).
			Joins("JOIN collection_translations ct ON ct.translation_id = vocabulary.translation_id AND ct.collection_id = ?", *collectionID).
			Where("user_id = ? AND deleted_at IS NULL", vocabulary.UserID)
	}
	var current models.Vocabulary
	err := query.Clauses(clause.Locking{Strength: "SHARE"}).
		Select("id", "user_id", "progress").
		Preload("User", func(tx *gorm.DB) *gorm.DB { return tx.Select("id", "settings") }).
		Where("vocabulary.id = ? AND vocabulary.translation_id = ?", vocabulary.ID, vocabulary.TranslationID).Take(&current).Error
	if errors.Is(err, gorm.ErrRecordNotFound) || (err == nil && current.User == nil) {
		if collectionID != nil {
			return nil, ErrCollectionPracticeVocabularyUnavailable
		}
		return nil, ErrNoExerciseTypeAvailable
	}
	return &current, err
}

func createWebExercise(
	userID uint,
	vocabulary *models.Vocabulary,
	collection *models.Collection,
	available map[enums.ExerciseType][]exerciseChoiceCandidate,
	requested []enums.ExerciseType,
	excludeAudio bool,
) (*RandomExerciseResult, error) {
	selectType := func() (enums.ExerciseType, []exerciseChoiceCandidate, error) {
		if len(requested) > 0 {
			return selectRequestedExerciseTypeAndOptions(available, requested)
		}
		return selectWeightedExerciseType(available, vocabulary.User.Settings.QuizExerciseTypes, excludeAudio, false)
	}
	exerciseType, options, err := selectType()
	if err != nil {
		return nil, err
	}

	var description string
	if isDescriptionExerciseType(exerciseType) {
		word, translation := vocabulary.Translation.Original, vocabulary.Translation.Translation
		if isReversedExerciseType(exerciseType) {
			word, translation = translation, word
		}
		var generated *models.WordDescription
		generated, err = GetOrCreateWordDescription(word.ID, translation.ID)
		if err == nil {
			description = generated.Description
		}
	}
	if err != nil && len(requested) > 0 {
		return nil, err
	}
	generationFailed := err != nil
	if isMatchPairsExerciseType(exerciseType) {
		return createRandomMatchPairsExercise(userID, options)
	}
	questionWord, language, answerLanguage, err := buildExerciseQuestionData(vocabulary, exerciseType)
	if err != nil {
		return nil, err
	}
	exercise := models.Exercise{Status: enums.ExerciseStatusInProgress, UserID: userID}
	if collection != nil {
		exercise.PracticeCollectionID = &collection.ID
		exercise.PracticeCollectionTitle = &collection.Title
	}
	showIgnoreLanguageSuggestion := false
	err = db.DB.Transaction(func(tx *gorm.DB) error {
		var gap *models.WordGap
		var target *models.Word
		if exerciseType.IsGap() {
			var translation *models.Word
			target, translation = gapWords(vocabulary)
			if err := lockGapHistory(tx, userID, target); err != nil {
				return err
			}
			gap, err = nextWordGap(tx, userID, target, translation)
			if err != nil && (len(requested) > 0 || !errors.Is(err, ErrGapGenerationFailed)) {
				return err
			}
			generationFailed = err != nil
		}
		needsFallback := generationFailed
		if exerciseType.IsGap() || generationFailed {
			current, refreshErr := refreshExerciseTarget(tx, vocabulary, exercise.PracticeCollectionID)
			if refreshErr != nil {
				return refreshErr
			}
			if !generationFailed {
				mode := gapMode(current.Progress)
				needsFallback = current.User.Settings.MainLearningLanguage != target.Language ||
					(len(requested) > 0 && !slices.Contains(requested, mode)) ||
					(len(requested) == 0 && !slices.Contains(current.User.Settings.QuizExerciseTypes, mode))
				if !needsFallback {
					exerciseType = mode
					exercise.GapState = newGapState(gap, target, mode)
					questionWord, language, answerLanguage = gap.Sentence, target.Language, target.Language
				}
			}
		} else if isDescriptionExerciseType(exerciseType) {
			eligible, eligibilityErr := lockDescriptionEligibility(tx, userID, language, exerciseType, len(requested) == 0)
			if eligibilityErr != nil {
				return eligibilityErr
			}
			if eligible {
				questionWord, answerLanguage = "", language
			} else {
				needsFallback = true
			}
		}
		if needsFallback {
			if len(requested) > 0 {
				return ErrNoExerciseTypeAvailable
			}
			return errGeneratedExerciseUnavailable
		}
		now := time.Now().UTC()
		exercise.StartedAt = &now
		exercise.Type, exercise.Description = exerciseType, description
		if err := tx.Create(&exercise).Error; err != nil {
			return err
		}
		if err := createExerciseVocabularyLinks(tx, exercise.ID, vocabulary.ID, options); err != nil {
			return err
		}
		showIgnoreLanguageSuggestion, err = reserveLanguageSuggestionForExerciseWithDB(tx, userID, exerciseType, language)
		return err
	})
	if errors.Is(err, errGeneratedExerciseUnavailable) {
		// Rebuild options after the network call. The target, distractors or preferences may have changed.
		result, retryErr := retryWithoutGeneration(userID, vocabulary, collection, excludeAudio)
		if collection == nil && errors.Is(retryErr, ErrNoExerciseTypeAvailable) {
			return nil, errors.Join(retryErr, errGeneratedExerciseUnavailable)
		}
		return result, retryErr
	}
	if err != nil {
		return nil, err
	}

	resultOptions := collectExerciseOptionLabels(options)
	if exercise.GapState != nil {
		resultOptions = exercise.GapState.Options
	} else if isCharacterExerciseType(exerciseType) {
		resultOptions = ShuffledAnswerCharacters(options[0].AnswerWord)
	}
	var questionWordID, audioWordID *uuid.UUID
	if !exerciseType.IsGap() && !isDescriptionExerciseType(exerciseType) && !isMatchPairsExerciseType(exerciseType) {
		wordID := vocabulary.Translation.Original.ID
		if isReversedExerciseType(exerciseType) {
			wordID = vocabulary.Translation.Translation.ID
		}
		if isAudioExerciseType(exerciseType) {
			audioWordID = &wordID
		} else {
			questionWordID = &wordID
		}
	}
	return &RandomExerciseResult{
		ExerciseID:                   exercise.ID,
		Type:                         exerciseType,
		QuestionWord:                 questionWord,
		Language:                     language,
		AnswerLanguage:               answerLanguage,
		QuestionWordID:               questionWordID,
		AudioWordID:                  audioWordID,
		Options:                      resultOptions,
		Description:                  description,
		ShowIgnoreLanguageSuggestion: showIgnoreLanguageSuggestion,
	}, nil
}

func reserveLanguageSuggestionForExerciseWithDB(conn *gorm.DB, userID uint, exerciseType enums.ExerciseType, language enums.Language) (bool, error) {
	family := ""
	if isAudioExerciseType(exerciseType) {
		family = ExerciseLanguageSuggestionFamilyAudio
	} else if isDescriptionExerciseType(exerciseType) {
		family = ExerciseLanguageSuggestionFamilyDescription
	} else {
		return false, nil
	}
	return reserveExerciseLanguageSuggestionWithDB(conn, userID, family, language)
}

func retryWithoutGeneration(userID uint, vocabulary *models.Vocabulary, collection *models.Collection, excludeAudio bool) (*RandomExerciseResult, error) {
	if collection == nil {
		return createRandomExerciseForVocabulary(userID, vocabulary.ID, nil, excludeAudio, true)
	}
	current, ids, err := loadPracticeTarget(userID, collection.ID, vocabulary.ID)
	if err != nil {
		return nil, err
	}
	available, err := buildCollectionPracticeOptionsByType(userID, current, ids)
	if err != nil {
		return nil, err
	}
	removeGeneratedOptions(available)
	return createWebExercise(userID, current, collection, available, nil, excludeAudio)
}

func selectRequestedExerciseTypeAndOptions(availableTypes map[enums.ExerciseType][]exerciseChoiceCandidate, requestedTypes []enums.ExerciseType) (enums.ExerciseType, []exerciseChoiceCandidate, error) {
	candidates := make([]enums.ExerciseType, 0, len(requestedTypes))
	for _, exerciseType := range requestedTypes {
		if isExerciseTypeAvailable(exerciseType, availableTypes[exerciseType]) {
			candidates = append(candidates, exerciseType)
		}
	}
	if len(candidates) == 0 {
		return "", nil, ErrNoExerciseTypeAvailable
	}

	exerciseType := candidates[rand.Intn(len(candidates))]
	return exerciseType, append([]exerciseChoiceCandidate(nil), availableTypes[exerciseType]...), nil
}

func createRandomMatchPairsExercise(userID uint, options []exerciseChoiceCandidate) (*RandomExerciseResult, error) {
	if len(options) != matchPairsVocabularyCount {
		return nil, ErrNoExerciseTypeAvailable
	}

	now := time.Now().UTC()
	exercise := models.Exercise{
		Type:      enums.ExerciseTypeMatchPairs,
		Status:    enums.ExerciseStatusInProgress,
		UserID:    userID,
		StartedAt: &now,
	}

	err := db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&exercise).Error; err != nil {
			return err
		}

		return createExerciseVocabularyLinks(tx, exercise.ID, uuid.Nil, options)
	})
	if err != nil {
		return nil, err
	}

	cards, err := GetExerciseMatchCards(exercise.ID)
	if err != nil {
		return nil, err
	}

	return &RandomExerciseResult{
		ExerciseID: exercise.ID,
		Type:       enums.ExerciseTypeMatchPairs,
		Cards:      cards,
	}, nil
}

func loadExerciseVocabulary(vocabularyID uuid.UUID) (*models.Vocabulary, error) {
	return loadExerciseVocabularyWithDB(db.DB, vocabularyID)
}

func loadExerciseVocabularyWithDB(conn *gorm.DB, vocabularyID uuid.UUID) (*models.Vocabulary, error) {
	var vocabulary models.Vocabulary

	err := conn.
		Where("id = ?", vocabularyID).
		Where("deleted_at IS NULL").
		Preload("User", func(tx *gorm.DB) *gorm.DB { return tx.Select("id", "settings") }).
		Preload("Translation").
		Preload("Translation.Original").
		Preload("Translation.Translation").
		Take(&vocabulary).Error
	if err != nil {
		return nil, err
	}

	if vocabulary.User == nil {
		return nil, gorm.ErrRecordNotFound
	}
	return &vocabulary, nil
}

func selectExerciseTypeAndOptions(userID uint, vocabulary *models.Vocabulary, includeMatchPairs bool) (enums.ExerciseType, []exerciseChoiceCandidate, error) {
	return selectExerciseTypeAndOptionsWithDB(db.DB, userID, vocabulary, includeMatchPairs)
}

func selectExerciseTypeAndOptionsWithDB(conn *gorm.DB, userID uint, vocabulary *models.Vocabulary, includeMatchPairs bool) (enums.ExerciseType, []exerciseChoiceCandidate, error) {
	return selectExerciseTypeAndOptionsWithConfig(conn, userID, vocabulary, includeMatchPairs, false, false)
}

func selectExerciseTypeAndOptionsWithConfig(conn *gorm.DB, userID uint, vocabulary *models.Vocabulary, includeMatchPairs bool, excludeAudio, excludeDescription bool) (enums.ExerciseType, []exerciseChoiceCandidate, error) {
	availableTypes, err := buildExerciseOptionsByTypeWithDB(conn, userID, vocabulary, includeMatchPairs, vocabulary.User.Settings.TelegramExerciseTypes)
	if err != nil {
		return "", nil, err
	}

	return selectWeightedExerciseType(availableTypes, vocabulary.User.Settings.TelegramExerciseTypes, excludeAudio, excludeDescription)
}

var rollExerciseGroup = rand.Intn

func SetExerciseGroupRollForTest(roll func(int) int) func() {
	previous := rollExerciseGroup
	rollExerciseGroup = roll
	return func() { rollExerciseGroup = previous }
}

func selectWeightedExerciseType(availableTypes map[enums.ExerciseType][]exerciseChoiceCandidate, enabled []enums.ExerciseType, excludeAudio, excludeGenerated bool) (enums.ExerciseType, []exerciseChoiceCandidate, error) {
	type exerciseTypeGroup struct {
		weight int
		types  []enums.ExerciseType
	}

	groups := []exerciseTypeGroup{
		{
			weight: basicExerciseWeight,
			types: []enums.ExerciseType{
				enums.ExerciseTypeBasicDirect,
				enums.ExerciseTypeBasicReversed,
			},
		},
		{
			weight: choiceExerciseWeight,
			types: []enums.ExerciseType{
				enums.ExerciseTypeChoiceDirect,
				enums.ExerciseTypeChoiceReversed,
			},
		},
		{
			weight: characterExerciseWeight,
			types: []enums.ExerciseType{
				enums.ExerciseTypeCharactersDirect,
				enums.ExerciseTypeCharactersReversed,
			},
		},
	}
	if !excludeAudio {
		groups = append(groups, exerciseTypeGroup{
			weight: audioExerciseWeight,
			types: []enums.ExerciseType{
				enums.ExerciseTypeAudioDirect,
				enums.ExerciseTypeAudioReversed,
			},
		})
	}
	if !excludeGenerated {
		groups = append(groups, exerciseTypeGroup{
			weight: gapExerciseWeight,
			types:  []enums.ExerciseType{enums.ExerciseTypeGapChoice, enums.ExerciseTypeGapTyped},
		})
		groups = append(groups, exerciseTypeGroup{
			weight: descriptionExerciseWeight,
			types: []enums.ExerciseType{
				enums.ExerciseTypeDescriptionDirect,
				enums.ExerciseTypeDescriptionReversed,
			},
		})
	}
	groups = append(groups, exerciseTypeGroup{
		weight: matchPairsExerciseWeight,
		types:  []enums.ExerciseType{enums.ExerciseTypeMatchPairs},
	})

	availableGroups := make([]exerciseTypeGroup, 0, len(groups))
	totalWeight := 0
	for _, group := range groups {
		availableTypesInGroup := make([]enums.ExerciseType, 0, len(group.types))
		for _, exerciseType := range group.types {
			if !slices.Contains(enabled, exerciseType) {
				continue
			}
			options := availableTypes[exerciseType]
			if isExerciseTypeAvailable(exerciseType, options) {
				availableTypesInGroup = append(availableTypesInGroup, exerciseType)
			}
		}
		if len(availableTypesInGroup) > 0 {
			group.types = availableTypesInGroup
			availableGroups = append(availableGroups, group)
			totalWeight += group.weight
		}
	}

	if len(availableGroups) == 0 {
		return "", nil, ErrNoExerciseTypeAvailable
	}

	roll := rollExerciseGroup(totalWeight)
	selectedGroup := availableGroups[len(availableGroups)-1]
	for _, group := range availableGroups {
		if roll < group.weight {
			selectedGroup = group
			break
		}
		roll -= group.weight
	}

	exerciseType := selectedGroup.types[rand.Intn(len(selectedGroup.types))]
	return exerciseType, append([]exerciseChoiceCandidate(nil), availableTypes[exerciseType]...), nil
}

func isExerciseTypeAvailable(exerciseType enums.ExerciseType, options []exerciseChoiceCandidate) bool {
	return (isChoiceExerciseType(exerciseType) && len(options) == choiceExerciseVocabularyCount) ||
		(isMatchPairsExerciseType(exerciseType) && len(options) == matchPairsVocabularyCount) ||
		(!isChoiceExerciseType(exerciseType) && !isMatchPairsExerciseType(exerciseType) && len(options) > 0)
}

func buildExerciseOptionsByTypeWithDB(conn *gorm.DB, userID uint, vocabulary *models.Vocabulary, includeMatchPairs bool, enabled []enums.ExerciseType) (map[enums.ExerciseType][]exerciseChoiceCandidate, error) {
	optionsByType := make(map[enums.ExerciseType][]exerciseChoiceCandidate, 10)

	directOptions, err := buildExerciseOptionsForTypeWithDB(conn, userID, vocabulary, enums.ExerciseTypeBasicDirect, slices.Contains(enabled, enums.ExerciseTypeChoiceDirect))
	if err != nil {
		return nil, err
	}
	if len(directOptions) > 0 {
		optionsByType[enums.ExerciseTypeBasicDirect] = append([]exerciseChoiceCandidate(nil), directOptions[:1]...)
		if !containsLanguage(vocabulary.User.Settings.IgnoredAudioLanguages, vocabulary.Translation.Original.Language) {
			optionsByType[enums.ExerciseTypeAudioDirect] = append([]exerciseChoiceCandidate(nil), directOptions[:1]...)
		}
		if strings.TrimSpace(directOptions[0].AnswerWord) != "" {
			optionsByType[enums.ExerciseTypeCharactersDirect] = append([]exerciseChoiceCandidate(nil), directOptions[:1]...)
		}
		if descriptionLanguageEligible(vocabulary.User.Settings, vocabulary.Translation.Original.Language) {
			optionsByType[enums.ExerciseTypeDescriptionDirect] = append([]exerciseChoiceCandidate(nil), directOptions[:1]...)
		}
	}
	if len(directOptions) == choiceExerciseVocabularyCount {
		optionsByType[enums.ExerciseTypeChoiceDirect] = shuffledExerciseOptions(directOptions)
	}

	reversedOptions, err := buildExerciseOptionsForTypeWithDB(conn, userID, vocabulary, enums.ExerciseTypeBasicReversed, slices.Contains(enabled, enums.ExerciseTypeChoiceReversed))
	if err != nil {
		return nil, err
	}
	if len(reversedOptions) > 0 {
		optionsByType[enums.ExerciseTypeBasicReversed] = append([]exerciseChoiceCandidate(nil), reversedOptions[:1]...)
		if !containsLanguage(vocabulary.User.Settings.IgnoredAudioLanguages, vocabulary.Translation.Translation.Language) {
			optionsByType[enums.ExerciseTypeAudioReversed] = append([]exerciseChoiceCandidate(nil), reversedOptions[:1]...)
		}
		if strings.TrimSpace(reversedOptions[0].AnswerWord) != "" {
			optionsByType[enums.ExerciseTypeCharactersReversed] = append([]exerciseChoiceCandidate(nil), reversedOptions[:1]...)
		}
		if descriptionLanguageEligible(vocabulary.User.Settings, vocabulary.Translation.Translation.Language) {
			optionsByType[enums.ExerciseTypeDescriptionReversed] = append([]exerciseChoiceCandidate(nil), reversedOptions[:1]...)
		}
	}
	if len(reversedOptions) == choiceExerciseVocabularyCount {
		optionsByType[enums.ExerciseTypeChoiceReversed] = shuffledExerciseOptions(reversedOptions)
	}

	addGapCandidate(optionsByType, vocabulary)

	if includeMatchPairs && slices.Contains(enabled, enums.ExerciseTypeMatchPairs) {
		matchOptions, err := buildMatchPairOptionsWithDB(conn, userID, vocabulary)
		if err != nil {
			return nil, err
		}
		if len(matchOptions) == matchPairsVocabularyCount {
			optionsByType[enums.ExerciseTypeMatchPairs] = shuffledExerciseOptions(matchOptions)
		}
	}

	return optionsByType, nil
}

func buildMatchPairOptions(userID uint, vocabulary *models.Vocabulary) ([]exerciseChoiceCandidate, error) {
	return buildMatchPairOptionsWithDB(db.DB, userID, vocabulary)
}

func buildMatchPairOptionsWithDB(conn *gorm.DB, userID uint, vocabulary *models.Vocabulary) ([]exerciseChoiceCandidate, error) {
	if vocabulary == nil || vocabulary.Translation == nil {
		return nil, errors.New("vocabulary has no translation")
	}

	translation := vocabulary.Translation
	if translation.Original == nil {
		return nil, errors.New("vocabulary has no original word")
	}
	if translation.Translation == nil {
		return nil, errors.New("vocabulary has no translation word")
	}

	query := `
		SELECT
			v.id AS vocabulary_id,
			original.word AS original_word,
			translated.word AS translation_word
		FROM vocabulary AS v
		JOIN translations AS t ON t.id = v.translation_id
		JOIN words AS original ON original.id = t.original_id
		JOIN words AS translated ON translated.id = t.translation_id
		WHERE v.user_id = ?
			AND v.deleted_at IS NULL
			AND v.mastered_at IS NULL
			AND original.language = ?
			AND translated.language = ?
			AND EXISTS (
				SELECT 1
				FROM jsonb_array_elements(v.progress) AS p
				WHERE p->>'type' = ? AND (p->>'knowledge')::int < ?
			)
		ORDER BY RANDOM()
	`

	var rows []exerciseMatchPairCandidate
	if err := conn.Raw(
		query,
		userID,
		translation.Original.Language,
		translation.Translation.Language,
		enums.KnowledgeTypeTranslation,
		100,
	).Scan(&rows).Error; err != nil {
		return nil, err
	}

	return selectMatchPairs(rows, vocabulary.ID), nil
}

// Reserve the target, then find disjoint pairs. An earlier choice can be
// reassigned when two words share a translation and only one has alternatives.
func selectMatchPairs(rows []exerciseMatchPairCandidate, target uuid.UUID) []exerciseChoiceCandidate {
	var left, right string
	for _, row := range rows {
		if row.VocabularyID == target {
			left, right = normalizeAnswer(row.OriginalWord), normalizeAnswer(row.TranslationWord)
			break
		}
	}
	if left == "" || right == "" {
		return nil
	}
	type edge struct {
		original, translation string
		id                    uuid.UUID
	}
	choices := map[string][]edge{}
	var originals []string
	for _, row := range rows {
		a, b := normalizeAnswer(row.OriginalWord), normalizeAnswer(row.TranslationWord)
		if a == left || b == right || a == "" || b == "" {
			continue
		}
		if len(choices[a]) == 0 {
			originals = append(originals, a)
		}
		choices[a] = append(choices[a], edge{a, b, row.VocabularyID})
	}
	matched := map[string]edge{}
	var assign func(string, map[string]bool) bool
	assign = func(original string, seen map[string]bool) bool {
		for _, option := range choices[original] {
			if seen[option.translation] {
				continue
			}
			seen[option.translation] = true
			previous, taken := matched[option.translation]
			if !taken || assign(previous.original, seen) {
				matched[option.translation] = option
				return true
			}
		}
		return false
	}
	for _, original := range originals {
		if assign(original, map[string]bool{}) && len(matched) == matchPairsVocabularyCount-1 {
			break
		}
	}
	options := []exerciseChoiceCandidate{{VocabularyID: target}}
	for _, option := range matched {
		options = append(options, exerciseChoiceCandidate{VocabularyID: option.id})
	}
	return options
}

func buildExerciseOptionsForType(userID uint, vocabulary *models.Vocabulary, exerciseType enums.ExerciseType) ([]exerciseChoiceCandidate, error) {
	return buildExerciseOptionsForTypeWithDB(db.DB, userID, vocabulary, exerciseType, true)
}

func buildExerciseOptionsForTypeWithDB(conn *gorm.DB, userID uint, vocabulary *models.Vocabulary, exerciseType enums.ExerciseType, includeDistractors bool) ([]exerciseChoiceCandidate, error) {
	if vocabulary == nil || vocabulary.Translation == nil {
		return nil, errors.New("vocabulary has no translation")
	}

	translation := vocabulary.Translation
	if translation.Original == nil {
		return nil, errors.New("vocabulary has no original word")
	}
	if translation.Translation == nil {
		return nil, errors.New("vocabulary has no translation word")
	}

	answerOption := exerciseChoiceCandidate{
		VocabularyID: vocabulary.ID,
		AnswerWord:   translation.Translation.Word,
	}
	queryColumn := "translated.word"

	if isReversedExerciseType(exerciseType) {
		answerOption.AnswerWord = translation.Original.Word
		queryColumn = "original.word"
	}

	if !includeDistractors {
		return []exerciseChoiceCandidate{answerOption}, nil
	}
	distractors, err := getExerciseDistractorWordsWithDB(
		conn,
		userID,
		translation.Original.Language,
		translation.Translation.Language,
		queryColumn,
		vocabulary.ID,
		answerOption.AnswerWord,
	)
	if err != nil {
		return nil, err
	}

	requiredDistractors := choiceExerciseVocabularyCount - 1
	if len(distractors) < requiredDistractors {
		return []exerciseChoiceCandidate{answerOption}, nil
	}

	options := make([]exerciseChoiceCandidate, 0, choiceExerciseVocabularyCount)
	options = append(options, answerOption)
	options = append(options, distractors[:requiredDistractors]...)

	return options, nil
}

func shuffledExerciseOptions(options []exerciseChoiceCandidate) []exerciseChoiceCandidate {
	shuffled := append([]exerciseChoiceCandidate(nil), options...)
	rand.Shuffle(len(shuffled), func(i, j int) {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	})

	return shuffled
}

func getExerciseDistractorWords(
	userID uint,
	originalLanguage enums.Language,
	translationLanguage enums.Language,
	answerColumn string,
	correctVocabularyID uuid.UUID,
	correctAnswer string,
) ([]exerciseChoiceCandidate, error) {
	return getExerciseDistractorWordsWithDB(db.DB, userID, originalLanguage, translationLanguage, answerColumn, correctVocabularyID, correctAnswer)
}

func getExerciseDistractorWordsWithDB(
	conn *gorm.DB,
	userID uint,
	originalLanguage enums.Language,
	translationLanguage enums.Language,
	answerColumn string,
	correctVocabularyID uuid.UUID,
	correctAnswer string,
) ([]exerciseChoiceCandidate, error) {
	query := `
		SELECT
			v.id AS vocabulary_id,
			` + answerColumn + ` AS answer_word
		FROM vocabulary AS v
		JOIN translations AS t ON t.id = v.translation_id
		JOIN words AS original ON original.id = t.original_id
		JOIN words AS translated ON translated.id = t.translation_id
		WHERE v.user_id = ?
			AND v.deleted_at IS NULL
			AND original.language = ?
			AND translated.language = ?
			AND v.id <> ?
	`

	var rows []exerciseChoiceCandidate
	if err := conn.Raw(query, userID, originalLanguage, translationLanguage, correctVocabularyID).Scan(&rows).Error; err != nil {
		return nil, err
	}

	seen := map[string]struct{}{
		normalizeAnswer(correctAnswer): {},
	}
	options := make([]exerciseChoiceCandidate, 0, len(rows))
	for _, row := range rows {
		if strings.TrimSpace(row.AnswerWord) == "" {
			continue
		}

		normalized := normalizeAnswer(row.AnswerWord)
		if _, exists := seen[normalized]; exists {
			continue
		}

		seen[normalized] = struct{}{}
		options = append(options, row)
	}

	rand.Shuffle(len(options), func(i, j int) {
		options[i], options[j] = options[j], options[i]
	})

	return options, nil
}

func buildExerciseQuestionData(vocabulary *models.Vocabulary, exerciseType enums.ExerciseType) (string, enums.Language, enums.Language, error) {
	if vocabulary == nil || vocabulary.Translation == nil {
		return "", "", "", errors.New("vocabulary has no translation")
	}

	translation := vocabulary.Translation
	if translation.Original == nil {
		return "", "", "", errors.New("vocabulary has no original word")
	}
	if translation.Translation == nil {
		return "", "", "", errors.New("vocabulary has no translation word")
	}

	if isReversedExerciseType(exerciseType) {
		return translation.Translation.Word, translation.Translation.Language, translation.Original.Language, nil
	}

	return translation.Original.Word, translation.Original.Language, translation.Translation.Language, nil
}
