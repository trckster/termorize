package models

import (
	"database/sql/driver"
	"encoding/json"
	"termorize/src/enums"
	"time"

	"gorm.io/gorm"
)

type UserSettings struct {
	TelegramExerciseTypes       []enums.ExerciseType `json:"telegram_exercise_types"`
	QuizExerciseTypes           []enums.ExerciseType `json:"quiz_exercise_types"`
	SystemLanguage              enums.Language       `json:"system_language"`
	MainLearningLanguage        enums.Language       `json:"main_learning_language"`
	TranslationSourceLanguage   enums.Language       `json:"translation_source_language"`
	TranslationTargetLanguage   enums.Language       `json:"translation_target_language"`
	IgnoredAudioLanguages       []enums.Language     `json:"ignored_audio_languages"`
	IgnoredDescriptionLanguages []enums.Language     `json:"ignored_description_languages"`
	TimeZone                    string               `json:"time_zone"`
	Telegram                    UserTelegramSettings `json:"telegram"`
}

type UserTelegramSettings struct {
	DailyIdiomEnabled      bool                                `json:"daily_idiom_enabled"`
	BotEnabled             bool                                `json:"bot_enabled"`
	DailyQuestionsEnabled  bool                                `json:"daily_questions_enabled"`
	DailyQuestionsCount    uint                                `json:"daily_questions_count"`
	DailyQuestionsSchedule []UserTelegramQuestionsScheduleItem `json:"daily_questions_schedule"`
}

type UserTelegramQuestionsScheduleItem struct {
	From string `json:"from"`
	To   string `json:"to"`
}

func (s UserSettings) Value() (driver.Value, error) {
	s = s.WithDefaults()
	return json.Marshal(s)
}

func (p *UserSettings) Scan(value any) error {
	if err := json.Unmarshal(value.([]byte), p); err != nil {
		return err
	}

	*p = p.WithDefaults()
	return nil
}

func (s UserSettings) WithDefaults() UserSettings {
	if len(s.QuizExerciseTypes) == 0 {
		s.QuizExerciseTypes = enums.AllExerciseTypes()
	}
	if len(s.TelegramExerciseTypes) == 0 {
		s.TelegramExerciseTypes = enums.AllExerciseTypes()
	}
	if s.SystemLanguage == "" {
		s.SystemLanguage = enums.LanguageRu
	}

	if s.MainLearningLanguage == "" {
		s.MainLearningLanguage = enums.LanguageEn
	}

	if s.TranslationSourceLanguage == "" {
		s.TranslationSourceLanguage = enums.LanguageEn
	}

	if s.TranslationTargetLanguage == "" {
		s.TranslationTargetLanguage = enums.LanguageRu
	}

	ignored := make(map[enums.Language]struct{}, len(s.IgnoredAudioLanguages))
	for _, language := range s.IgnoredAudioLanguages {
		if enums.IsSupportedLanguage(language) {
			ignored[language] = struct{}{}
		}
	}
	s.IgnoredAudioLanguages = make([]enums.Language, 0, len(ignored))
	for _, language := range enums.AllLanguageValues() {
		if _, ok := ignored[language]; ok {
			s.IgnoredAudioLanguages = append(s.IgnoredAudioLanguages, language)
		}
	}

	ignoredDescriptions := make(map[enums.Language]struct{}, len(s.IgnoredDescriptionLanguages))
	for _, language := range s.IgnoredDescriptionLanguages {
		if enums.IsSupportedLanguage(language) {
			ignoredDescriptions[language] = struct{}{}
		}
	}
	s.IgnoredDescriptionLanguages = make([]enums.Language, 0, len(ignoredDescriptions))
	for _, language := range enums.AllLanguageValues() {
		if _, ok := ignoredDescriptions[language]; ok {
			s.IgnoredDescriptionLanguages = append(s.IgnoredDescriptionLanguages, language)
		}
	}

	return s
}

type User struct {
	ID             uint                `json:"id"`
	Username       string              `json:"username"`
	TelegramID     int64               `json:"-"`
	Name           string              `json:"name"`
	Settings       UserSettings        `json:"settings"`
	IsAdmin        bool                `json:"is_admin" gorm:"default:false"`
	TelegramState  enums.TelegramState `json:"-" gorm:"default:''"`
	GuestExpiresAt *time.Time          `json:"guest_expires_at"`
	CreatedAt      time.Time           `json:"created_at"`
	UpdatedAt      time.Time           `json:"-"`
	DeletedAt      gorm.DeletedAt      `json:"-"`
}
