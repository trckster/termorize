package models

import "time"

type AIUseCaseSetting struct {
	UseCase        string    `json:"use_case" gorm:"primaryKey"`
	Model          string    `json:"model"`
	Reasoning      string    `json:"reasoning"`
	Voice          string    `json:"voice"`
	ResponseFormat string    `json:"response_format"`
	LanguagePrompt bool      `json:"language_prompt"`
	UpdatedAt      time.Time `json:"updated_at"`
}
