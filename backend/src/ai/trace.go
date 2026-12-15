package ai

import "encoding/json"

type Trace struct {
	Request  json.RawMessage `json:"request"`
	Usage    json.RawMessage `json:"usage,omitempty"`
	Model    string          `json:"model"`
	Provider string          `json:"provider,omitempty"`
}
