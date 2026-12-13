package controllers

import (
	"errors"
	nethttp "net/http"
	"slices"
	"strings"
	"termorize/src/config"
	"termorize/src/enums"
	"termorize/src/http/validators"
	"termorize/src/models"
	"termorize/src/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type UpdateSettingsRequest struct {
	TelegramExerciseTypes       []enums.ExerciseType          `json:"telegram_exercise_types" binding:"omitempty,min=1,unique"`
	QuizExerciseTypes           []enums.ExerciseType          `json:"quiz_exercise_types" binding:"omitempty,min=1,unique"`
	SystemLanguage              enums.Language                `json:"system_language" binding:"required,enum=SystemLanguage"`
	MainLearningLanguage        enums.Language                `json:"main_learning_language" binding:"required,enum=Language"`
	TranslationSourceLanguage   enums.Language                `json:"translation_source_language" binding:"required,enum=Language,nefield=TranslationTargetLanguage"`
	TranslationTargetLanguage   enums.Language                `json:"translation_target_language" binding:"required,enum=Language,nefield=TranslationSourceLanguage"`
	IgnoredAudioLanguages       []enums.Language              `json:"ignored_audio_languages" binding:"dive,enum=Language"`
	IgnoredDescriptionLanguages []enums.Language              `json:"ignored_description_languages" binding:"dive,enum=Language"`
	TimeZone                    string                        `json:"time_zone" binding:"required,timezone"`
	Telegram                    UpdateSettingsTelegramRequest `json:"telegram" binding:"required"`
}

type UpdateSettingsTelegramRequest struct {
	DailyIdiomEnabled      bool                                        `json:"daily_idiom_enabled"`
	DailyQuestionsEnabled  bool                                        `json:"daily_questions_enabled"`
	DailyQuestionsCount    uint                                        `json:"daily_questions_count" binding:"max=100"`
	DailyQuestionsSchedule []UpdateSettingsTelegramScheduleItemRequest `json:"daily_questions_schedule" binding:"required,dive"`
}

type UpdateSettingsTelegramScheduleItemRequest struct {
	From string `json:"from" binding:"required,hhmm"`
	To   string `json:"to" binding:"required,hhmm"`
}

type UpdateTranslationTargetLanguageRequest struct {
	TranslationTargetLanguage enums.Language `json:"translation_target_language" binding:"required,enum=Language"`
}

func GetSettings(c *gin.Context) {
	c.JSON(nethttp.StatusOK, gin.H{
		"languages":       enums.AllLanguages(),
		"push_public_key": config.GetVAPIDPublicKey(),
	})
}

func UpdateSettings(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	var req UpdateSettingsRequest
	if !validators.BindJSONWithErrors(c, &req) {
		return
	}

	supported := enums.AllExerciseTypes()
	for _, types := range [][]enums.ExerciseType{req.QuizExerciseTypes, req.TelegramExerciseTypes} {
		for _, kind := range types {
			if !slices.Contains(supported, kind) {
				c.JSON(nethttp.StatusBadRequest, gin.H{"error": "unknown exercise type"})
				return
			}
		}
	}

	settings := models.UserSettings{
		TelegramExerciseTypes:       req.TelegramExerciseTypes,
		QuizExerciseTypes:           req.QuizExerciseTypes,
		SystemLanguage:              req.SystemLanguage,
		MainLearningLanguage:        req.MainLearningLanguage,
		TranslationSourceLanguage:   req.TranslationSourceLanguage,
		TranslationTargetLanguage:   req.TranslationTargetLanguage,
		IgnoredAudioLanguages:       req.IgnoredAudioLanguages,
		IgnoredDescriptionLanguages: req.IgnoredDescriptionLanguages,
		TimeZone:                    strings.TrimSpace(req.TimeZone),
		Telegram: models.UserTelegramSettings{
			DailyIdiomEnabled:     req.Telegram.DailyIdiomEnabled,
			DailyQuestionsEnabled: req.Telegram.DailyQuestionsEnabled,
			DailyQuestionsCount:   req.Telegram.DailyQuestionsCount,
			DailyQuestionsSchedule: func() []models.UserTelegramQuestionsScheduleItem {
				schedule := make([]models.UserTelegramQuestionsScheduleItem, len(req.Telegram.DailyQuestionsSchedule))
				for i, item := range req.Telegram.DailyQuestionsSchedule {
					schedule[i] = models.UserTelegramQuestionsScheduleItem{From: item.From, To: item.To}
				}
				return schedule
			}(),
		},
	}

	user, err := services.UpdateUserSettings(userID, settings)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(nethttp.StatusNotFound, gin.H{"error": "user not found"})
			return
		}

		ServerError(c, err)
		return
	}

	c.JSON(nethttp.StatusOK, user)
}

func UpdateTranslationTargetLanguage(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	var req UpdateTranslationTargetLanguageRequest
	if !validators.BindJSONWithErrors(c, &req) {
		return
	}

	user, err := services.UpdateUserTranslationTargetLanguageByID(userID, req.TranslationTargetLanguage)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(nethttp.StatusNotFound, gin.H{"error": "user not found"})
			return
		}

		ServerError(c, err)
		return
	}

	c.JSON(nethttp.StatusOK, user)
}

func RemoveIgnoredAudioLanguage(c *gin.Context) {
	userID := c.MustGet("userID").(uint)
	language := enums.Language(c.Param("language"))
	if !enums.IsSupportedLanguage(language) {
		c.JSON(nethttp.StatusBadRequest, gin.H{"error": "invalid language"})
		return
	}

	user, err := services.RemoveIgnoredAudioLanguage(userID, language)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(nethttp.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		ServerError(c, err)
		return
	}

	c.JSON(nethttp.StatusOK, user)
}

func RemoveIgnoredDescriptionLanguage(c *gin.Context) {
	userID := c.MustGet("userID").(uint)
	language := enums.Language(c.Param("language"))
	if !enums.IsSupportedLanguage(language) {
		c.JSON(nethttp.StatusBadRequest, gin.H{"error": "invalid language"})
		return
	}

	user, err := services.RemoveIgnoredDescriptionLanguage(userID, language)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(nethttp.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		ServerError(c, err)
		return
	}

	c.JSON(nethttp.StatusOK, user)
}
