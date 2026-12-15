package openrouter

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"termorize/src/ai"
	"termorize/src/config"
	"time"
)

func ClientFor(id ai.UseCase) (Client, ai.Setting, error) {
	s, err := ai.Get(context.Background(), id)
	if err != nil {
		return nil, s, err
	}
	c := NewClient()
	if actual, ok := c.(*client); ok {
		actual.overrides = map[ai.UseCase]ai.Setting{id: s}
	}
	return c, s, nil
}

func NewPreviewClient(ctx context.Context, s ai.Setting, trace *ai.Trace) Client {
	return &client{apiKey: config.GetOpenRouterApiKey(), model: s.Model,
		http: &http.Client{Timeout: 60 * time.Second}, ctx: ctx, trace: trace,
		overrides: map[ai.UseCase]ai.Setting{ai.UseCase(s.UseCase): s}}
}

func (c *client) marshalRequest(id ai.UseCase, temperature float64, request chatRequest) ([]byte, error) {
	s, ok := c.overrides[id]
	if !ok && c.automatic {
		var err error
		s, err = ai.Get(c.context(), id)
		if err != nil {
			return nil, fmt.Errorf("load AI settings: %w", err)
		}
		ok = true
	}
	if ok {
		request.Model = s.Model
	}
	request.Temperature = samplingTemperature(request.Model, temperature)
	if ok && s.Custom {
		request.Temperature = nil
		if s.Reasoning != "" {
			request.Reasoning = &reasoningOptions{Effort: s.Reasoning}
		}
	}
	return json.Marshal(request)
}

func (c *client) context() context.Context {
	if c.ctx != nil {
		return c.ctx
	}
	return context.Background()
}
