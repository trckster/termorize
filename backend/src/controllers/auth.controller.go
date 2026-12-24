package controllers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"termorize/src/auth"
	"termorize/src/config"
	"termorize/src/enums"
	"termorize/src/http/validators"
	"termorize/src/logger"
	"termorize/src/models"
	"termorize/src/services"
	"time"

	"github.com/gin-gonic/gin"
)

func StartTelegramLogin(c *gin.Context) {
	if !auth.IsTelegramLoginConfigured() {
		ServerError(c, errors.New("telegram login is not configured"))
		return
	}

	redirectURI := getTelegramLoginRedirectURL(c)
	if redirectURI == "" {
		ServerError(c, errors.New("telegram login redirect is invalid"))
		return
	}

	session, err := auth.NewTelegramLoginSession()
	if err != nil {
		ServerError(c, errors.New("failed to start telegram login"))
		return
	}
	session.RedirectURI = redirectURI

	sessionToken, err := auth.IssueTelegramLoginSessionToken(*session)
	if err != nil {
		ServerError(c, errors.New("failed to start telegram login"))
		return
	}

	c.JSON(http.StatusOK, gin.H{"auth_url": auth.BuildTelegramLoginURL(*session, sessionToken)})
}

func CompleteTelegramLogin(c *gin.Context) {
	var request auth.TelegramLoginCallbackRequest
	if !validators.BindJSONWithErrors(c, &request) {
		return
	}

	var (
		profile *auth.TelegramUserProfile
		err     error
	)

	isMiniApp := strings.TrimSpace(request.InitData) != ""
	if isMiniApp {
		profile, err = auth.ValidateTelegramInitData(request.InitData)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "telegram login failed",
				"details": err.Error(),
			})
			return
		}
	} else {
		if strings.TrimSpace(request.Code) == "" || strings.TrimSpace(request.State) == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "telegram login payload is invalid"})
			return
		}

		session, err := auth.DecodeTelegramLoginSessionToken(request.State)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "telegram login session is invalid"})
			return
		}

		redirectURI := getTelegramLoginRedirectURL(c)
		if redirectURI == "" {
			ServerError(c, errors.New("telegram login redirect is invalid"))
			return
		}

		profile, err = auth.ExchangeTelegramLoginCode(request.Code, session.CodeVerifier, redirectURI)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "telegram login failed",
				"details": err.Error(),
			})
			return
		}
	}

	user, err := services.CreateOrUpdateUserByTelegramProfile(*profile, getRequestTimeZone(c))
	if err != nil {
		if errors.Is(err, services.ErrUserDeleted) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "telegram login failed"})
			return
		}

		ServerError(c, errors.New("failed to save user"))
		return
	}

	token := auth.IssueJWT(user.ID)
	if isMiniApp && request.BearerSession {
		// A cross-site Mini App frame cannot use the SameSite session cookie.
		c.Header("Cache-Control", "no-store")
		c.JSON(http.StatusOK, struct {
			*models.User
			AccessToken string `json:"access_token"`
		}{User: user, AccessToken: token})
		return
	}

	if !revokePreviousCookie(c) {
		return
	}
	auth.SetAuthCookie(c, token, config.GetJWTExpirationTime())
	c.JSON(http.StatusOK, user)
}

func revokePreviousCookie(c *gin.Context) bool {
	token, _ := auth.GetAuthCookie(c)
	if session, err := auth.DecodeSession(token); err == nil {
		if err := services.RevokeSession(session.ID); err != nil {
			ServerError(c, err)
			return false
		}
	}
	return true
}

func GuestLogin(c *gin.Context) {
	user, err := services.CreateGuestUser(getRequestTimeZone(c), getRequestSystemLanguage(c))
	if err != nil {
		ServerError(c, errors.New("failed to create guest user"))
		return
	}

	if !revokePreviousCookie(c) {
		return
	}
	auth.SetAuthCookie(c, auth.IssueJWTFor(user.ID, services.GuestAccountLifetime), services.GuestAccountLifetime)
	c.JSON(http.StatusCreated, user)
}

// RenewSession keeps cookie writes off slow API responses that can arrive after logout.
func RenewSession(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	sessionID := c.GetString("renewSessionID")
	if sessionID == "" {
		c.Status(http.StatusNoContent)
		return
	}
	lifetime := config.GetJWTExpirationTime()
	token := auth.RenewJWT(c.GetUint("userID"), sessionID, lifetime)
	if strings.TrimSpace(c.GetHeader("Authorization")) != "" {
		c.JSON(http.StatusOK, gin.H{"access_token": token, "expires_in": int(lifetime.Seconds())})
		return
	}
	auth.SetAuthCookie(c, token, lifetime)
	c.Status(http.StatusNoContent)
}

func Me(c *gin.Context) {
	user, err := services.GetUserByID(c.MustGet("userID").(uint))
	if err != nil {
		if errors.Is(err, services.ErrUserNotFound) {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		ServerError(c, err)
		return
	}

	c.JSON(http.StatusOK, user)
}

func Logout(c *gin.Context) {
	var request struct {
		ExpectedUserID uint   `json:"expected_user_id"`
		PushEndpoint   string `json:"push_endpoint" binding:"max=2048"`
	}
	if c.Request.ContentLength != 0 {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
		if c.ShouldBindJSON(&request) != nil {
			c.Status(http.StatusBadRequest)
			return
		}
	}
	if token, err := auth.GetAuthToken(c); err == nil {
		if session, err := auth.DecodeSession(token); err == nil {
			id := session.UserID
			if request.ExpectedUserID != 0 && id != request.ExpectedUserID {
				c.Status(http.StatusPreconditionFailed)
				return
			}
			if err := services.RevokeSession(session.ID); err != nil {
				ServerError(c, err)
				return
			}
			// Clear the session even if cleanup fails. The browser also revokes its subscription.
			if request.ExpectedUserID != 0 && request.PushEndpoint != "" {
				ctx, cancel := context.WithTimeout(c.Request.Context(), time.Second)
				defer cancel()
				if services.UnsubscribePush(ctx, id, request.PushEndpoint) != nil {
					logger.L().Warn("failed to remove push subscription on logout")
				}
			}
		}
	}
	if strings.TrimSpace(c.GetHeader("Authorization")) == "" {
		auth.DeleteAuthCookie(c)
	}
}

func getRequestTimeZone(c *gin.Context) string {
	timezone := strings.TrimSpace(c.GetHeader("X-Timezone"))

	if timezone == "" {
		return "UTC"
	}

	if _, err := time.LoadLocation(timezone); err != nil {
		return "UTC"
	}

	return timezone
}

func getRequestSystemLanguage(c *gin.Context) enums.Language {
	language := strings.ToLower(strings.TrimSpace(c.GetHeader("Accept-Language")))
	if strings.HasPrefix(language, "ru") {
		return enums.LanguageRu
	}

	return enums.LanguageEn
}

func getTelegramLoginRedirectURL(c *gin.Context) string {
	origin := strings.TrimSpace(c.GetHeader("Origin"))
	if origin == "" {
		return config.GetTelegramLoginRedirectURL()
	}

	parsedOrigin, err := url.Parse(origin)
	if err != nil || parsedOrigin.Scheme == "" || parsedOrigin.Host == "" {
		return config.GetTelegramLoginRedirectURL()
	}

	return fmt.Sprintf("%s://%s/login/telegram/callback", parsedOrigin.Scheme, parsedOrigin.Host)
}
