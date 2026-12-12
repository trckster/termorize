package testkit

import (
	"context"
	"testing"

	"termorize/src/integrations/google"
	"termorize/src/integrations/openrouter"
	"termorize/src/integrations/telegram"
)

type FakeGoogleTranslate struct {
	TranslateFunc func(text, sourceLang, targetLang string) (string, error)
	DetectFunc    func(text string) (string, error)
}

func (f *FakeGoogleTranslate) Translate(text, sourceLang, targetLang string) (string, error) {
	if f.TranslateFunc != nil {
		return f.TranslateFunc(text, sourceLang, targetLang)
	}
	return "translated:" + text, nil
}

func (f *FakeGoogleTranslate) DetectLanguage(text string) (string, error) {
	if f.DetectFunc != nil {
		return f.DetectFunc(text)
	}
	return "en", nil
}

func MockGoogleTranslate(t *testing.T, fake *FakeGoogleTranslate) *FakeGoogleTranslate {
	t.Helper()
	if fake == nil {
		fake = &FakeGoogleTranslate{}
	}

	original := google.NewTranslateClient
	google.NewTranslateClient = func() google.TranslateClient { return fake }
	t.Cleanup(func() { google.NewTranslateClient = original })

	return fake
}

type FakeOpenRouter struct {
	GenerateGapFunc                   func(openrouter.GapTarget) (*openrouter.GeneratedGap, error)
	ValidateGapFunc                   func(openrouter.GapTarget, openrouter.GeneratedGap) (bool, error)
	TranslateIdiomFunc                func(context.Context, string, string, string) (string, error)
	GenerateFunc                      func(prompt string, allowedLanguages []string) (*openrouter.GeneratedCollection, error)
	GenerateDescriptionFunc           func(word, wordLanguage, translation, translationLanguage, descriptionLanguage string) (*openrouter.GeneratedDescription, error)
	GenerateIdiomDescriptionFunc      func(ctx context.Context, idiom, language string) (*openrouter.GeneratedDescription, error)
	DescriptionContainsAnswerFormFunc func(word, wordLanguage, description string) (bool, error)
}

func (f *FakeOpenRouter) TranslateIdiom(ctx context.Context, idiom, sourceLanguage, targetLanguage string) (string, error) {
	if f.TranslateIdiomFunc != nil {
		return f.TranslateIdiomFunc(ctx, idiom, sourceLanguage, targetLanguage)
	}
	return "figurative meaning", nil
}

func (f *FakeOpenRouter) GenerateIdiomDescription(ctx context.Context, idiom, language string) (*openrouter.GeneratedDescription, error) {
	if f.GenerateIdiomDescriptionFunc != nil {
		return f.GenerateIdiomDescriptionFunc(ctx, idiom, language)
	}
	return &openrouter.GeneratedDescription{Description: "a brief figurative meaning"}, nil
}

func (f *FakeOpenRouter) GenerateDescription(word, wordLanguage, translation, translationLanguage, descriptionLanguage string) (*openrouter.GeneratedDescription, error) {
	if f.GenerateDescriptionFunc != nil {
		return f.GenerateDescriptionFunc(word, wordLanguage, translation, translationLanguage, descriptionLanguage)
	}
	return &openrouter.GeneratedDescription{Description: "A short clue in " + descriptionLanguage + "."}, nil
}

func (f *FakeOpenRouter) DescriptionContainsAnswerForm(word, wordLanguage, description string) (bool, error) {
	if f.DescriptionContainsAnswerFormFunc != nil {
		return f.DescriptionContainsAnswerFormFunc(word, wordLanguage, description)
	}
	return false, nil
}

type FakeOpenRouterSpeech struct {
	GenerateFunc func(input string) ([]byte, error)
}

func (f *FakeOpenRouterSpeech) GenerateSpeech(input string) ([]byte, error) {
	if f.GenerateFunc != nil {
		return f.GenerateFunc(input)
	}
	return []byte("test-mp3:" + input), nil
}

func (f *FakeOpenRouter) GenerateCollection(prompt string, allowedLanguages []string) (*openrouter.GeneratedCollection, error) {
	if f.GenerateFunc != nil {
		return f.GenerateFunc(prompt, allowedLanguages)
	}
	return &openrouter.GeneratedCollection{
		Title:        "Test Collection",
		Translations: []openrouter.GeneratedTranslation{},
	}, nil
}

func MockOpenRouter(t *testing.T, fake *FakeOpenRouter) *FakeOpenRouter {
	t.Helper()
	if fake == nil {
		fake = &FakeOpenRouter{}
	}

	original := openrouter.NewClient
	openrouter.NewClient = func() openrouter.Client { return fake }
	t.Cleanup(func() { openrouter.NewClient = original })

	return fake
}

func MockOpenRouterSpeech(t *testing.T, fake *FakeOpenRouterSpeech) *FakeOpenRouterSpeech {
	t.Helper()
	if fake == nil {
		fake = &FakeOpenRouterSpeech{}
	}

	original := openrouter.NewSpeechClient
	openrouter.NewSpeechClient = func(string, string, string) openrouter.SpeechClient { return fake }
	t.Cleanup(func() { openrouter.NewSpeechClient = original })

	return fake
}

func installDefaultExternalFakes() {
	google.NewTranslateClient = func() google.TranslateClient { return &FakeGoogleTranslate{} }
	openrouter.NewClient = func() openrouter.Client { return &FakeOpenRouter{} }
	openrouter.NewClientWithModel = func(string) openrouter.Client { return &FakeOpenRouter{} }
	openrouter.NewSpeechClient = func(string, string, string) openrouter.SpeechClient { return &FakeOpenRouterSpeech{} }

	telegram.SetAPIBaseURLForTest("http://127.0.0.1:0")
}

func (f *FakeOpenRouter) GenerateGap(target openrouter.GapTarget) (*openrouter.GeneratedGap, error) {
	if f.GenerateGapFunc != nil {
		return f.GenerateGapFunc(target)
	}
	return nil, openrouter.ErrNotConfigured
}

func (f *FakeOpenRouter) ValidateGap(target openrouter.GapTarget, gap openrouter.GeneratedGap) (bool, error) {
	if f.ValidateGapFunc != nil {
		return f.ValidateGapFunc(target, gap)
	}
	return false, openrouter.ErrNotConfigured
}
