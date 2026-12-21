package ai

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"termorize/src/config"
	"termorize/src/data/db"
	"termorize/src/models"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UseCase string

const (
	DescriptionGeneration UseCase = "description_generation"
	DescriptionValidation UseCase = "description_validation"
	IdiomDescription      UseCase = "idiom_description"
	IdiomTranslation      UseCase = "idiom_translation"
	CollectionGeneration  UseCase = "collection_generation"
	GapGeneration         UseCase = "gap_generation"
	GapValidation         UseCase = "gap_validation"
	Classification        UseCase = "classification"
	Speech                UseCase = "speech"
	SpeechFallback        UseCase = "speech_fallback"
)

var ErrInvalidSetting = errors.New("invalid AI setting")

type Definition struct {
	ID        UseCase  `json:"id"`
	Kind      string   `json:"kind"`
	Endpoint  string   `json:"endpoint"`
	PCMModels []string `json:"pcm_models,omitempty"`
}

func Definitions() []Definition {
	definitions := []Definition{
		{ID: DescriptionGeneration, Kind: "text"}, {ID: DescriptionValidation, Kind: "text"},
		{ID: IdiomDescription, Kind: "text"}, {ID: IdiomTranslation, Kind: "text"}, {ID: CollectionGeneration, Kind: "text"},
		{ID: GapGeneration, Kind: "text"}, {ID: GapValidation, Kind: "text"}, {ID: Classification, Kind: "decisions"},
		{ID: Speech, Kind: "speech"}, {ID: SpeechFallback, Kind: "speech"},
	}
	for i := range definitions {
		switch definitions[i].Kind {
		case "text":
			definitions[i].Endpoint = "/api/v1/chat/completions"
		case "decisions":
			definitions[i].Endpoint = "/api/v1/decisions"
		case "speech":
			definitions[i].Endpoint = "/api/v1/audio/speech"
			definitions[i].PCMModels = []string{config.GetOpenRouterTTSModel()}
		}
	}
	return definitions
}

func Lookup(id UseCase) (Definition, error) {
	for _, d := range Definitions() {
		if d.ID == id {
			return d, nil
		}
	}
	return Definition{}, fmt.Errorf("%w: unknown use case", ErrInvalidSetting)
}

type Setting struct {
	models.AIUseCaseSetting
	Custom bool `json:"custom"`
}

func Default(id UseCase) Setting {
	s := Setting{AIUseCaseSetting: models.AIUseCaseSetting{UseCase: string(id), Model: config.GetOpenRouterModel()}}
	switch id {
	case Classification:
		s.Model = "typesafe/jev-1.13"
	case Speech:
		s.Model, s.Voice, s.ResponseFormat, s.LanguagePrompt = config.GetOpenRouterTTSModel(), config.GetOpenRouterTTSVoice(), "pcm", true
	case SpeechFallback:
		s.Model, s.ResponseFormat = config.GetOpenRouterTTSConfigs("en")[1].Model, "mp3"
	}
	return s
}

func Get(ctx context.Context, id UseCase) (Setting, error) {
	if _, err := Lookup(id); err != nil {
		return Setting{}, err
	}
	s := Default(id)
	if db.DB == nil {
		return s, nil
	}
	var saved models.AIUseCaseSetting
	err := db.DB.WithContext(ctx).Where("use_case = ?", id).Take(&saved).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return s, nil
	}
	if err != nil {
		return Setting{}, err
	}
	return Setting{AIUseCaseSetting: saved, Custom: true}, nil
}

func List(ctx context.Context) ([]Setting, error) {
	var rows []models.AIUseCaseSetting
	if err := db.DB.WithContext(ctx).Find(&rows).Error; err != nil {
		return nil, err
	}
	saved := make(map[string]models.AIUseCaseSetting, len(rows))
	for _, row := range rows {
		saved[row.UseCase] = row
	}
	result := make([]Setting, 0, len(Definitions()))
	for _, d := range Definitions() {
		s := Default(d.ID)
		if row, ok := saved[string(d.ID)]; ok {
			s = Setting{AIUseCaseSetting: row, Custom: true}
		}
		result = append(result, s)
	}
	return result, nil
}

func Validate(s models.AIUseCaseSetting) error {
	d, err := Lookup(UseCase(s.UseCase))
	if err != nil {
		return err
	}
	if s.Model == "" || len(s.Model) > 200 || strings.TrimSpace(s.Model) != s.Model {
		return fmt.Errorf("%w: a model is required", ErrInvalidSetting)
	}
	if d.Kind == "speech" {
		if s.Reasoning != "" || (s.ResponseFormat != "pcm" && s.ResponseFormat != "mp3") || len(s.Voice) > 200 || strings.ContainsAny(s.Voice, "\r\n\x00") {
			return fmt.Errorf("%w: invalid speech options", ErrInvalidSetting)
		}
		if s.ResponseFormat == "pcm" && s.Model != config.GetOpenRouterTTSModel() {
			return fmt.Errorf("%w: PCM conversion requires the built-in 24 kHz Gemini TTS model; use MP3 for other models", ErrInvalidSetting)
		}
		if strings.TrimSpace(s.Voice) == "" && !(UseCase(s.UseCase) == SpeechFallback && s.Model == Default(SpeechFallback).Model) {
			return fmt.Errorf("%w: a voice is required for this model", ErrInvalidSetting)
		}
	} else {
		if s.Voice != "" || s.ResponseFormat != "" || s.LanguagePrompt {
			return fmt.Errorf("%w: speech options are only available for speech", ErrInvalidSetting)
		}
		switch s.Reasoning {
		case "", "none", "minimal", "low", "medium", "high", "xhigh":
		default:
			return fmt.Errorf("%w: invalid reasoning effort", ErrInvalidSetting)
		}
		if d.Kind == "decisions" && s.Reasoning != "" {
			return fmt.Errorf("%w: decisions do not support reasoning effort", ErrInvalidSetting)
		}
	}
	return nil
}

func Save(ctx context.Context, s models.AIUseCaseSetting) (Setting, error) {
	if err := Validate(s); err != nil {
		return Setting{}, err
	}
	s.UpdatedAt = time.Now().UTC()
	err := db.DB.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "use_case"}},
		DoUpdates: clause.AssignmentColumns([]string{"model", "reasoning", "voice", "response_format", "language_prompt", "updated_at"}),
	}).Create(&s).Error
	return Setting{AIUseCaseSetting: s, Custom: true}, err
}

func Reset(ctx context.Context, id UseCase) (Setting, error) {
	if _, err := Lookup(id); err != nil {
		return Setting{}, err
	}
	err := db.DB.WithContext(ctx).Where("use_case = ?", id).Delete(&models.AIUseCaseSetting{}).Error
	return Default(id), err
}

func SpeechConfig(s Setting, language string) config.OpenRouterTTSConfig {
	voice := s.Voice
	if voice == "" && UseCase(s.UseCase) == SpeechFallback && s.Model == Default(SpeechFallback).Model {
		voice = config.GetOpenRouterTTSConfigs(language)[1].Voice
	}
	return config.OpenRouterTTSConfig{Model: s.Model, Voice: voice, ResponseFormat: s.ResponseFormat, LanguagePrompt: s.LanguagePrompt}
}

func SpeechConfigs(ctx context.Context, language string) ([]config.OpenRouterTTSConfig, error) {
	result := make([]config.OpenRouterTTSConfig, 0, 2)
	for _, id := range []UseCase{Speech, SpeechFallback} {
		s, err := Get(ctx, id)
		if err != nil {
			return nil, err
		}
		result = append(result, SpeechConfig(s, language))
	}
	return result, nil
}
