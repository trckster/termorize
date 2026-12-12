package tests

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"termorize/src/data/db"
	"termorize/src/enums"
	"termorize/src/integrations/openrouter"
	"termorize/src/models"
	"termorize/src/services"
	"termorize/src/testkit"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const idiomGap = "Everyone was tense at the meeting, so Alex told a joke to ___."

func mockGap(t *testing.T, sentence string, alternatives ...string) *testkit.FakeOpenRouter {
	t.Helper()
	return testkit.MockOpenRouter(t, &testkit.FakeOpenRouter{
		GenerateGapFunc: func(openrouter.GapTarget) (*openrouter.GeneratedGap, error) {
			return &openrouter.GeneratedGap{Sentence: sentence, Distractors: alternatives}, nil
		},
		ValidateGapFunc: func(openrouter.GapTarget, openrouter.GeneratedGap) (bool, error) { return true, nil },
	})
}

func gapLearner(t *testing.T) (models.User, models.Vocabulary) {
	t.Helper()
	user := testkit.CreateUser(t, testkit.WithSettings(models.UserSettings{
		MainLearningLanguage: enums.LanguageEn, IgnoredDescriptionLanguages: enums.AllLanguageValues(),
		Telegram: models.UserTelegramSettings{BotEnabled: true},
	}))
	vocabulary := exerciseSeedVocabulary(t, user.ID, "break the ice", "rompere il ghiaccio", enums.LanguageEn, enums.LanguageIt)
	require.NoError(t, db.DB.Model(vocabulary.Translation.Original).Update("type", enums.TypeIdiom).Error)
	// With one word and descriptions disabled, the last available group is Fill the Gap.
	t.Cleanup(services.SetExerciseGroupRollForTest(func(total int) int { return total - 1 }))
	return user, vocabulary
}

type gapQuestion struct {
	ID             uuid.UUID          `json:"exercise_id"`
	Type           enums.ExerciseType `json:"type"`
	Sentence       string             `json:"question_word"`
	Language       enums.Language     `json:"language"`
	AnswerLanguage enums.Language     `json:"answer_language"`
	Options        []string           `json:"options"`
}

func TestGapQuizUsesSavedIdiomAndCachesAcrossMasteryModes(t *testing.T) {
	testkit.Truncate(t)
	user, vocabulary := gapLearner(t)
	other := testkit.CreateUser(t)
	fake := mockGap(t, idiomGap, "bite the bullet", "cut corners", "hit the sack")
	validations := 0
	fake.ValidateGapFunc = func(target openrouter.GapTarget, gap openrouter.GeneratedGap) (bool, error) {
		validations++
		assert.Equal(t, openrouter.GapTarget{Answer: "break the ice", Language: "English", Translation: "rompere il ghiaccio", TranslationLanguage: "Italian", Idiom: true}, target)
		assert.Equal(t, idiomGap, gap.Sentence)
		return true, nil
	}
	for _, tc := range []struct {
		before                  int
		mode                    enums.ExerciseType
		answer, verdict, reason string
		delta                   int
	}{
		{0, enums.ExerciseTypeGapChoice, "break the ice", "correct", "choice_answer", 5},
		{69, enums.ExerciseTypeGapChoice, "hit the sack", "wrong", "choice_answer", -25},
		{70, enums.ExerciseTypeGapTyped, "break the cie", "almost", "typed_answer", 5},
		{85, enums.ExerciseTypeGapTyped, "bite the bullet", "wrong", "typed_answer", -15},
		{85, enums.ExerciseTypeGapTyped, " BREAK   THE ice ", "correct", "typed_answer", 15},
	} {
		exerciseSetTranslationKnowledge(t, vocabulary.ID, tc.before)
		rec := testkit.AuthedRequest(t, user, http.MethodPost, "/api/exercises/random", map[string]bool{"exclude_audio": true})
		testkit.RequireStatus(t, rec, http.StatusOK)
		var q gapQuestion
		testkit.DecodeJSON(t, rec, &q)
		require.Equal(t, tc.mode, q.Type)
		assert.Equal(t, idiomGap, q.Sentence)
		assert.Equal(t, enums.LanguageEn, q.Language)
		assert.Equal(t, q.Language, q.AnswerLanguage)
		assert.NotContains(t, rec.Body.String(), "rompere")
		path := "/api/exercises/" + q.ID.String() + "/verify"
		if tc.mode == enums.ExerciseTypeGapChoice {
			assert.ElementsMatch(t, []string{"break the ice", "bite the bullet", "cut corners", "hit the sack"}, q.Options)
			testkit.RequireStatus(t, testkit.AuthedRequest(t, user, http.MethodPost, path, map[string]string{"answer": "not offered"}), http.StatusBadRequest)
			assert.Nil(t, exerciseLink(t, q.ID, vocabulary.ID).Result)
		} else {
			assert.Empty(t, q.Options)
			assert.NotContains(t, rec.Body.String(), "break the ice")
		}
		historyPath := "/api/exercises/by-ids?ids=" + q.ID.String()
		active := testkit.AuthedRequest(t, user, http.MethodGet, historyPath, nil)
		testkit.RequireStatus(t, active, http.StatusOK)
		assert.NotContains(t, active.Body.String(), "break the ice")
		payload := map[string]string{"answer": tc.answer}
		testkit.RequireStatus(t, testkit.AuthedRequest(t, other, http.MethodPost, path, payload), http.StatusNotFound)
		verified := testkit.AuthedRequest(t, user, http.MethodPost, path, payload)
		testkit.RequireStatus(t, verified, http.StatusOK)
		var result struct {
			Result        string               `json:"result"`
			CorrectAnswer string               `json:"correct_answer"`
			Feedback      services.GapFeedback `json:"gap_feedback"`
			Knowledge     int                  `json:"knowledge"`
			Delta         int                  `json:"progress_delta"`
		}
		testkit.DecodeJSON(t, verified, &result)
		assert.Equal(t, tc.verdict, result.Result)
		assert.Equal(t, "break the ice", result.CorrectAnswer)
		assert.Equal(t, services.GapFeedback{Sentence: strings.Replace(idiomGap, "___", "break the ice", 1), Language: enums.LanguageIt, AnswerTranslation: "rompere il ghiaccio"}, result.Feedback)
		assert.Equal(t, tc.delta, result.Delta)
		assert.Equal(t, tc.before+tc.delta, result.Knowledge)
		testkit.RequireStatus(t, testkit.AuthedRequest(t, user, http.MethodPost, path, payload), http.StatusConflict)
		assert.Equal(t, result.Knowledge, collectionPracticeKnowledge(t, vocabulary.ID))
		history := testkit.AuthedRequest(t, user, http.MethodGet, historyPath, nil)
		testkit.RequireStatus(t, history, http.StatusOK)
		var entries []services.ExerciseListExercise
		testkit.DecodeJSON(t, history, &entries)
		require.Len(t, entries, 1)
		require.Len(t, entries[0].Vocabulary, 1)
		link := entries[0].Vocabulary[0]
		assert.Equal(t, tc.mode, entries[0].Type)
		assert.Equal(t, vocabulary.ID, link.ID)
		assert.Equal(t, &tc.reason, link.ResultReason)
		assert.Equal(t, &tc.verdict, link.ExerciseResult)
		assert.Equal(t, &tc.delta, link.ProgressDelta)
		assert.Equal(t, &result.Knowledge, link.KnowledgeAfter)
	}
	assert.Equal(t, 1, validations)
	var cached []models.WordGap
	require.NoError(t, db.DB.Find(&cached).Error)
	require.Len(t, cached, 1)
	assert.Equal(t, vocabulary.Translation.OriginalID, cached[0].WordID)
	assert.Equal(t, vocabulary.Translation.TranslationID, cached[0].TranslationWordID)
	assert.NotNil(t, exerciseReloadVocabulary(t, vocabulary.ID).MasteredAt)
	stats, err := services.GetExerciseStatistics(user.ID)
	require.NoError(t, err)
	assert.EqualValues(t, 3, stats.Done)
	assert.EqualValues(t, 2, stats.Failed)
}

func TestGapCollectionUsesMasteredWordsWithoutChangingKnowledge(t *testing.T) {
	testkit.Truncate(t)
	user, vocabulary := gapLearner(t)
	collection := collectionSeed(t, "Idioms", &user.ID, false, false)
	collectionLink(t, collection.ID, vocabulary.TranslationID, 0)
	exerciseSetTranslationKnowledge(t, vocabulary.ID, 100)
	mockGap(t, idiomGap, "bite the bullet", "cut corners", "hit the sack")
	rec := testkit.AuthedRequest(t, user, http.MethodPost, "/api/collections/"+collection.ID.String()+"/practice/exercises", map[string]any{"target_vocabulary_id": vocabulary.ID})
	testkit.RequireStatus(t, rec, http.StatusOK)
	var q gapQuestion
	testkit.DecodeJSON(t, rec, &q)
	require.Equal(t, enums.ExerciseTypeGapTyped, q.Type)
	assert.Equal(t, idiomGap, q.Sentence)
	assert.Empty(t, q.Options)
	verified := testkit.AuthedRequest(t, user, http.MethodPost, "/api/exercises/"+q.ID.String()+"/verify", map[string]string{"answer": "wrong"})
	testkit.RequireStatus(t, verified, http.StatusOK)
	assert.Equal(t, 100, collectionPracticeKnowledge(t, vocabulary.ID))
	link := exerciseLink(t, q.ID, vocabulary.ID)
	require.NotNil(t, link.ProgressDelta)
	assert.Zero(t, *link.ProgressDelta)
	assert.Equal(t, &collection.ID, exerciseReload(t, q.ID).PracticeCollectionID)
}

func TestGapUnavailableContentFallsBackWithoutCachingOrScoring(t *testing.T) {
	for _, reason := range []string{"offline", "ambiguous", "wrong language", "answer visible", "duplicate", "extra gap"} {
		t.Run(reason, func(t *testing.T) {
			testkit.Truncate(t)
			user, vocabulary := gapLearner(t)
			fake := mockGap(t, idiomGap, "bite the bullet", "cut corners", "hit the sack")
			generate := fake.GenerateGapFunc
			attempted := false
			fake.GenerateGapFunc = func(target openrouter.GapTarget) (*openrouter.GeneratedGap, error) {
				attempted = true
				gap, err := generate(target)
				switch reason {
				case "offline":
					return nil, errors.New("offline")
				case "answer visible":
					gap.Sentence = "To break the ice, Alex tried to ___."
				case "duplicate":
					gap.Distractors[1] = " BITE   THE BULLET"
				case "extra gap":
					gap.Sentence = "Alex told ___ to ___."
				}
				return gap, err
			}
			if reason == "ambiguous" {
				fake.ValidateGapFunc = func(openrouter.GapTarget, openrouter.GeneratedGap) (bool, error) { return false, nil }
			}
			if reason == "wrong language" {
				testkit.MockGoogleTranslate(t, &testkit.FakeGoogleTranslate{DetectFunc: func(string) (string, error) { return "it", nil }})
			}
			rec := testkit.AuthedRequest(t, user, http.MethodPost, "/api/exercises/random?exclude_audio=true", nil)
			testkit.RequireStatus(t, rec, http.StatusOK)
			var q gapQuestion
			testkit.DecodeJSON(t, rec, &q)
			require.True(t, attempted)
			assert.Contains(t, []enums.ExerciseType{enums.ExerciseTypeCharactersDirect, enums.ExerciseTypeCharactersReversed}, q.Type)
			var count int64
			require.NoError(t, db.DB.Model(&models.WordGap{}).Count(&count).Error)
			assert.Zero(t, count)
			require.NoError(t, db.DB.Model(&models.Exercise{}).Count(&count).Error)
			assert.EqualValues(t, 1, count)
			assert.Nil(t, exerciseLink(t, q.ID, vocabulary.ID).Result)
		})
	}
}

func TestScheduledGapUnavailableKeepsSlotAndTarget(t *testing.T) {
	testkit.Truncate(t)
	user, vocabulary := gapLearner(t)
	pending := exerciseSeedExercise(t, user.ID, enums.ExerciseTypeGapChoice, enums.ExerciseStatusPending, vocabulary.ID)
	now := time.Now().UTC().Truncate(time.Microsecond)
	require.NoError(t, db.DB.Model(&pending).Update("scheduled_for", now).Error)
	due, err := services.GetDuePendingExercises(now)
	require.NoError(t, err)
	require.Len(t, due, 1)
	state, err := services.PreparePendingGap(due[0])
	require.NoError(t, err)
	assert.Nil(t, state)
	stored := exerciseReload(t, pending.ID)
	assert.Equal(t, enums.ExerciseTypeBasicReversed, stored.Type)
	assert.Equal(t, enums.ExerciseStatusPending, stored.Status)
	assert.True(t, stored.ScheduledFor.Equal(now))
	assert.Nil(t, exerciseLink(t, stored.ID, vocabulary.ID).Result)
}

func TestGapUsesLearningLanguageOnEitherSideOfSavedPair(t *testing.T) {
	examples := []struct {
		language              enums.Language
		word, sentence, typed string
		alternatives          []string
	}{
		{"en", "key", "I turned the ___ in the lock.", "KEY", []string{"coin", "card", "handle"}},
		{"ru", "ключ", "Я вставил ___ в замок и открыл дверь.", "КЛЮЧ", []string{"шнур", "крючок", "карандаш"}},
		{"it", "la chiave", "Ho girato ___ nella serratura.", "LA CHIAVE", []string{"la moneta", "la penna", "la maniglia"}},
		{"de", "den Schlüssel", "Ich drehte ___ im Schloss.", "DEN SCHLÜSSEL", []string{"den Stift", "den Griff", "den Knopf"}},
		{"es", "la llave", "Giré ___ en la cerradura.", "LA LLAVE", []string{"la moneda", "la tarjeta", "la manija"}},
		{"fr", "la clé", "Je tourne ___ dans la serrure.", "LA CLE\u0301", []string{"la pièce", "la carte", "la poignée"}},
		{"pl", "klucz", "Włożyłem ___ do zamka i otworzyłem drzwi.", "KLUCZ", []string{"długopis", "guzik", "pierścionek"}},
		{"tr", "ışık", "Lambayı açınca odaya ___ yayıldı.", "IŞIK", []string{"ses", "koku", "duman"}},
		{"pt", "a chave", "Girei ___ na fechadura.", "A CHAVE", []string{"a moeda", "a caneta", "a maçaneta"}},
		{"uk", "ключ", "Я вставив ___ у замок і відчинив двері.", "КЛЮЧ", []string{"олівець", "гудзик", "гачок"}},
	}
	require.Len(t, examples, len(enums.AllLanguages()))
	for _, tc := range examples {
		t.Run(string(tc.language), func(t *testing.T) {
			testkit.Truncate(t)
			user := testkit.CreateUser(t, testkit.WithSettings(models.UserSettings{MainLearningLanguage: tc.language}))
			meaning := "key"
			if tc.language == enums.LanguageTr {
				meaning = "light"
			}
			var v models.Vocabulary
			if tc.language == enums.LanguageEn {
				v = exerciseSeedVocabulary(t, user.ID, tc.word, "ключ", tc.language, enums.LanguageRu)
			} else {
				v = exerciseSeedVocabulary(t, user.ID, meaning, tc.word, enums.LanguageEn, tc.language)
			}
			testkit.MockGoogleTranslate(t, &testkit.FakeGoogleTranslate{DetectFunc: func(text string) (string, error) {
				assert.Equal(t, strings.Replace(tc.sentence, "___", tc.word, 1), text)
				return string(tc.language), nil
			}})
			mockGap(t, tc.sentence, tc.alternatives...)
			choice, err := services.CreateRandomExerciseOfTypes(user.ID, enums.ExerciseTypeGapChoice)
			require.NoError(t, err)
			assert.Equal(t, tc.language, choice.Language)
			assert.Equal(t, tc.sentence, choice.QuestionWord)
			assert.ElementsMatch(t, append([]string{tc.word}, tc.alternatives...), choice.Options)
			exerciseSetTranslationKnowledge(t, v.ID, 70)
			typed, err := services.CreateRandomExerciseOfTypes(user.ID, enums.ExerciseTypeGapTyped)
			require.NoError(t, err)
			assert.Empty(t, typed.Options)
			assert.Equal(t, tc.language, typed.AnswerLanguage)
			result, err := services.VerifyExerciseAnswer(typed.ExerciseID, user.ID, tc.typed)
			require.NoError(t, err)
			assert.Equal(t, services.ExerciseVocabularyResultCorrect, result.Result)
			assert.Equal(t, tc.word, result.CorrectAnswer)
		})
	}
}

func TestGapRejectsPairsOutsideMainLearningLanguage(t *testing.T) {
	testkit.Truncate(t)
	user := testkit.CreateUser(t, testkit.WithSettings(models.UserSettings{MainLearningLanguage: enums.LanguagePl}))
	exerciseSeedVocabulary(t, user.ID, "key", "chiave", enums.LanguageEn, enums.LanguageIt)
	_, err := services.CreateRandomExerciseOfTypes(user.ID, enums.ExerciseTypeGapChoice, enums.ExerciseTypeGapTyped)
	require.ErrorIs(t, err, services.ErrNoVocabularyForExercise)
}

func TestFailedGapGenerationRechecksVocabularyBeforeFallback(t *testing.T) {
	for _, tc := range []struct {
		name                string
		collection, deleted bool
		status              int
	}{
		{"mastered", false, false, http.StatusUnprocessableEntity},
		{"deleted", false, true, http.StatusUnprocessableEntity},
		{"mastered in collection", true, false, http.StatusOK},
		{"vocabulary deleted during collection practice", true, true, http.StatusConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			testkit.Truncate(t)
			user, v := gapLearner(t)
			exerciseSetTranslationKnowledge(t, v.ID, 85)
			path := "/api/exercises/random"
			body := map[string]any{"exclude_audio": true}
			if tc.collection {
				collection := collectionSeed(t, "Idioms", &user.ID, false, false)
				collectionLink(t, collection.ID, v.TranslationID, 0)
				path = "/api/collections/" + collection.ID.String() + "/practice/exercises"
				body["target_vocabulary_id"] = v.ID
			}
			attempted := false
			testkit.MockOpenRouter(t, &testkit.FakeOpenRouter{GenerateGapFunc: func(openrouter.GapTarget) (*openrouter.GeneratedGap, error) {
				attempted = true
				if tc.deleted {
					require.NoError(t, db.DB.Model(&models.Vocabulary{}).Where("id = ?", v.ID).Update("deleted_at", time.Now().UTC()).Error)
				} else {
					exerciseSetTranslationKnowledge(t, v.ID, 100)
				}
				return nil, errors.New("generation unavailable")
			}})
			rec := testkit.AuthedRequest(t, user, http.MethodPost, path, body)
			testkit.RequireStatus(t, rec, tc.status)
			require.True(t, attempted)
			if tc.status == http.StatusOK {
				var q gapQuestion
				testkit.DecodeJSON(t, rec, &q)
				assert.False(t, q.Type.IsGap())
				assert.Equal(t, 100, collectionPracticeKnowledge(t, v.ID))
				return
			}
			if !tc.deleted {
				assert.Contains(t, rec.Body.String(), services.ErrAllVocabularyMastered.Error())
			}
			var count int64
			require.NoError(t, db.DB.Model(&models.Exercise{}).Count(&count).Error)
			assert.Zero(t, count)
		})
	}
}

func TestGapRechecksCollectionAfterGeneration(t *testing.T) {
	for _, tc := range []struct {
		name             string
		valid            bool
		deleteCollection bool
		status           int
	}{
		{"removed before gap", true, false, http.StatusConflict},
		{"removed before fallback", false, false, http.StatusConflict},
		{"collection deleted", true, true, http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			testkit.Truncate(t)
			user, v := gapLearner(t)
			collection := collectionSeed(t, "Idioms", &user.ID, false, false)
			collectionLink(t, collection.ID, v.TranslationID, 0)
			fake := mockGap(t, idiomGap, "bite the bullet", "cut corners", "hit the sack")
			fake.ValidateGapFunc = func(openrouter.GapTarget, openrouter.GeneratedGap) (bool, error) {
				if tc.deleteCollection {
					require.NoError(t, services.DeleteCollection(user.ID, collection.ID))
				} else {
					require.NoError(t, services.RemoveTranslationFromCollection(user.ID, collection.ID, v.TranslationID))
				}
				return tc.valid, nil
			}
			path := "/api/collections/" + collection.ID.String() + "/practice/exercises"
			rec := testkit.AuthedRequest(t, user, http.MethodPost, path, map[string]any{"target_vocabulary_id": v.ID})
			testkit.RequireStatus(t, rec, tc.status)
			assert.Nil(t, exerciseReloadVocabulary(t, v.ID).DeletedAt)
			var count int64
			require.NoError(t, db.DB.Model(&models.Exercise{}).Count(&count).Error)
			assert.Zero(t, count)
		})
	}
}
