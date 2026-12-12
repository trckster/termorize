package controllers

import (
	"net/http"
	"termorize/src/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func RecordPwaInstall(c *gin.Context) {
	var request struct {
		ID       uuid.UUID `json:"id" binding:"required"`
		Platform string    `json:"platform" binding:"required,oneof=iphone android"`
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1024)
	if err := c.ShouldBindJSON(&request); err != nil || request.ID.Version() != 4 {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}
	if err := services.RecordPwaInstall(request.ID, request.Platform); err != nil {
		ServerError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
