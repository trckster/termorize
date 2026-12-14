package controllers

import (
	"errors"
	"net/http"
	"termorize/src/config"
	"termorize/src/services"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/gin-gonic/gin"
)

type pushRequest struct {
	webpush.Subscription
	ExpectedUserID uint `json:"expected_user_id"`
}

func readPushRequest(c *gin.Context) *pushRequest {
	var request pushRequest
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	if c.ShouldBindJSON(&request) != nil || len(request.Endpoint) == 0 || len(request.Endpoint) > 2048 {
		c.Status(http.StatusBadRequest)
		return nil
	}
	// A different tab can change the session cookie without updating this page.
	if request.ExpectedUserID != 0 && request.ExpectedUserID != c.MustGet("userID").(uint) {
		c.Status(http.StatusPreconditionFailed)
		return nil
	}
	return &request
}

func SubscribePush(c *gin.Context) {
	if config.GetVAPIDPublicKey() == "" {
		c.Status(http.StatusServiceUnavailable)
		return
	}
	request := readPushRequest(c)
	if request == nil {
		return
	}
	if !services.ValidSubscription(request.Subscription) {
		c.Status(http.StatusBadRequest)
		return
	}
	userID := c.MustGet("userID").(uint)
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

func PushStatus(c *gin.Context) {
	request := readPushRequest(c)
	if request == nil {
		return
	}
	enabled, revoke, err := services.PushStatus(c.MustGet("userID").(uint), request.Subscription)
	if err != nil {
		ServerError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"enabled": enabled, "revoke": revoke})
}

func UnsubscribePush(c *gin.Context) {
	request := readPushRequest(c)
	if request == nil {
		return
	}
	if err := services.UnsubscribePush(c.Request.Context(), c.MustGet("userID").(uint), request.Endpoint); err != nil {
		ServerError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func TestPush(c *gin.Context) {
	request := readPushRequest(c)
	if request == nil {
		return
	}
	err := services.SendTestPush(c.Request.Context(), c.MustGet("userID").(uint), request.Endpoint)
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
