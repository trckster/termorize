package services

import (
	"math/rand"
	"termorize/src/enums"
	"termorize/src/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type candidateFilter struct {
	telegram         bool
	excludeAudio     bool
	excludeGenerated bool
}

// Apply channel restrictions before sampling. The default translation exercise
// works for every word, so most requests need only the ordinary ID query.
func exerciseCandidateIDs(conn *gorm.DB, userID uint, limit uint, filter candidateFilter) ([]uuid.UUID, error) {
	var user models.User
	if err := conn.Select("id", "settings").Take(&user, userID).Error; err != nil {
		return nil, err
	}
	enabled := user.Settings.QuizExerciseTypes
	if filter.telegram {
		enabled = user.Settings.TelegramExerciseTypes
	}
	for _, kind := range enabled {
		if kind == enums.ExerciseTypeBasicDirect || kind == enums.ExerciseTypeBasicReversed || isCharacterExerciseType(kind) {
			return getEligibleVocabularyIDsWithDB(conn, userID, limit)
		}
	}

	// Choice distractors can be mastered. Pairs must all still be in training.
	var rows []struct {
		ID                                   uuid.UUID
		Progress                             models.ProgressEntries
		Original, Translated                 string
		Source, Target                       enums.Language
		DirectChoices, ReverseChoices, Pairs int
	}
	err := conn.Raw(`
		WITH candidates AS (
			SELECT v.id, v.progress, original.word AS original, translated.word AS translated,
				original.language AS source, translated.language AS target,
				v.mastered_at IS NULL AND EXISTS (
					SELECT 1 FROM jsonb_array_elements(v.progress) AS p
					WHERE p->>'type' = ? AND (p->>'knowledge')::int < 100
				) AS eligible
			FROM vocabulary v
			JOIN translations t ON t.id = v.translation_id
			JOIN words original ON original.id = t.original_id
			JOIN words translated ON translated.id = t.translation_id
			WHERE v.user_id = ? AND v.deleted_at IS NULL
		), counts AS (
			SELECT source, target,
				count(DISTINCT translated) AS direct_choices,
				count(DISTINCT original) AS reverse_choices,
				least(count(DISTINCT original) FILTER (WHERE eligible),
				      count(DISTINCT translated) FILTER (WHERE eligible)) AS pairs
			FROM candidates GROUP BY source, target
		)
		SELECT * FROM candidates JOIN counts USING (source, target) WHERE eligible
	`, enums.KnowledgeTypeTranslation, userID).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		for _, kind := range enabled {
			language := row.Source
			if isReversedExerciseType(kind) {
				language = row.Target
			}
			var eligible bool
			switch {
			case kind.IsGap():
				if filter.excludeGenerated || gapMode(row.Progress) != kind {
					continue
				}
				main := user.Settings.MainLearningLanguage
				if row.Target == main {
					eligible = validGapOption(row.Translated)
				} else if row.Source == main {
					eligible = validGapOption(row.Original)
				}
			case isAudioExerciseType(kind):
				eligible = !filter.excludeAudio && !containsLanguage(user.Settings.IgnoredAudioLanguages, language)
			case isDescriptionExerciseType(kind):
				eligible = !filter.excludeGenerated && descriptionLanguageEligible(user.Settings, language)
			case kind == enums.ExerciseTypeChoiceDirect:
				eligible = row.DirectChoices >= choiceExerciseVocabularyCount
			case kind == enums.ExerciseTypeChoiceReversed:
				eligible = row.ReverseChoices >= choiceExerciseVocabularyCount
			case isMatchPairsExerciseType(kind):
				eligible = row.Pairs >= matchPairsVocabularyCount
			}
			if eligible {
				ids = append(ids, row.ID)
				break
			}
		}
	}
	rand.Shuffle(len(ids), func(i, j int) { ids[i], ids[j] = ids[j], ids[i] })
	return ids[:min(len(ids), int(limit))], nil
}
