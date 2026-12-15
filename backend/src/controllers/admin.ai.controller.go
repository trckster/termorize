package controllers

import (
	"errors"
	"net/http"
	"termorize/src/ai"
	"termorize/src/integrations/openrouter"
	"termorize/src/models"
	"termorize/src/services"

	"github.com/gin-gonic/gin"
)

func GetAdminAISettings(c *gin.Context) {
	if !authorizeAdmin(c) {
		return
	}
	settings, err := ai.List(c.Request.Context())
	if err != nil {
		ServerError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"use_cases": ai.Definitions(), "settings": settings})
}

func GetAdminAIModels(c *gin.Context) {
	if !authorizeAdmin(c) {
		return
	}
	models, err := openrouter.ListModels(c.Request.Context())
	if err != nil {
		adminAIError(c, err)
		return
	}
	c.JSON(http.StatusOK, models)
}

func SaveAdminAISetting(c *gin.Context) {
	if !authorizeAdmin(c) {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 32<<10)
	var setting models.AIUseCaseSetting
	if c.ShouldBindJSON(&setting) != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}
	setting.UseCase = c.Param("useCase")
	if err := openrouter.ValidateSettingModel(c.Request.Context(), setting); err != nil {
		adminAIError(c, err)
		return
	}
	saved, err := ai.Save(c.Request.Context(), setting)
	if err != nil {
		ServerError(c, err)
		return
	}
	c.JSON(http.StatusOK, saved)
}

func ResetAdminAISetting(c *gin.Context) {
	if !authorizeAdmin(c) {
		return
	}
	setting, err := ai.Reset(c.Request.Context(), ai.UseCase(c.Param("useCase")))
	if err != nil {
		adminAIError(c, err)
		return
	}
	c.JSON(http.StatusOK, setting)
}

func TestAdminAIUseCase(c *gin.Context) {
	if !authorizeAdmin(c) {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 32<<10)
	var request struct {
		Setting models.AIUseCaseSetting `json:"setting"`
		Input   services.AITestInput    `json:"input"`
	}
	if c.ShouldBindJSON(&request) != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}
	request.Setting.UseCase = c.Param("useCase")
	result, err := services.TestAIUseCase(c.Request.Context(), ai.Setting{AIUseCaseSetting: request.Setting, Custom: true}, request.Input)
	if err != nil {
		adminAIError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func adminAIError(c *gin.Context, err error) {
	if errors.Is(err, ai.ErrInvalidSetting) {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ServerError(c, err)
}
