package tests

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"termorize/src/auth"
	"termorize/src/config"
	"termorize/src/testkit"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/require"
)

func TestRollingSessions(t *testing.T) {
	testkit.Truncate(t)
	user := testkit.CreateUser(t)
	cookie := testkit.AuthCookie(user)
	checkLifetime := func(token string) {
		t.Helper()
		session, err := auth.DecodeSession(token)
		require.NoError(t, err)
		require.Equal(t, user.ID, session.UserID)
		require.WithinDuration(t, time.Now().Add(30*24*time.Hour), session.ExpiresAt, 5*time.Second)
	}
	checkLifetime(cookie.Value)
	renew := func() *http.Response {
		return testkit.Request(t, http.MethodPost, "/api/session/renew", nil, cookie).Result()
	}
	require.Empty(t, renew().Cookies())
	// The previous issuer omitted jti.
	now := time.Now()
	legacy := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   strconv.Itoa(int(user.ID)),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(7 * 24 * time.Hour)),
	})
	var err error
	cookie.Value, err = legacy.SignedString([]byte(config.GetSecret()))
	require.NoError(t, err)
	activity := testkit.Request(t, http.MethodGet, "/api/me", nil, cookie)
	testkit.RequireStatus(t, activity, http.StatusOK)
	require.Equal(t, "1", activity.Header().Get("X-Renew-Session"))
	require.Empty(t, activity.Result().Cookies())
	response := renew()
	require.Equal(t, http.StatusNoContent, response.StatusCode)
	renewed := telegramLoginAuthCookie(response)
	require.NotNil(t, renewed)
	require.True(t, renewed.HttpOnly)
	require.Equal(t, 30*24*60*60, renewed.MaxAge)
	checkLifetime(renewed.Value)

	bearer := testkit.RequestWithHeaders(t, http.MethodPost, "/api/session/renew", nil, http.Header{
		"Authorization": {"Bearer " + cookie.Value},
	})
	testkit.RequireStatus(t, bearer, http.StatusOK)
	require.Empty(t, bearer.Result().Cookies())
	require.Equal(t, "no-store", bearer.Header().Get("Cache-Control"))
	var body struct {
		Token    string `json:"access_token"`
		Lifetime int    `json:"expires_in"`
	}
	testkit.DecodeJSON(t, bearer, &body)
	checkLifetime(body.Token)
	require.Equal(t, 30*24*60*60, body.Lifetime)

	extension := &http.Cookie{Name: "auth_extension", Value: body.Token}
	web := testkit.Request(t, http.MethodGet, "/api/me", nil, cookie, extension)
	testkit.RequireStatus(t, web, http.StatusOK)
	require.Empty(t, web.Header().Get("X-Renew-Session"))
	testkit.RequireStatus(t, testkit.Request(t, http.MethodGet, "/api/me", nil, extension), http.StatusOK)
	logout := testkit.Request(t, http.MethodPost, "/api/logout", nil, extension)
	testkit.RequireStatus(t, logout, http.StatusOK)
	for _, token := range []string{cookie.Value, renewed.Value, body.Token} {
		headers := http.Header{"Authorization": {"Bearer " + token}}
		testkit.RequireStatus(t, testkit.RequestWithHeaders(t, http.MethodGet, "/api/me", nil, headers), http.StatusUnauthorized)
		testkit.RequireStatus(t, testkit.RequestWithHeaders(t, http.MethodPost, "/api/session/renew", nil, headers), http.StatusUnauthorized)
	}
	testkit.RequireStatus(t, testkit.AuthedRequest(t, user, http.MethodGet, "/api/me", nil), http.StatusOK)

	cookie.Value = auth.IssueJWTFor(user.ID, -time.Hour)
	expired := renew()
	require.Equal(t, http.StatusUnauthorized, expired.StatusCode)
	require.Empty(t, expired.Cookies())
}

func TestSessionReplacementRevokesLateExtensionRenewal(t *testing.T) {
	testkit.Truncate(t)
	user := testkit.CreateUser(t)
	cookie := testkit.AuthCookie(user)
	cookie.Value = auth.IssueJWTFor(user.ID, 7*24*time.Hour)
	headers := http.Header{"Authorization": {"Bearer " + cookie.Value}}
	renewal := testkit.RequestWithHeaders(t, http.MethodPost, "/api/session/renew", nil, headers)
	testkit.RequireStatus(t, renewal, http.StatusOK)
	var body struct {
		Token string `json:"access_token"`
	}
	testkit.DecodeJSON(t, renewal, &body)
	require.NotEmpty(t, body.Token)
	login := testkit.Request(t, http.MethodPost, "/api/telegram/login/callback", map[string]string{
		"init_data": testkit.BuildTelegramInitData(9090922, "another_user", "Another"),
	}, cookie)
	testkit.RequireStatus(t, login, http.StatusOK)
	current := telegramLoginAuthCookie(login.Result())
	require.NotNil(t, current)
	cookie.Name = "auth_extension"
	cookie.Value = body.Token
	testkit.RequireStatus(t, testkit.Request(t, http.MethodGet, "/api/me", nil, cookie), http.StatusUnauthorized)
	testkit.RequireStatus(t, testkit.Request(t, http.MethodGet, "/api/me", nil, cookie, current), http.StatusOK)
}

func TestBearerLogoutPreservesBrowserSession(t *testing.T) {
	testkit.Truncate(t)
	user := testkit.CreateUser(t)
	cookie := testkit.AuthCookie(user)
	headers := http.Header{"Authorization": {"Bearer " + auth.IssueJWT(user.ID)}}
	logout := testkit.RequestWithHeaders(t, http.MethodPost, "/api/logout", nil, headers, cookie)
	testkit.RequireStatus(t, logout, http.StatusOK)
	require.Empty(t, logout.Result().Cookies())
	testkit.RequireStatus(t, testkit.RequestWithHeaders(t, http.MethodGet, "/api/me", nil, headers), http.StatusUnauthorized)
	testkit.RequireStatus(t, testkit.Request(t, http.MethodGet, "/api/me", nil, cookie), http.StatusOK)
}

func TestExpiredWebsiteCookieDoesNotMaskExtensionAtSignOutOrReplacement(t *testing.T) {
	for _, path := range []string{"/api/logout", "/api/guest/login", "/api/telegram/login/callback"} {
		t.Run(path, func(t *testing.T) {
			testkit.Truncate(t)
			user := testkit.CreateUser(t)
			primary := testkit.AuthCookie(user)
			session, err := auth.DecodeSession(primary.Value)
			require.NoError(t, err)
			extension := &http.Cookie{Name: "auth_extension", Value: primary.Value}
			primary.Value = auth.RenewJWT(user.ID, session.ID, -time.Minute)
			status := http.StatusOK
			var body any
			switch path {
			case "/api/guest/login":
				status = http.StatusCreated
			case "/api/telegram/login/callback":
				body = map[string]string{"init_data": testkit.BuildTelegramInitData(9090923, "new_user", "New")}
			}
			response := testkit.Request(t, http.MethodPost, path, body, primary, extension)
			testkit.RequireStatus(t, response, status)
			cleared := false
			for _, cookie := range response.Result().Cookies() {
				if cookie.Name == extension.Name && cookie.MaxAge < 0 {
					cleared = true
				}
			}
			require.True(t, cleared)
			testkit.RequireStatus(t, testkit.Request(t, http.MethodGet, "/api/me", nil, extension), http.StatusUnauthorized)
		})
	}
}
