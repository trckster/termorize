package controllers

import (
	"errors"
	"net/http"
	"termorize/src/config"
	"termorize/src/services"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/gin-gonic/gin"
)

func SubscribePush(c *gin.Context) {
	if config.GetVAPIDPublicKey() == "" {
		c.Status(http.StatusServiceUnavailable)
		return
	}
	var request struct {
		webpush.Subscription
		ExpectedUserID uint `json:"expected_user_id"`
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	if c.ShouldBindJSON(&request) != nil || !services.ValidSubscription(request.Subscription) {
		c.Status(http.StatusBadRequest)
		return
	}
	userID := c.MustGet("userID").(uint)
	// The session cookie may have changed in another tab during the permission prompt.
	if request.ExpectedUserID != 0 && request.ExpectedUserID != userID {
		c.Status(http.StatusConflict)
		return
	}
	ok, err := services.SubscribePush(userID, request.Subscription)
	if err != nil {
		ServerError(c, err)
		return
	}
	if !ok {
		c.Status(http.StatusConflict)
		return
	}
	c.Status(http.StatusNoContent)
}

func pushEndpoint(c *gin.Context) string {
	var request struct {
		Endpoint string `json:"endpoint" binding:"required,max=2048"`
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	if c.ShouldBindJSON(&request) != nil {
		c.Status(http.StatusBadRequest)
		return ""
	}
	return request.Endpoint
}

func PushStatus(c *gin.Context) {
	endpoint := pushEndpoint(c)
	if endpoint == "" {
		return
	}
	enabled, err := services.PushEnabled(c.MustGet("userID").(uint), endpoint)
	if err != nil {
		ServerError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"enabled": enabled})
}

func UnsubscribePush(c *gin.Context) {
	endpoint := pushEndpoint(c)
	if endpoint == "" {
		return
	}
	if err := services.UnsubscribePush(c.MustGet("userID").(uint), endpoint); err != nil {
		ServerError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func TestPush(c *gin.Context) {
	endpoint := pushEndpoint(c)
	if endpoint == "" {
		return
	}
	err := services.SendTestPush(c.Request.Context(), c.MustGet("userID").(uint), endpoint)
	switch {
	case err == nil:
		c.Status(http.StatusNoContent)
	case errors.Is(err, services.ErrPushExpired):
		c.Status(http.StatusGone)
	case errors.Is(err, services.ErrPushThrottled):
		c.Status(http.StatusTooManyRequests)
	case errors.Is(err, services.ErrPushDisabled):
		c.Status(http.StatusServiceUnavailable)
	case errors.Is(err, services.ErrPushFailed):
		c.Status(http.StatusBadGateway)
	default:
		ServerError(c, err)
	}
}
