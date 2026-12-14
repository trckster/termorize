package tests

import (
	"encoding/base64"
	"io"
	"net/http"
	"termorize/src/config"
	"termorize/src/models"
	"termorize/src/services"
	"termorize/src/testkit"
	"testing"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/stretchr/testify/require"
)

const pushRoute = "/api/push-subscriptions"

func configurePush(t *testing.T) {
	t.Helper()
	private, public, err := webpush.GenerateVAPIDKeys()
	require.NoError(t, err)
	t.Cleanup(config.LoadEnv)
	t.Setenv("VAPID_PRIVATE_KEY", private)
	t.Setenv("VAPID_CONTACT", "test@example.org")
	config.LoadEnv()
	settings := testkit.Request(t, http.MethodGet, "/api/settings", nil)
	testkit.RequireStatus(t, settings, http.StatusOK)
	require.Contains(t, settings.Body.String(), public)
	require.NotContains(t, settings.Body.String(), private)
}

func subscription(t *testing.T, endpoint string) webpush.Subscription {
	t.Helper()
	_, key, err := webpush.GenerateVAPIDKeys()
	require.NoError(t, err)
	return webpush.Subscription{Endpoint: endpoint, Keys: webpush.Keys{
		Auth: base64.RawURLEncoding.EncodeToString(make([]byte, 16)), P256dh: key,
	}}
}

func TestPushSubscriptionOwnership(t *testing.T) {
	testkit.Truncate(t)
	configurePush(t)
	owner, other := testkit.CreateUser(t), testkit.CreateUser(t)
	device := subscription(t, "https://web.push.apple.com/device")
	testkit.RequireStatus(t, testkit.Request(t, http.MethodPut, pushRoute, device), http.StatusUnauthorized)
	stale := map[string]any{"endpoint": device.Endpoint, "keys": device.Keys, "expected_user_id": other.ID}
	for _, op := range []struct{ method, path string }{
		{http.MethodPut, pushRoute}, {http.MethodDelete, pushRoute},
		{http.MethodPost, pushRoute + "/status"}, {http.MethodPost, pushRoute + "/test"},
	} {
		testkit.RequireStatus(t, testkit.AuthedRequest(t, owner, op.method, op.path, stale), http.StatusPreconditionFailed)
	}
	for range 2 {
		testkit.RequireStatus(t, testkit.AuthedRequest(t, owner, http.MethodPut, pushRoute, device), http.StatusNoContent)
	}
	testkit.RequireStatus(t, testkit.AuthedRequest(t, other, http.MethodPut, pushRoute, device), http.StatusConflict)
	testkit.RequireStatus(t, testkit.AuthedRequest(t, other, http.MethodPost, pushRoute+"/test", device), http.StatusGone)
	testkit.RequireStatus(t, testkit.AuthedRequest(t, other, http.MethodDelete, pushRoute, device), http.StatusNoContent)
	status := func(user models.User, wantEnabled, wantRevoke bool) {
		t.Helper()
		rec := testkit.AuthedRequest(t, user, http.MethodPost, pushRoute+"/status", device)
		testkit.RequireStatus(t, rec, http.StatusOK)
		var body struct {
			Enabled bool `json:"enabled"`
			Revoke  bool `json:"revoke"`
		}
		testkit.DecodeJSON(t, rec, &body)
		require.Equal(t, wantEnabled, body.Enabled)
		require.Equal(t, wantRevoke, body.Revoke)
	}
	status(owner, true, false)
	status(other, false, true)
	testkit.RequireStatus(t, testkit.AuthedRequest(t, owner, http.MethodDelete, pushRoute, device), http.StatusNoContent)
	status(owner, false, false)
}

func TestPushRejectsInvalidSubscriptions(t *testing.T) {
	testkit.Truncate(t)
	configurePush(t)
	user := testkit.CreateUser(t)
	for _, endpoint := range []string{"http://web.push.apple.com/device", "https://example.org/device", "https://fcm.googleapis.com:444/send", "https://web.push.apple.com@example.org/send", "https://127.0.0.1/send"} {
		testkit.RequireStatus(t, testkit.AuthedRequest(t, user, http.MethodPut, pushRoute, subscription(t, endpoint)), http.StatusBadRequest)
	}
	invalid := subscription(t, "https://fcm.googleapis.com/wp/device")
	invalid.Keys.P256dh = "invalid"
	testkit.RequireStatus(t, testkit.AuthedRequest(t, user, http.MethodPut, pushRoute, invalid), http.StatusBadRequest)
	t.Setenv("VAPID_PRIVATE_KEY", "")
	config.LoadEnv()
	testkit.RequireStatus(t, testkit.AuthedRequest(t, user, http.MethodPut, pushRoute, invalid), http.StatusServiceUnavailable)
}

type pushTransport func(*http.Request) (*http.Response, error)

func (f pushTransport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestPushDelivery(t *testing.T) {
	testkit.Truncate(t)
	configurePush(t)
	user := testkit.CreateUser(t)
	phone := subscription(t, "https://web.push.apple.com/phone")
	desktop := subscription(t, "https://updates.push.services.mozilla.com/wpush/v2/desktop")
	tablet := subscription(t, "https://fcm.googleapis.com/wp/tablet")
	for _, s := range []webpush.Subscription{phone, desktop, tablet} {
		testkit.RequireStatus(t, testkit.AuthedRequest(t, user, http.MethodPut, pushRoute, s), http.StatusNoContent)
	}
	other := testkit.CreateUser(t)
	testkit.RequireStatus(t, testkit.AuthedRequest(t, other, http.MethodPut, pushRoute, subscription(t, "https://web.push.apple.com/other")), http.StatusNoContent)
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	var sent []string
	http.DefaultTransport = pushTransport(func(req *http.Request) (*http.Response, error) {
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "aes128gcm", req.Header.Get("Content-Encoding"))
		require.Contains(t, req.Header.Get("Authorization"), "vapid t=")
		data, err := io.ReadAll(req.Body)
		require.NoError(t, err)
		require.NotEmpty(t, data)
		require.NotContains(t, string(data), "private message")
		sent = append(sent, req.URL.String())
		code := http.StatusCreated
		switch req.URL.String() {
		case desktop.Endpoint:
			code = http.StatusGone
		case tablet.Endpoint:
			code = http.StatusServiceUnavailable
		}
		return &http.Response{StatusCode: code, Body: http.NoBody}, nil
	})
	testkit.RequireStatus(t, testkit.AuthedRequest(t, user, http.MethodPost, pushRoute+"/test", phone), http.StatusNoContent)
	testkit.RequireStatus(t, testkit.AuthedRequest(t, user, http.MethodPost, pushRoute+"/test", phone), http.StatusTooManyRequests)
	require.Equal(t, []string{phone.Endpoint}, sent)
	sent = nil
	message := services.PushMessage{Body: "private message", Path: "/quiz"}
	require.ErrorIs(t, services.SendPush(t.Context(), user.ID, message), services.ErrPushFailed)
	require.ElementsMatch(t, []string{phone.Endpoint, desktop.Endpoint, tablet.Endpoint}, sent)
	sent = nil
	require.ErrorIs(t, services.SendPush(t.Context(), user.ID, message), services.ErrPushFailed)
	require.ElementsMatch(t, []string{phone.Endpoint, tablet.Endpoint}, sent)
}

func TestExpiredGuestPushCleanup(t *testing.T) {
	testkit.Truncate(t)
	configurePush(t)
	expires := time.Now().UTC().Add(time.Hour)
	guest := testkit.CreateUser(t, func(u *models.User) { u.GuestExpiresAt = &expires })
	permanent := testkit.CreateUser(t)
	for _, user := range []models.User{guest, permanent} {
		device := subscription(t, "https://web.push.apple.com/"+user.Username)
		testkit.RequireStatus(t, testkit.AuthedRequest(t, user, http.MethodPut, pushRoute, device), http.StatusNoContent)
	}
	deleted, err := services.DeleteExpiredGuestUsers(expires.Add(time.Second))
	require.NoError(t, err)
	require.Equal(t, int64(1), deleted)
	for _, user := range []models.User{guest, permanent} {
		enabled, err := services.PushEnabled(user.ID, "https://web.push.apple.com/"+user.Username)
		require.NoError(t, err)
		require.Equal(t, user.ID == permanent.ID, enabled)
	}
}

func TestPushLogoutRemovesOnlyThisBrowserAfterAccountCheck(t *testing.T) {
	testkit.Truncate(t)
	configurePush(t)
	owner, other := testkit.CreateUser(t), testkit.CreateUser(t)
	phone := subscription(t, "https://web.push.apple.com/phone")
	desktop := subscription(t, "https://fcm.googleapis.com/wp/desktop")
	for _, device := range []webpush.Subscription{phone, desktop} {
		testkit.RequireStatus(t, testkit.AuthedRequest(t, owner, http.MethodPut, pushRoute, device), http.StatusNoContent)
	}
	body := map[string]any{"expected_user_id": owner.ID, "push_endpoint": phone.Endpoint}
	testkit.RequireStatus(t, testkit.AuthedRequest(t, other, http.MethodPost, "/api/logout", body), http.StatusPreconditionFailed)
	enabled, err := services.PushEnabled(owner.ID, phone.Endpoint)
	require.NoError(t, err)
	require.True(t, enabled)
	testkit.RequireStatus(t, testkit.AuthedRequest(t, owner, http.MethodPost, "/api/logout", body), http.StatusOK)
	for _, device := range []webpush.Subscription{phone, desktop} {
		enabled, err := services.PushEnabled(owner.ID, device.Endpoint)
		require.NoError(t, err)
		require.Equal(t, device.Endpoint == desktop.Endpoint, enabled)
	}
}
