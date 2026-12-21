package services

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"
	"termorize/src/ai"
	"termorize/src/config"
	"termorize/src/enums"
	"termorize/src/integrations/jev"
	"termorize/src/integrations/openrouter"
	"time"
)

type AITestInput struct {
	Text                string         `json:"text"`
	Language            enums.Language `json:"language"`
	Translation         string         `json:"translation"`
	TranslationLanguage enums.Language `json:"translation_language"`
	Description         string         `json:"description"`
	Sentence            string         `json:"sentence"`
	Distractors         []string       `json:"distractors"`
	PreviousSentences   []string       `json:"previous_sentences"`
	Idiom               bool           `json:"idiom"`
}

type AITestResult struct {
	ai.Trace
	DurationMS int64  `json:"duration_ms"`
	Output     any    `json:"output,omitempty"`
	Audio      string `json:"audio,omitempty"`
	Error      string `json:"error,omitempty"`
}

func validateAITestInput(id ai.UseCase, input AITestInput) error {
	invalid := func(message string) error { return fmt.Errorf("%w: %s", ai.ErrInvalidSetting, message) }
	if strings.TrimSpace(input.Text) == "" || len([]rune(input.Text)) > 4000 {
		return invalid("test text must contain 1–4000 characters")
	}
	if id == ai.CollectionGeneration {
		return nil
	}
	if !enums.IsSupportedLanguage(input.Language) {
		return invalid("unsupported test language")
	}
	if id == ai.DescriptionGeneration || id == ai.IdiomTranslation || id == ai.GapGeneration || id == ai.GapValidation {
		if !enums.IsSupportedLanguage(input.TranslationLanguage) {
			return invalid("unsupported translation language")
		}
	}
	if id == ai.DescriptionGeneration || id == ai.GapGeneration || id == ai.GapValidation {
		if strings.TrimSpace(input.Translation) == "" || len([]rune(input.Translation)) > 2000 {
			return invalid("a translation of at most 2000 characters is required")
		}
	}
	if id == ai.DescriptionValidation && (strings.TrimSpace(input.Description) == "" || len([]rune(input.Description)) > 2000) {
		return invalid("a description of at most 2000 characters is required")
	}
	if len(input.PreviousSentences) > 10 {
		return invalid("at most ten previous sentences are allowed")
	}
	for _, text := range input.PreviousSentences {
		if len([]rune(text)) > 2000 {
			return invalid("a previous sentence exceeds 2000 characters")
		}
	}
	if id == ai.GapValidation {
		if strings.TrimSpace(input.Sentence) == "" || len([]rune(input.Sentence)) > 2000 || len(input.Distractors) != 3 {
			return invalid("a sentence and three distractors are required")
		}
		for _, text := range input.Distractors {
			if strings.TrimSpace(text) == "" || len([]rune(text)) > 2000 {
				return invalid("each distractor must contain 1–2000 characters")
			}
		}
	}
	return nil
}

func TestAIUseCase(ctx context.Context, setting ai.Setting, input AITestInput) (*AITestResult, error) {
	id := ai.UseCase(setting.UseCase)
	if err := validateAITestInput(id, input); err != nil {
		return nil, err
	}
	if err := openrouter.ValidateSettingModel(ctx, setting.AIUseCaseSetting); err != nil {
		return nil, err
	}
	setting.Custom = true
	result := &AITestResult{Trace: ai.Trace{Model: setting.Model}}
	client := openrouter.NewPreviewClient(ctx, setting, &result.Trace)
	started := time.Now()
	var err error
	switch id {
	case ai.DescriptionGeneration:
		result.Output, err = client.GenerateDescription(input.Text, input.Language.DisplayName(), input.Translation, input.TranslationLanguage.DisplayName(), input.Language.DisplayName())
	case ai.DescriptionValidation:
		var contains bool
		contains, err = client.DescriptionContainsAnswerForm(input.Text, input.Language.DisplayName(), input.Description)
		result.Output = map[string]bool{"contains_answer_form": contains}
	case ai.IdiomDescription:
		result.Output, err = client.GenerateIdiomDescription(ctx, input.Text, input.Language.DisplayName())
	case ai.IdiomTranslation:
		var text string
		text, err = client.TranslateIdiom(ctx, input.Text, input.Language.DisplayName(), input.TranslationLanguage.DisplayName())
		result.Output = map[string]string{"translation": text}
	case ai.CollectionGeneration:
		result.Output, err = client.GenerateCollection(input.Text, enums.AllLanguages())
	case ai.GapGeneration, ai.GapValidation:
		target := openrouter.GapTarget{Answer: input.Text, Language: input.Language.DisplayName(), Translation: input.Translation, TranslationLanguage: input.TranslationLanguage.DisplayName(), Idiom: input.Idiom, PreviousSentences: input.PreviousSentences}
		if id == ai.GapGeneration {
			result.Output, err = client.GenerateGap(target)
		} else {
			var valid bool
			valid, err = client.ValidateGap(target, openrouter.GeneratedGap{Sentence: input.Sentence, Distractors: input.Distractors})
			result.Output = map[string]bool{"valid": valid}
		}
	case ai.Classification:
		classifier := jev.NewClient(config.GetOpenRouterApiKey())
		classifier.Model, classifier.Trace = setting.Model, &result.Trace
		var category enums.PartOfSpeech
		category, err = classifier.Classify(ctx, input.Text, input.Language)
		result.Output = map[string]enums.PartOfSpeech{"category": category}
	case ai.Speech, ai.SpeechFallback:
		speech := ai.SpeechConfig(setting, string(input.Language))
		var audio []byte
		audio, err = openrouter.NewPreviewSpeechClient(ctx, speech.Model, speech.Voice, speech.ResponseFormat, &result.Trace).
			GenerateSpeech(openrouter.SpeechInput(input.Text, input.Language.DisplayName(), speech.LanguagePrompt))
		if err == nil {
			result.Audio = base64.StdEncoding.EncodeToString(audio)
		}
	}
	result.DurationMS = time.Since(started).Milliseconds()
	if err != nil {
		result.Output = nil
		result.Error = err.Error()
		if key := config.GetOpenRouterApiKey(); key != "" {
			result.Error = strings.ReplaceAll(result.Error, key, "[redacted]")
		}
	}
	return result, nil
}
