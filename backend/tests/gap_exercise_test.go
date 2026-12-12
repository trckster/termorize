package tests

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"termorize/src/data/db"
	"termorize/src/enums"
	"termorize/src/integrations/openrouter"
	"termorize/src/models"
	"termorize/src/runners"
	"termorize/src/services"
	"termorize/src/testkit"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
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

func TestGapQuizUsesNewSentencesAcrossMasteryModes(t *testing.T) {
	testkit.Truncate(t)
	user, vocabulary := gapLearner(t)
	other := testkit.CreateUser(t)
	fake := mockGap(t, idiomGap, "bite the bullet", "cut corners", "hit the sack")
	sentences := []string{
		idiomGap,
		"The new teacher invited everyone to share a fun fact to ___.",
		"At the awkward reunion, a familiar song helped ___.",
		"On their first date, she asked about his dog to ___.",
		"A quick team game helped the nervous campers ___.",
	}
	validations := 0
	fake.GenerateGapFunc = func(target openrouter.GapTarget) (*openrouter.GeneratedGap, error) {
		require.Less(t, validations, len(sentences))
		assert.ElementsMatch(t, sentences[:validations], target.PreviousSentences)
		return &openrouter.GeneratedGap{Sentence: sentences[validations], Distractors: []string{"bite the bullet", "cut corners", "hit the sack"}}, nil
	}
	fake.ValidateGapFunc = func(target openrouter.GapTarget, gap openrouter.GeneratedGap) (bool, error) {
		assert.ElementsMatch(t, sentences[:validations], target.PreviousSentences)
		target.PreviousSentences = nil
		assert.Equal(t, openrouter.GapTarget{Answer: "break the ice", Language: "English", Translation: "rompere il ghiaccio", TranslationLanguage: "Italian", Idiom: true}, target)
		assert.Equal(t, sentences[validations], gap.Sentence)
		validations++
		return true, nil
	}
	for i, tc := range []struct {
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
		assert.Equal(t, sentences[i], q.Sentence)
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
		assert.Equal(t, services.GapFeedback{Sentence: strings.Replace(sentences[i], "___", "break the ice", 1), Language: enums.LanguageIt, AnswerTranslation: "rompere il ghiaccio"}, result.Feedback)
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
	assert.Equal(t, len(sentences), validations)
	var cached []models.WordGap
	require.NoError(t, db.DB.Find(&cached).Error)
	require.Len(t, cached, len(sentences))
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
		language                    enums.Language
		word, sentence, next, typed string
		alternatives                []string
	}{
		{"en", "key", "I turned the ___ in the lock.", "I need a spare ___ for the front door.", "KEY", []string{"coin", "card", "handle"}},
		{"ru", "ключ", "Я вставил ___ в замок и открыл дверь.", "У соседей есть запасной ___ от моей квартиры.", "КЛЮЧ", []string{"шнур", "крючок", "карандаш"}},
		{"it", "la chiave", "Ho girato ___ nella serratura.", "Per entrare mi serve ___ di casa.", "LA CHIAVE", []string{"la moneta", "la penna", "la maniglia"}},
		{"de", "den Schlüssel", "Ich drehte ___ im Schloss.", "Die Rezeption gab mir ___ für mein Zimmer.", "DEN SCHLÜSSEL", []string{"den Stift", "den Griff", "den Knopf"}},
		{"es", "la llave", "Giré ___ en la cerradura.", "Para entrar necesito ___ de casa.", "LA LLAVE", []string{"la moneda", "la tarjeta", "la manija"}},
		{"fr", "la clé", "Je tourne ___ dans la serrure.", "Le gardien me donne ___ de ma chambre.", "LA CLE\u0301", []string{"la pièce", "la carte", "la poignée"}},
		{"pl", "klucz", "Włożyłem ___ do zamka i otworzyłem drzwi.", "Zgubiłem zapasowy ___ do mieszkania.", "KLUCZ", []string{"długopis", "guzik", "pierścionek"}},
		{"tr", "ışık", "Lambayı açınca odaya ___ yayıldı.", "Güneş doğunca içeri ___ girdi.", "IŞIK", []string{"ses", "koku", "duman"}},
		{"pt", "a chave", "Girei ___ na fechadura.", "Preciso encontrar ___ de casa para entrar.", "A CHAVE", []string{"a moeda", "a caneta", "a maçaneta"}},
		{"uk", "ключ", "Я вставив ___ у замок і відчинив двері.", "У сусідів є запасний ___ від моєї квартири.", "КЛЮЧ", []string{"олівець", "гудзик", "гачок"}},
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
			expected := tc.sentence
			testkit.MockGoogleTranslate(t, &testkit.FakeGoogleTranslate{DetectFunc: func(text string) (string, error) {
				assert.Equal(t, strings.Replace(expected, "___", tc.word, 1), text)
				return string(tc.language), nil
			}})
			mockGap(t, tc.sentence, tc.alternatives...)
			choice, err := services.CreateRandomExerciseOfTypes(user.ID, enums.ExerciseTypeGapChoice)
			require.NoError(t, err)
			assert.Equal(t, tc.language, choice.Language)
			assert.Equal(t, tc.sentence, choice.QuestionWord)
			assert.ElementsMatch(t, append([]string{tc.word}, tc.alternatives...), choice.Options)
			exerciseSetTranslationKnowledge(t, v.ID, 70)
			expected = tc.next
			mockGap(t, tc.next, tc.alternatives...)
			typed, err := services.CreateRandomExerciseOfTypes(user.ID, enums.ExerciseTypeGapTyped)
			require.NoError(t, err)
			assert.Equal(t, tc.next, typed.QuestionWord)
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

func TestGapUsesUnseenSentenceAcrossWebCollectionAndTelegram(t *testing.T) {
	testkit.Truncate(t)
	user, v := gapLearner(t)
	collection := collectionSeed(t, "Idioms", &user.ID, false, false)
	collectionLink(t, collection.ID, v.TranslationID, 0)
	mockGap(t, idiomGap, "bite the bullet", "cut corners", "hit the sack")
	web, err := services.CreateRandomExerciseOfTypes(user.ID, enums.ExerciseTypeGapChoice)
	require.NoError(t, err)
	require.Equal(t, idiomGap, web.QuestionWord)
	require.NoError(t, services.IgnoreUserExercise(web.ExerciseID, user.ID))

	const second = "On the first day of class, we played a name game to ___."
	mockGap(t, second, "bite the bullet", "cut corners", "hit the sack")
	exerciseSetTranslationKnowledge(t, v.ID, 70)
	practice, err := services.CreateCollectionPracticeExercise(user.ID, collection.ID, v.ID, false)
	require.NoError(t, err)
	require.Equal(t, enums.ExerciseTypeGapTyped, practice.Type)
	require.Equal(t, second, practice.QuestionWord)

	const third = "The host introduced the two shy guests to each other to ___."
	mockGap(t, third, "bite the bullet", "cut corners", "hit the sack")
	pending := exerciseSeedExercise(t, user.ID, enums.ExerciseTypeGapTyped, enums.ExerciseStatusPending, v.ID)
	require.NoError(t, db.DB.Model(&pending).Update("scheduled_for", time.Now().UTC().Add(-time.Minute)).Error)
	due, err := services.GetDuePendingExercises(time.Now().UTC())
	require.NoError(t, err)
	require.Len(t, due, 1)
	state, err := services.PreparePendingGap(due[0])
	require.NoError(t, err)
	require.NotNil(t, state)
	require.Equal(t, third, state.Sentence)
	testkit.MockOpenRouter(t, nil)
	retry, err := services.PreparePendingGap(due[0])
	require.NoError(t, err)
	require.Equal(t, state, retry)
	_, err = services.CreateRandomExerciseOfTypes(user.ID, enums.ExerciseTypeGapTyped)
	require.ErrorIs(t, err, services.ErrGapGenerationFailed)

	other := testkit.CreateUser(t, testkit.WithSettings(models.UserSettings{MainLearningLanguage: enums.LanguageEn}))
	collectionPracticeSeedVocabulary(t, other.ID, v.TranslationID, 0)
	var sentences []string
	for range 3 {
		q, err := services.CreateRandomExerciseOfTypes(other.ID, enums.ExerciseTypeGapChoice)
		require.NoError(t, err)
		sentences = append(sentences, q.QuestionWord)
	}
	require.ElementsMatch(t, []string{idiomGap, second, third}, sentences)
}

func TestGapRejectsCosmeticRepeatsEvenOutsidePromptHistory(t *testing.T) {
	testkit.Truncate(t)
	user, v := gapLearner(t)
	for i := range 12 {
		state := &models.GapState{Language: enums.LanguageEn, Answer: "break the ice", Sentence: fmt.Sprintf("At event %d, the host told a joke to ___.", i)}
		exercise := models.Exercise{
			UserID: user.ID, Type: enums.ExerciseTypeGapChoice, Status: enums.ExerciseStatusCompleted, GapState: state,
			CreatedAt: time.Unix(int64(i), 0).UTC(),
		}
		require.NoError(t, db.DB.Create(&exercise).Error)
	}
	fake := mockGap(t, "AT EVENT 0 the HOST  told a joke to ___!", "bite the bullet", "cut corners", "hit the sack")
	generate := fake.GenerateGapFunc
	calls := 0
	fake.GenerateGapFunc = func(target openrouter.GapTarget) (*openrouter.GeneratedGap, error) {
		calls++
		if calls == 1 {
			require.Len(t, target.PreviousSentences, 8)
			assert.Contains(t, target.PreviousSentences[0], "event 11")
		} else {
			assert.Contains(t, target.PreviousSentences[0], "EVENT 0")
		}
		return generate(target)
	}
	fake.ValidateGapFunc = func(openrouter.GapTarget, openrouter.GeneratedGap) (bool, error) {
		t.Fatal("duplicate sent for validation")
		return false, nil
	}
	q, err := services.CreateRandomExerciseExcludingAudio(user.ID)
	require.NoError(t, err)
	require.False(t, q.Type.IsGap())
	require.Equal(t, 2, calls)
	assert.Nil(t, exerciseLink(t, q.ExerciseID, v.ID).Result)
	var count int64
	require.NoError(t, db.DB.Model(&models.WordGap{}).Count(&count).Error)
	require.Zero(t, count)
}

func TestGapConcurrentRequestsShareVariantsWithoutRepeating(t *testing.T) {
	testkit.Truncate(t)
	user, v := gapLearner(t)
	other := testkit.CreateUser(t, testkit.WithSettings(models.UserSettings{MainLearningLanguage: enums.LanguageEn}))
	collectionPracticeSeedVocabulary(t, other.ID, v.TranslationID, 70)
	var generated atomic.Int32
	fake := mockGap(t, idiomGap, "bite the bullet", "cut corners", "hit the sack")
	fake.GenerateGapFunc = func(openrouter.GapTarget) (*openrouter.GeneratedGap, error) {
		sentence := fmt.Sprintf("At party %d, we played a game to ___.", generated.Add(1))
		return &openrouter.GeneratedGap{Sentence: sentence, Distractors: []string{"bite the bullet", "cut corners", "hit the sack"}}, nil
	}
	const rounds = 5
	var results [rounds * 2]*services.RandomExerciseResult
	var errs [rounds * 2]error
	var group sync.WaitGroup
	for i := range results {
		group.Go(func() {
			if i%2 == 0 {
				results[i], errs[i] = services.CreateRandomExerciseOfTypes(user.ID, enums.ExerciseTypeGapChoice)
			} else {
				results[i], errs[i] = services.CreateRandomExerciseOfTypes(other.ID, enums.ExerciseTypeGapTyped)
			}
		})
	}
	group.Wait()
	seen := [2]map[string]bool{{}, {}}
	for i, result := range results {
		require.NoError(t, errs[i])
		require.False(t, seen[i%2][result.QuestionWord])
		seen[i%2][result.QuestionWord] = true
	}
	require.Equal(t, seen[0], seen[1])
	require.EqualValues(t, rounds, generated.Load())
}

func TestGapTelegramSendRetryPreservesChoiceAndReservesItForWeb(t *testing.T) {
	testkit.Truncate(t)
	user, v := gapLearner(t)
	pending := exerciseSeedExercise(t, user.ID, enums.ExerciseTypeGapChoice, enums.ExerciseStatusPending, v.ID)
	require.NoError(t, db.DB.Model(&pending).Update("scheduled_for", time.Now().UTC().Add(-time.Minute)).Error)
	tg := testkit.MockTelegramAPI(t)
	tg.FailNext("sendMessage")
	mockGap(t, idiomGap, "bite the bullet", "cut corners", "hit the sack")
	runners.ProcessDueExercises()
	first := exerciseReload(t, pending.ID)
	require.Equal(t, enums.ExerciseStatusPending, first.Status)
	require.NotNil(t, first.GapState)
	require.Equal(t, idiomGap, first.GapState.Sentence)

	fake := mockGap(t, idiomGap, "bite the bullet", "cut corners", "hit the sack")
	calls := 0
	fake.GenerateGapFunc = func(target openrouter.GapTarget) (*openrouter.GeneratedGap, error) {
		calls++
		sentence := idiomGap
		if calls == 2 {
			sentence = "The new tutor used a silly puppet to ___ with the children."
		}
		return &openrouter.GeneratedGap{Sentence: sentence, Distractors: []string{"bite the bullet", "cut corners", "hit the sack"}}, nil
	}
	web, err := services.CreateRandomExerciseOfTypes(user.ID, enums.ExerciseTypeGapChoice)
	require.NoError(t, err)
	require.NotEqual(t, idiomGap, web.QuestionWord)
	testkit.MockOpenRouter(t, nil)
	runners.ProcessDueExercises()
	require.Equal(t, enums.ExerciseStatusInProgress, exerciseReload(t, pending.ID).Status)
	sent := tg.RequestsFor("sendMessage")
	require.Len(t, sent, 2)
	require.JSONEq(t, string(sent[0].Body), string(sent[1].Body))
}

func TestGapTelegramRetryHonorsCancellationAfterReadingSnapshot(t *testing.T) {
	testkit.Truncate(t)
	user, v := gapLearner(t)
	user.Settings.Telegram.DailyQuestionsEnabled = true
	_, err := services.UpdateUserSettings(user.ID, user.Settings)
	require.NoError(t, err)
	pending := exerciseSeedExercise(t, user.ID, enums.ExerciseTypeGapChoice, enums.ExerciseStatusPending, v.ID)
	require.NoError(t, db.DB.Model(&pending).Update("scheduled_for", time.Now().UTC().Add(-time.Minute)).Error)
	tg := testkit.MockTelegramAPI(t)
	tg.FailNext("sendMessage")
	mockGap(t, idiomGap, "bite the bullet", "cut corners", "hit the sack")
	runners.ProcessDueExercises()
	require.NotNil(t, exerciseReload(t, pending.ID).GapState)
	require.Equal(t, 1, tg.Count("sendMessage"))

	const hook = "test:cancel_pending_gap_after_read"
	cancelled := false
	require.NoError(t, db.DB.Callback().Query().After("gorm:query").Register(hook, func(tx *gorm.DB) {
		stored, ok := tx.Statement.Dest.(*models.Exercise)
		if !ok || stored.GapState == nil || cancelled {
			return
		}
		cancelled = true
		user.Settings.Telegram.DailyQuestionsEnabled = false
		_, err := services.UpdateUserSettings(user.ID, user.Settings)
		require.NoError(t, err)
	}))
	t.Cleanup(func() { require.NoError(t, db.DB.Callback().Query().Remove(hook)) })
	runners.ProcessDueExercises()
	require.True(t, cancelled)
	require.Equal(t, 1, tg.Count("sendMessage"))
}

func TestQuizAndTelegramFindRareEnabledGapMode(t *testing.T) {
	testkit.Truncate(t)
	user := testkit.CreateUser(t, testkit.WithSettings(models.UserSettings{
		MainLearningLanguage: enums.LanguageEn, TimeZone: "UTC",
		QuizExerciseTypes:     []enums.ExerciseType{enums.ExerciseTypeGapTyped},
		TelegramExerciseTypes: []enums.ExerciseType{enums.ExerciseTypeGapTyped},
		Telegram:              models.UserTelegramSettings{DailyQuestionsCount: 2, DailyQuestionsEnabled: true, DailyQuestionsSchedule: []models.UserTelegramQuestionsScheduleItem{{From: "09:00", To: "18:00"}}},
	}))
	for i := range 100 {
		exerciseSeedVocabulary(t, user.ID, fmt.Sprintf("word%d", i), fmt.Sprintf("parola%d", i), enums.LanguageEn, enums.LanguageIt)
	}
	const hook = "test:count_unavailable_quiz_queries"
	queries := 0
	require.NoError(t, db.DB.Callback().Query().After("gorm:query").Register(hook, func(*gorm.DB) { queries++ }))
	t.Cleanup(func() { require.NoError(t, db.DB.Callback().Query().Remove(hook)) })
	unavailable := testkit.AuthedRequest(t, user, http.MethodPost, "/api/exercises/random", nil)
	testkit.RequireStatus(t, unavailable, http.StatusUnprocessableEntity)
	require.Contains(t, unavailable.Body.String(), "no exercise type available")
	require.Less(t, queries, 10, "unavailable types must not load each word separately")
	target := exerciseSeedVocabulary(t, user.ID, "break the ice", "rompere il ghiaccio", enums.LanguageEn, enums.LanguageIt)
	exerciseSetTranslationKnowledge(t, target.ID, 80)
	mockGap(t, idiomGap, "bite the bullet", "cut corners", "hit the sack")
	rec := testkit.AuthedRequest(t, user, http.MethodPost, "/api/exercises/random", nil)
	testkit.RequireStatus(t, rec, http.StatusOK)
	var exercise gapQuestion
	testkit.DecodeJSON(t, rec, &exercise)
	require.Equal(t, enums.ExerciseTypeGapTyped, exercise.Type)

	require.Equal(t, 1, services.GenerateExercises(user, time.Now()))
	var pending models.Exercise
	require.NoError(t, db.DB.Where("user_id = ? AND status = ?", user.ID, enums.ExerciseStatusPending).Take(&pending).Error)
	require.Equal(t, enums.ExerciseTypeGapTyped, pending.Type)
}

func TestScheduledGapReplacedWhenOnlyEnabledModeNoLongerFits(t *testing.T) {
	testkit.Truncate(t)
	user := testkit.CreateUser(t, testkit.WithSettings(models.UserSettings{MainLearningLanguage: enums.LanguageEn, TelegramExerciseTypes: []enums.ExerciseType{enums.ExerciseTypeGapChoice}, Telegram: models.UserTelegramSettings{BotEnabled: true}}))
	first := exerciseSeedVocabulary(t, user.ID, "paper", "carta", enums.LanguageEn, enums.LanguageIt)
	second := exerciseSeedVocabulary(t, user.ID, "book", "libro", enums.LanguageEn, enums.LanguageIt)
	pending := exerciseSeedExercise(t, user.ID, enums.ExerciseTypeGapChoice, enums.ExerciseStatusPending, first.ID)
	now := time.Now().UTC().Truncate(time.Microsecond)
	require.NoError(t, db.DB.Model(&pending).Update("scheduled_for", now).Error)
	exerciseSetTranslationKnowledge(t, first.ID, 80)
	due, err := services.GetDuePendingExercises(now)
	require.NoError(t, err)
	require.Len(t, due, 1)
	state, err := services.PreparePendingGap(due[0])
	require.NoError(t, err)
	require.Nil(t, state)
	due, err = services.GetDuePendingExercises(now)
	require.NoError(t, err)
	require.Len(t, due, 1)
	require.Equal(t, second.ID, due[0].VocabularyID)
	require.Equal(t, enums.ExerciseTypeGapChoice, due[0].ExerciseType)
}
