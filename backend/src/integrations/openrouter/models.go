package openrouter

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"sync"
	"termorize/src/ai"
	"termorize/src/models"
	"time"
)

type Model struct {
	ID                  string   `json:"id"`
	Name                string   `json:"name"`
	Endpoints           []string `json:"endpoints"`
	SupportedParameters []string `json:"supported_parameters"`
	SupportedVoices     []string `json:"supported_voices"`
	Architecture        struct {
		InputModalities  []string `json:"input_modalities"`
		OutputModalities []string `json:"output_modalities"`
	} `json:"architecture"`
	Pricing struct {
		Prompt     string `json:"prompt"`
		Completion string `json:"completion"`
	} `json:"pricing"`
}

var modelCache struct {
	sync.Mutex
	models  []Model
	expires time.Time
}

var ListModels = func(ctx context.Context) ([]Model, error) {
	modelCache.Lock()
	defer modelCache.Unlock()
	if time.Now().Before(modelCache.expires) {
		return modelCache.models, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://openrouter.ai/api/v1/models?output_modalities=all", nil)
	if err != nil {
		return nil, err
	}
	response, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("OpenRouter model catalog returned HTTP %d", response.StatusCode)
	}
	var result struct {
		Data []Model `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 16<<20)).Decode(&result); err != nil {
		return nil, err
	}
	if len(result.Data) == 0 {
		return nil, fmt.Errorf("OpenRouter returned an empty model catalog")
	}
	modelCache.models, modelCache.expires = result.Data, time.Now().Add(10*time.Minute)
	return result.Data, nil
}

func ValidateSettingModel(ctx context.Context, s models.AIUseCaseSetting) error {
	if err := ai.Validate(s); err != nil {
		return err
	}
	catalog, err := ListModels(ctx)
	if err != nil {
		return err
	}
	d, _ := ai.Lookup(ai.UseCase(s.UseCase))
	for _, m := range catalog {
		if m.ID != s.Model {
			continue
		}
		if !slices.Contains(m.Architecture.InputModalities, "text") || !slices.Contains(m.Architecture.OutputModalities, d.Kind) {
			return fmt.Errorf("%w: model is incompatible with this use case", ai.ErrInvalidSetting)
		}
		if !slices.Contains(m.Endpoints, d.Endpoint) {
			return fmt.Errorf("%w: model does not support this task's API endpoint", ai.ErrInvalidSetting)
		}
		if d.Kind == "text" && !slices.Contains(m.SupportedParameters, "response_format") && !slices.Contains(m.SupportedParameters, "structured_outputs") {
			return fmt.Errorf("%w: this use case requires JSON output support", ai.ErrInvalidSetting)
		}
		if s.Reasoning != "" && !slices.Contains(m.SupportedParameters, "reasoning") && !slices.Contains(m.SupportedParameters, "reasoning_effort") {
			return fmt.Errorf("%w: model does not support reasoning effort", ai.ErrInvalidSetting)
		}
		return nil
	}
	return fmt.Errorf("%w: model is absent from the OpenRouter catalog", ai.ErrInvalidSetting)
}
