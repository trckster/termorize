package tests

import (
	"net/http"
	"testing"
	"time"

	"termorize/src/auth"
	"termorize/src/testkit"

	"github.com/stretchr/testify/require"
)

func TestRollingSessions(t *testing.T) {
	testkit.Truncate(t)
	user := testkit.CreateUser(t)
	cookie := testkit.AuthCookie(user)
	checkLifetime := func(token string) {
		t.Helper()
		id, expiry, err := auth.DecodeSession(token)
		require.NoError(t, err)
		require.Equal(t, user.ID, id)
		require.WithinDuration(t, time.Now().Add(30*24*time.Hour), expiry, 5*time.Second)
	}
	checkLifetime(cookie.Value)
	renew := func() *http.Response {
		return testkit.Request(t, http.MethodPost, "/api/session/renew", nil, cookie).Result()
	}
	require.Empty(t, renew().Cookies())
	cookie.Value = auth.IssueJWTFor(user.ID, 7*24*time.Hour)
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

	cookie.Value = auth.IssueJWTFor(user.ID, -time.Hour)
	expired := renew()
	require.Equal(t, http.StatusUnauthorized, expired.StatusCode)
	require.Empty(t, expired.Cookies())
}
