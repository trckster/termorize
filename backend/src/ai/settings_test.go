package ai

import (
	"termorize/src/config"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBuiltInSpeechSettingsPreserveEveryLanguageVoice(t *testing.T) {
	for _, language := range []string{"en", "ru", "it", "de", "es", "fr", "pl", "tr", "pt", "uk"} {
		original := config.GetOpenRouterTTSConfigs(language)
		require.Equal(t, original[0], SpeechConfig(Default(Speech), language))
		require.Equal(t, original[1], SpeechConfig(Default(SpeechFallback), language))
	}
	setting := Default(SpeechFallback)
	setting.Model = "test/other-speech-model"
	require.ErrorIs(t, Validate(setting.AIUseCaseSetting), ErrInvalidSetting)
	setting.Voice = "Chosen voice"
	require.NoError(t, Validate(setting.AIUseCaseSetting))
	require.Equal(t, "Chosen voice", SpeechConfig(setting, "it").Voice)
	setting.ResponseFormat = "pcm"
	require.ErrorIs(t, Validate(setting.AIUseCaseSetting), ErrInvalidSetting)
	require.NoError(t, Validate(Default(Speech).AIUseCaseSetting))
}
