package tests

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"termorize/src/ai"
	"termorize/src/config"
	"termorize/src/data/db"
	"termorize/src/enums"
	"termorize/src/integrations/jev"
	"termorize/src/integrations/openrouter"
	"termorize/src/models"
	"termorize/src/services"
	"termorize/src/testkit"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var realAIClient = openrouter.NewClient

type aiTransport func(*http.Request) (*http.Response, error)

func (f aiTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func setupAICatalog(t *testing.T) {
	t.Helper()
	original := openrouter.ListModels
	openrouter.ListModels = func(context.Context) ([]openrouter.Model, error) {
		var result []openrouter.Model
		for _, kind := range []string{"text", "decisions", "speech"} {
			for _, suffix := range []string{"one", "two"} {
				model := openrouter.Model{ID: "test/" + kind + "-" + suffix, Name: kind + suffix, SupportedParameters: []string{"response_format", "reasoning"}, SupportedVoices: []string{"Voice"}}
				model.Architecture.InputModalities = []string{"text"}
				model.Architecture.OutputModalities = []string{kind}
				switch kind {
				case "text":
					model.Endpoints = []string{"/api/v1/chat/completions"}
				case "decisions":
					model.Endpoints = []string{"/api/v1/decisions"}
				case "speech":
					model.Endpoints = []string{"/api/v1/audio/speech"}
				}
				result = append(result, model)
			}
		}
		return result, nil
	}
	t.Cleanup(func() { openrouter.ListModels = original })
}

func setupAITransport(t *testing.T, fn aiTransport) {
	t.Helper()
	key, present := os.LookupEnv("OPENROUTER_API_KEY")
	t.Setenv("OPENROUTER_API_KEY", "ai-test-key")
	config.LoadEnv()
	original := http.DefaultTransport
	http.DefaultTransport = fn
	t.Cleanup(func() {
		http.DefaultTransport = original
		if present {
			_ = os.Setenv("OPENROUTER_API_KEY", key)
		} else {
			_ = os.Unsetenv("OPENROUTER_API_KEY")
		}
		config.LoadEnv()
	})
}

func TestAdminAIAuthorizationAndDefaultInventory(t *testing.T) {
	testkit.Truncate(t)
	setupAICatalog(t)
	user := testkit.CreateUser(t)
	for _, endpoint := range []struct{ method, path string }{
		{"GET", "/api/admin/ai/settings"}, {"GET", "/api/admin/ai/models"},
		{"PUT", "/api/admin/ai/settings/description_generation"}, {"DELETE", "/api/admin/ai/settings/description_generation"},
		{"POST", "/api/admin/ai/test/description_generation"},
	} {
		testkit.RequireStatus(t, testkit.Request(t, endpoint.method, endpoint.path, nil), http.StatusUnauthorized)
		testkit.RequireStatus(t, testkit.AuthedRequest(t, user, endpoint.method, endpoint.path, nil), http.StatusForbidden)
	}
	admin := testkit.CreateUser(t, testkit.WithAdmin())
	response := testkit.AuthedRequest(t, admin, "GET", "/api/admin/ai/settings", nil)
	testkit.RequireStatus(t, response, http.StatusOK)
	var result struct {
		UseCases []ai.Definition `json:"use_cases"`
		Settings []ai.Setting    `json:"settings"`
	}
	testkit.DecodeJSON(t, response, &result)
	require.Len(t, result.UseCases, 10)
	require.Len(t, result.Settings, 10)
	for _, setting := range result.Settings {
		assert.Equal(t, ai.Default(ai.UseCase(setting.UseCase)), setting)
	}
	response = testkit.AuthedRequest(t, admin, "GET", "/api/admin/ai/models", nil)
	testkit.RequireStatus(t, response, http.StatusOK)
	assert.NotContains(t, response.Body.String(), "api_key")
}

func TestAdminAISavesPerCaseAndResetsWithoutCatalog(t *testing.T) {
	testkit.Truncate(t)
	setupAICatalog(t)
	admin := testkit.CreateUser(t, testkit.WithAdmin())
	for _, id := range []ai.UseCase{ai.DescriptionGeneration, ai.DescriptionValidation} {
		setting := models.AIUseCaseSetting{Model: "test/text-one", Reasoning: "low"}
		if id == ai.DescriptionValidation {
			setting.Model = "test/text-two"
		}
		response := testkit.AuthedRequest(t, admin, "PUT", "/api/admin/ai/settings/"+string(id), setting)
		testkit.RequireStatus(t, response, http.StatusOK)
		loaded, err := ai.Get(context.Background(), id)
		require.NoError(t, err)
		assert.Equal(t, setting.Model, loaded.Model)
		assert.Equal(t, "low", loaded.Reasoning)
		assert.True(t, loaded.Custom)
		assert.False(t, loaded.UpdatedAt.IsZero())
	}
	unrelated, err := ai.Get(context.Background(), ai.GapGeneration)
	require.NoError(t, err)
	assert.Equal(t, ai.Default(ai.GapGeneration), unrelated)
	openrouter.ListModels = func(context.Context) ([]openrouter.Model, error) { return nil, errors.New("offline") }
	testkit.RequireStatus(t, testkit.AuthedRequest(t, admin, "DELETE", "/api/admin/ai/settings/description_generation", nil), http.StatusOK)
	reset, err := ai.Get(context.Background(), ai.DescriptionGeneration)
	require.NoError(t, err)
	assert.Equal(t, ai.Default(ai.DescriptionGeneration), reset)
	validator, err := ai.Get(context.Background(), ai.DescriptionValidation)
	require.NoError(t, err)
	assert.Equal(t, "test/text-two", validator.Model)
}

func TestAdminAIRejectsInvalidSettingsAndInputsBeforeCallingProvider(t *testing.T) {
	testkit.Truncate(t)
	setupAICatalog(t)
	setupAITransport(t, func(*http.Request) (*http.Response, error) {
		t.Fatal("invalid inputs must not spend money")
		return nil, errors.New("unexpected request")
	})
	admin := testkit.CreateUser(t, testkit.WithAdmin())
	for _, tc := range []struct {
		id      string
		setting models.AIUseCaseSetting
	}{
		{"unknown", models.AIUseCaseSetting{Model: "test/text-one"}},
		{"description_generation", models.AIUseCaseSetting{Model: "missing/model"}},
		{"description_generation", models.AIUseCaseSetting{Model: "test/speech-one"}},
		{"description_generation", models.AIUseCaseSetting{Model: "test/text-one", Reasoning: "invalid"}},
		{"classification", models.AIUseCaseSetting{Model: "test/text-one"}},
		{"speech", models.AIUseCaseSetting{Model: "test/speech-one", ResponseFormat: "wav", Voice: "Voice"}},
		{"speech", models.AIUseCaseSetting{Model: "test/speech-one", ResponseFormat: "pcm", Voice: "Voice"}},
		{"speech", models.AIUseCaseSetting{Model: "test/speech-one", ResponseFormat: "mp3"}},
	} {
		testkit.RequireStatus(t, testkit.AuthedRequest(t, admin, "PUT", "/api/admin/ai/settings/"+tc.id, tc.setting), http.StatusBadRequest)
	}
	for _, input := range []services.AITestInput{
		{}, {Text: "cat", Language: "xx"}, {Text: "cat", Language: "en", TranslationLanguage: "xx"},
		{Text: "cat", Language: "en", TranslationLanguage: "it"},
		{Text: strings.Repeat("a", 4001), Language: "en", Translation: "gatto", TranslationLanguage: "it"},
	} {
		testkit.RequireStatus(t, testkit.AuthedRequest(t, admin, "POST", "/api/admin/ai/test/description_generation", map[string]any{"setting": models.AIUseCaseSetting{Model: "test/text-one"}, "input": input}), http.StatusBadRequest)
	}
	var count int64
	require.NoError(t, db.DB.Model(&models.AIUseCaseSetting{}).Count(&count).Error)
	assert.Zero(t, count)
}

func TestAdminAITextTestsUseProductionPromptsAndIndependentModels(t *testing.T) {
	testkit.Truncate(t)
	setupAICatalog(t)
	admin := testkit.CreateUser(t, testkit.WithAdmin())
	input := services.AITestInput{Text: "cat", Language: "en", Translation: "gatto", TranslationLanguage: "it", Description: "A pet that purrs.", Sentence: "The ___ purrs.", Distractors: []string{"dog", "cow", "pig"}, PreviousSentences: []string{"I feed the ___."}}
	var requests []json.RawMessage
	setupAITransport(t, func(r *http.Request) (*http.Response, error) {
		require.Equal(t, "https://openrouter.ai/api/v1/chat/completions", r.URL.String())
		data, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		requests = append(requests, data)
		body := `{"choices":[{"message":{"content":"{\"description\":\"A pet that purrs.\",\"contains_answer_form\":false,\"translation\":\"gatto\",\"title\":\"Pets\",\"translations\":[],\"sentence\":\"The ___ purrs.\",\"distractors\":[\"dog\",\"cow\",\"pig\"],\"valid\":true}"}}],"usage":{"prompt_tokens":25,"completion_tokens":12,"cost":0.00005},"model":"test/text-one","provider":"Fake"}`
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})
	for _, id := range []ai.UseCase{ai.DescriptionGeneration, ai.DescriptionValidation, ai.IdiomDescription, ai.IdiomTranslation, ai.CollectionGeneration, ai.GapGeneration, ai.GapValidation} {
		t.Run(string(id), func(t *testing.T) {
			setting := models.AIUseCaseSetting{UseCase: string(id), Model: "test/text-one", Reasoning: "low"}
			testkit.RequireStatus(t, testkit.AuthedRequest(t, admin, "PUT", "/api/admin/ai/settings/"+string(id), setting), http.StatusOK)
			requests = nil
			response := testkit.AuthedRequest(t, admin, "POST", "/api/admin/ai/test/"+string(id), map[string]any{"setting": setting, "input": input})
			testkit.RequireStatus(t, response, http.StatusOK)
			var preview services.AITestResult
			testkit.DecodeJSON(t, response, &preview)
			require.Empty(t, preview.Error)
			require.Len(t, requests, 1, "one explicit test must make one paid request")
			assert.JSONEq(t, string(requests[0]), string(preview.Request))
			assert.Contains(t, string(preview.Usage), `"cost":0.00005`)
			c := realAIClient()
			var err error
			target := openrouter.GapTarget{Answer: input.Text, Language: "English", Translation: input.Translation, TranslationLanguage: "Italian", PreviousSentences: input.PreviousSentences}
			switch id {
			case ai.DescriptionGeneration:
				_, err = c.GenerateDescription(input.Text, "English", input.Translation, "Italian", "English")
			case ai.DescriptionValidation:
				_, err = c.DescriptionContainsAnswerForm(input.Text, "English", input.Description)
			case ai.IdiomDescription:
				_, err = c.GenerateIdiomDescription(context.Background(), input.Text, "English")
			case ai.IdiomTranslation:
				_, err = c.TranslateIdiom(context.Background(), input.Text, "English", "Italian")
			case ai.CollectionGeneration:
				_, err = c.GenerateCollection(input.Text, enums.AllLanguages())
			case ai.GapGeneration:
				_, err = c.GenerateGap(target)
			case ai.GapValidation:
				_, err = c.ValidateGap(target, openrouter.GeneratedGap{Sentence: input.Sentence, Distractors: input.Distractors})
			}
			require.NoError(t, err)
			require.Len(t, requests, 2)
			assert.JSONEq(t, string(requests[0]), string(requests[1]), "preview must use exactly the production request")
			assert.NotContains(t, string(requests[1]), "temperature")
			assert.NotContains(t, string(requests[1]), "max_tokens")
			setting.Model = "test/text-two"
			_, err = ai.Save(context.Background(), setting)
			require.NoError(t, err)
		})
	}
	for _, table := range []string{"word_descriptions", "word_gaps", "collections", "translations", "words"} {
		var count int64
		require.NoError(t, db.DB.Table(table).Count(&count).Error)
		assert.Zero(t, count, "tests must not populate shared content: %s", table)
	}
}

func TestAdminAIClassificationUsesLiveSettingsOnAnExistingWorkerClient(t *testing.T) {
	testkit.Truncate(t)
	setupAICatalog(t)
	admin := testkit.CreateUser(t, testkit.WithAdmin())
	var bodies []json.RawMessage
	setupAITransport(t, func(r *http.Request) (*http.Response, error) {
		require.Equal(t, jev.Endpoint, r.URL.String())
		body, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		bodies = append(bodies, body)
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"answers":{"category":{"choice":"noun","confidence":0.99}}}`))}, nil
	})
	workerClient := jev.NewClient("ai-test-key")
	for _, model := range []string{"test/decisions-one", "test/decisions-two"} {
		setting := models.AIUseCaseSetting{UseCase: string(ai.Classification), Model: model}
		testkit.RequireStatus(t, testkit.AuthedRequest(t, admin, "PUT", "/api/admin/ai/settings/classification", setting), http.StatusOK)
		category, err := workerClient.Classify(context.Background(), "cat", enums.LanguageEn)
		require.NoError(t, err)
		assert.Equal(t, enums.PartOfSpeechNoun, category)
		response := testkit.AuthedRequest(t, admin, "POST", "/api/admin/ai/test/classification", map[string]any{"setting": setting, "input": services.AITestInput{Text: "cat", Language: "en"}})
		testkit.RequireStatus(t, response, http.StatusOK)
		assert.JSONEq(t, string(bodies[len(bodies)-2]), string(bodies[len(bodies)-1]))
		assert.Contains(t, string(bodies[len(bodies)-1]), model)
	}
}

func TestAdminAISpeechTestsDoNotFallBackOrSaveAudio(t *testing.T) {
	testkit.Truncate(t)
	setupAICatalog(t)
	admin := testkit.CreateUser(t, testkit.WithAdmin())
	original := openrouter.NewSpeechClient
	defer func() { openrouter.NewSpeechClient = original }()
	calls := 0
	openrouter.NewSpeechClient = func(model, voice, format string) openrouter.SpeechClient {
		assert.Equal(t, "test/speech-one", model)
		assert.Equal(t, "Voice", voice)
		assert.Equal(t, "mp3", format)
		return &testkit.FakeOpenRouterSpeech{GenerateFunc: func(input string) ([]byte, error) {
			calls++
			assert.Equal(t, openrouter.SpeechInput("gatto", "Italian", true), input)
			return []byte("test-audio"), nil
		}}
	}
	for _, id := range []ai.UseCase{ai.Speech, ai.SpeechFallback} {
		setting := models.AIUseCaseSetting{Model: "test/speech-one", Voice: "Voice", ResponseFormat: "mp3", LanguagePrompt: true}
		testkit.RequireStatus(t, testkit.AuthedRequest(t, admin, "PUT", "/api/admin/ai/settings/"+string(id), setting), http.StatusOK)
		response := testkit.AuthedRequest(t, admin, "POST", "/api/admin/ai/test/"+string(id), map[string]any{"setting": setting, "input": services.AITestInput{Text: "gatto", Language: "it"}})
		testkit.RequireStatus(t, response, http.StatusOK)
		var preview services.AITestResult
		testkit.DecodeJSON(t, response, &preview)
		assert.Empty(t, preview.Error)
		assert.Equal(t, "dGVzdC1hdWRpbw==", preview.Audio)
	}
	assert.Equal(t, 2, calls)
	configs, err := ai.SpeechConfigs(context.Background(), "it")
	require.NoError(t, err)
	for _, c := range configs {
		assert.Equal(t, "test/speech-one", c.Model)
		assert.Equal(t, "Voice", c.Voice)
		assert.True(t, c.LanguagePrompt)
	}
	var count int64
	require.NoError(t, db.DB.Model(&models.WordPronunciation{}).Count(&count).Error)
	assert.Zero(t, count)
}

func TestAdminAIFailedUnsavedTestKeepsSettingsAndReturnsPrompt(t *testing.T) {
	testkit.Truncate(t)
	setupAICatalog(t)
	setupAITransport(t, func(*http.Request) (*http.Response, error) { return nil, errors.New("upstream failed ai-test-key") })
	admin := testkit.CreateUser(t, testkit.WithAdmin())
	response := testkit.AuthedRequest(t, admin, "POST", "/api/admin/ai/test/description_validation", map[string]any{
		"setting": models.AIUseCaseSetting{Model: "test/text-two"}, "input": services.AITestInput{Text: "cat", Language: "en", Description: "A pet."},
	})
	testkit.RequireStatus(t, response, http.StatusOK)
	var result services.AITestResult
	testkit.DecodeJSON(t, response, &result)
	assert.Contains(t, result.Error, "upstream failed")
	assert.NotContains(t, response.Body.String(), "ai-test-key")
	assert.Contains(t, string(result.Request), "test/text-two")
	setting, err := ai.Get(context.Background(), ai.DescriptionValidation)
	require.NoError(t, err)
	assert.Equal(t, ai.Default(ai.DescriptionValidation), setting)
}

func TestConfiguredDescriptionPipelineStoresGeneratorModelAndKeepsCachedContent(t *testing.T) {
	testkit.Truncate(t)
	oldFactory := openrouter.NewClient
	openrouter.NewClient = realAIClient
	t.Cleanup(func() { openrouter.NewClient = oldFactory })
	testkit.MockGoogleTranslate(t, &testkit.FakeGoogleTranslate{DetectFunc: func(string) (string, error) { return "en", nil }})
	for id, model := range map[ai.UseCase]string{ai.DescriptionGeneration: "test/generator", ai.DescriptionValidation: "test/validator"} {
		_, err := ai.Save(context.Background(), models.AIUseCaseSetting{UseCase: string(id), Model: model, Reasoning: "low"})
		require.NoError(t, err)
	}
	var usedModels []string
	setupAITransport(t, func(r *http.Request) (*http.Response, error) {
		var request struct {
			Model string `json:"model"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
		usedModels = append(usedModels, request.Model)
		content := `{"description":"A small pet that purrs."}`
		if request.Model == "test/validator" {
			content = `{"contains_answer_form":false}`
		}
		body, err := json.Marshal(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": content}}}})
		require.NoError(t, err)
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(string(body)))}, nil
	})
	word := models.Word{Word: "cat", Language: enums.LanguageEn}
	translation := models.Word{Word: "gatto", Language: enums.LanguageIt}
	require.NoError(t, db.DB.Create(&word).Error)
	require.NoError(t, db.DB.Create(&translation).Error)
	description, err := services.GetOrCreateWordDescription(word.ID, translation.ID)
	require.NoError(t, err)
	assert.Equal(t, []string{"test/generator", "test/validator"}, usedModels)
	assert.Equal(t, "test/generator", description.Model)
	_, err = ai.Save(context.Background(), models.AIUseCaseSetting{UseCase: string(ai.DescriptionGeneration), Model: "test/new-generator"})
	require.NoError(t, err)
	cached, err := services.GetOrCreateWordDescription(word.ID, translation.ID)
	require.NoError(t, err)
	assert.Equal(t, description.ID, cached.ID)
	assert.Len(t, usedModels, 2)
}
