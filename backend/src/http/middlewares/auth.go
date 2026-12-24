package middlewares

import (
	"errors"
	"net/http"
	"termorize/src/auth"
	"termorize/src/config"
	"termorize/src/services"
	"time"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString, err := auth.GetAuthToken(c)
		if err != nil {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		session, err := auth.DecodeSession(tokenString)
		if err != nil {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		user, err := services.GetSessionUser(session.UserID, session.ID)
		if err != nil {
			if errors.Is(err, services.ErrUserNotFound) {
				c.AbortWithStatus(http.StatusUnauthorized)
			} else {
				c.AbortWithStatus(http.StatusInternalServerError)
			}
			return
		}
		if user.GuestExpiresAt != nil && !user.GuestExpiresAt.After(time.Now().UTC()) {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		// Coalesce bursts of activity and upgrade existing seven-day sessions on first use.
		if user.GuestExpiresAt == nil && time.Until(session.ExpiresAt) <= config.GetJWTExpirationTime()-time.Minute {
			c.Set("renewSessionID", session.ID)
			c.Header("X-Renew-Session", "1")
			c.Header("Access-Control-Expose-Headers", "X-Renew-Session")
		}
		c.Set("userID", session.UserID)

		c.Next()
	}
}
