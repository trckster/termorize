package openrouter

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"termorize/src/config"
	"termorize/src/logger"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCollectionPromptRequiresPortugueseNounArticles(t *testing.T) {
	prompt := buildSystemPrompt([]string{"en", "pt", "uk"})

	require.Contains(t, prompt, "Spanish, French, or Portuguese")
	require.Contains(t, prompt, "a perna")
}

func TestDescriptionPromptRequiresAClueInTheRequestedLanguage(t *testing.T) {
	prompt := buildDescriptionSystemPrompt("Ukrainian")

	require.Contains(t, prompt, "in Ukrainian")
	require.Contains(t, prompt, "Do not include the given text")
	require.Contains(t, prompt, "a direct translation")
	require.Contains(t, prompt, "Use the supplied translation to identify the specific meaning")
	require.Contains(t, prompt, `{"description": string}`)
}

func TestDescriptionValidationPromptChecksMorphology(t *testing.T) {
	prompt := buildDescriptionValidationSystemPrompt()

	require.Contains(t, prompt, "inflected, conjugated, declined, irregular, derived")
	require.Contains(t, prompt, `{"contains_answer_form": boolean}`)
}

type descriptionRoundTripper func(*http.Request) (*http.Response, error)

func (f descriptionRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func setupClientTestConfig(t *testing.T) {
	t.Helper()
	logger.UseNop()
	for _, key := range []string{"SECRET", "DB_USER", "DB_PASSWORD", "TELEGRAM_BOT_TOKEN", "TELEGRAM_LOGIN_CLIENT_ID", "TELEGRAM_LOGIN_CLIENT_SECRET", "GOOGLE_API_KEY"} {
		t.Setenv(key, "test")
	}
	config.LoadEnv()
}

func TestDescriptionRequestsUseSelectedModelAndSupportedSampling(t *testing.T) {
	setupClientTestConfig(t)
	for _, model := range []string{"google/gemini-3.1-pro-preview", "moonshotai/kimi-k2.6", "openai/gpt-6-sol"} {
		t.Run(model, func(t *testing.T) {
			calls := 0
			c := &client{apiKey: "test", model: model, http: &http.Client{Transport: descriptionRoundTripper(func(r *http.Request) (*http.Response, error) {
				var request map[string]any
				require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
				require.Equal(t, model, request["model"])
				if model == "openai/gpt-6-sol" {
					require.NotContains(t, request, "temperature")
				} else if model == "google/gemini-3.1-pro-preview" {
					require.Equal(t, float64(1), request["temperature"])
				} else {
					require.Contains(t, request, "temperature")
				}
				if calls == 0 {
					messages := request["messages"].([]any)
					require.Equal(t, "user", messages[1].(map[string]any)["role"])
					require.Equal(t, `Describe the concept represented by "cat" in English, whose translation is "il gatto" in Italian.`, messages[1].(map[string]any)["content"])
				}
				content := `{"description":"A small pet that purrs."}`
				if calls > 0 {
					content = `{"contains_answer_form":false}`
				}
				calls++
				payload, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": content}}}})
				return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(payload)), Header: make(http.Header)}, nil
			})}}
			result, err := c.GenerateDescription("cat", "English", "il gatto", "Italian", "English")
			require.NoError(t, err)
			contains, err := c.DescriptionContainsAnswerForm("cat", "English", result.Description)
			require.NoError(t, err)
			require.False(t, contains)
			require.Equal(t, 2, calls)
		})
	}
}

func TestExplicitRegenerationUsesTheIndependentValidatorSampling(t *testing.T) {
	setupClientTestConfig(t)
	c := NewClientWithModel("openai/gpt-6-sol").(*client)
	c.apiKey = "test"
	calls := 0
	c.http.Transport = descriptionRoundTripper(func(r *http.Request) (*http.Response, error) {
		var request chatRequest
		require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
		content := `{"description":"A small pet that purrs."}`
		if calls == 0 {
			require.Equal(t, "openai/gpt-6-sol", request.Model)
			require.Nil(t, request.Temperature)
		} else {
			require.Equal(t, config.GetOpenRouterModel(), request.Model)
			require.NotNil(t, request.Temperature)
			require.Equal(t, float64(1), *request.Temperature)
			content = `{"contains_answer_form":false}`
		}
		calls++
		payload, err := json.Marshal(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": content}}}})
		require.NoError(t, err)
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(payload))}, nil
	})
	description, err := c.GenerateDescription("cat", "English", "gatto", "Italian", "English")
	require.NoError(t, err)
	leaks, err := c.DescriptionContainsAnswerForm("cat", "English", description.Description)
	require.NoError(t, err)
	require.False(t, leaks)
	require.Equal(t, 2, calls)
}

func TestGapRequestsUseTranslationContextAndRequireExplicitValidation(t *testing.T) {
	setupClientTestConfig(t)
	target := GapTarget{Answer: "break the ice", Language: "English", Translation: "rompere il ghiaccio", TranslationLanguage: "Italian", Idiom: true, PreviousSentences: []string{"A name game helped us ___."}}
	calls := 0
	c := &client{apiKey: "test", model: "openai/gpt-6-sol", http: &http.Client{Transport: descriptionRoundTripper(func(r *http.Request) (*http.Response, error) {
		var request chatRequest
		require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
		require.Equal(t, "openai/gpt-6-sol", request.Model)
		require.Nil(t, request.Temperature)
		require.Equal(t, "json_object", request.ResponseFormat.Type)
		require.Len(t, request.Messages, 2)
		require.Equal(t, "system", request.Messages[0].Role)
		require.Equal(t, "user", request.Messages[1].Role)
		var input GapTarget
		require.NoError(t, json.Unmarshal([]byte(request.Messages[1].Content), &input))
		require.Equal(t, target, input)
		content := `{"sentence":"To ___, Alex told a joke.","distractors":["cut corners","bite the bullet","hit the sack"]}`
		if calls > 0 {
			require.Contains(t, request.Messages[1].Content, "hit the sack")
			require.Contains(t, request.Messages[1].Content, "Alex told a joke")
			content = `{"valid":true}`
			if calls == 2 {
				content = `{}`
			}
		}
		calls++
		payload, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": content}}}})
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(payload))}, nil
	})}}
	gap, err := c.GenerateGap(target)
	require.NoError(t, err)
	require.Len(t, gap.Distractors, 3)
	valid, err := c.ValidateGap(target, *gap)
	require.NoError(t, err)
	require.True(t, valid)
	valid, err = c.ValidateGap(target, *gap)
	require.Error(t, err)
	require.False(t, valid)
}
