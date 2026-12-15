package openrouter

import (
	"context"
	"errors"
	"termorize/src/ai"
	"termorize/src/models"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestModelCompatibilityRejectsUnsupportedJSONAndReasoning(t *testing.T) {
	original := ListModels
	t.Cleanup(func() { ListModels = original })
	for _, tc := range []struct {
		name       string
		parameters []string
		reasoning  string
		valid      bool
	}{
		{"no JSON output", nil, "", false},
		{"JSON only", []string{"response_format"}, "", true},
		{"unsupported reasoning", []string{"response_format"}, "low", false},
		{"JSON and reasoning", []string{"response_format", "reasoning"}, "none", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ListModels = func(context.Context) ([]Model, error) {
				m := Model{ID: "test/model", SupportedParameters: tc.parameters}
				m.Architecture.InputModalities, m.Architecture.OutputModalities = []string{"text"}, []string{"text"}
				m.Endpoints = []string{"/api/v1/chat/completions"}
				return []Model{m}, nil
			}
			err := ValidateSettingModel(context.Background(), models.AIUseCaseSetting{UseCase: string(ai.DescriptionGeneration), Model: "test/model", Reasoning: tc.reasoning})
			if tc.valid {
				require.NoError(t, err)
			} else {
				require.ErrorIs(t, err, ai.ErrInvalidSetting)
			}
		})
	}
	ListModels = func(context.Context) ([]Model, error) {
		m := Model{ID: "test/batch-only", SupportedParameters: []string{"response_format"}, Endpoints: []string{"/api/v1/batches"}}
		m.Architecture.InputModalities, m.Architecture.OutputModalities = []string{"text"}, []string{"text"}
		return []Model{m}, nil
	}
	require.ErrorIs(t, ValidateSettingModel(context.Background(), models.AIUseCaseSetting{UseCase: string(ai.DescriptionGeneration), Model: "test/batch-only"}), ai.ErrInvalidSetting)
	ListModels = func(context.Context) ([]Model, error) { return nil, errors.New("catalog unavailable") }
	require.EqualError(t, ValidateSettingModel(context.Background(), ai.Default(ai.DescriptionGeneration).AIUseCaseSetting), "catalog unavailable")
}
