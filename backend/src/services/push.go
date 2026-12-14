package services

import (
	"context"
	"crypto/ecdh"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"termorize/src/config"
	"termorize/src/data/db"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
)

type PushMessage struct {
	Body  string `json:"body"`
	Tag   string `json:"tag"`
	Path  string `json:"path"`
	Badge *uint  `json:"badge,omitempty"`
}

type pushSubscription struct {
	Endpoint string
	UserID   uint
	P256dh   string
	Auth     string
}

var (
	ErrPushExpired   = errors.New("push subscription expired")
	ErrPushFailed    = errors.New("push delivery failed")
	ErrPushDisabled  = errors.New("push not configured")
	ErrPushThrottled = errors.New("push test rate limited")
)

// Only post to browser push providers. The endpoint comes from the client.
func validPushEndpoint(endpoint string) bool {
	u, err := url.Parse(endpoint)
	if err != nil || len(endpoint) > 2048 || u.Scheme != "https" || u.User != nil || u.Fragment != "" || len(u.Path) < 2 {
		return false
	}
	switch u.Host {
	case "fcm.googleapis.com", "updates.push.services.mozilla.com", "web.push.apple.com":
		return true
	}
	return strings.HasSuffix(u.Host, ".notify.windows.com") || strings.HasSuffix(u.Host, ".push.apple.com")
}

func ValidSubscription(s webpush.Subscription) bool {
	auth, err := base64.RawURLEncoding.DecodeString(s.Keys.Auth)
	if err != nil || len(auth) != 16 || !validPushEndpoint(s.Endpoint) {
		return false
	}
	key, err := base64.RawURLEncoding.DecodeString(s.Keys.P256dh)
	if err != nil {
		return false
	}
	_, err = ecdh.P256().NewPublicKey(key)
	return err == nil
}

func SubscribePush(userID uint, s webpush.Subscription) (bool, error) {
	// Never transfer a subscription between accounts or reset the test cooldown.
	result := db.DB.Exec(`INSERT INTO push_subscriptions (endpoint,user_id,p256dh,auth)
        VALUES (?,?,?,?) ON CONFLICT (endpoint) DO UPDATE SET
        p256dh=EXCLUDED.p256dh, auth=EXCLUDED.auth
        WHERE push_subscriptions.user_id=EXCLUDED.user_id`, s.Endpoint, userID, s.Keys.P256dh, s.Keys.Auth)
	return result.RowsAffected == 1, result.Error
}

// A subscription missing from the database may still be registering in another tab.
// Only request revocation when the browser proves it holds a different account's subscription.
func PushStatus(userID uint, s webpush.Subscription) (bool, bool, error) {
	var status struct{ Enabled, Revoke bool }
	err := db.DB.Raw(`SELECT user_id = ? AS enabled, user_id <> ? AND auth = ? AS revoke
        FROM push_subscriptions WHERE endpoint = ?`, userID, userID, s.Keys.Auth, s.Endpoint).Scan(&status).Error
	return status.Enabled, status.Revoke, err
}

func PushEnabled(userID uint, endpoint string) (bool, error) {
	var enabled bool
	err := db.DB.Raw("SELECT EXISTS (SELECT 1 FROM push_subscriptions WHERE user_id=? AND endpoint=?)", userID, endpoint).Scan(&enabled).Error
	return enabled, err
}

func UnsubscribePush(ctx context.Context, userID uint, endpoint string) error {
	return db.DB.WithContext(ctx).Exec("DELETE FROM push_subscriptions WHERE user_id=? AND endpoint=?", userID, endpoint).Error
}

var pushClient = &http.Client{
	Timeout:       10 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func deliverPush(ctx context.Context, s pushSubscription, message PushMessage) error {
	if !validPushEndpoint(s.Endpoint) {
		return ErrPushFailed
	}
	data, err := json.Marshal(message)
	if err != nil {
		return err
	}
	response, err := webpush.SendNotificationWithContext(ctx, data, &webpush.Subscription{
		Endpoint: s.Endpoint,
		Keys:     webpush.Keys{P256dh: s.P256dh, Auth: s.Auth},
	}, &webpush.Options{
		HTTPClient:      pushClient,
		TTL:             300,
		Subscriber:      config.GetVAPIDContact(),
		VAPIDPublicKey:  config.GetVAPIDPublicKey(),
		VAPIDPrivateKey: config.GetVAPIDPrivateKey(),
	})
	// Transport errors can contain the secret subscription URL.
	if err != nil {
		return ErrPushFailed
	}
	defer response.Body.Close()
	switch response.StatusCode {
	case http.StatusGone, http.StatusNotFound:
		if err := db.DB.Exec("DELETE FROM push_subscriptions WHERE user_id=? AND endpoint=? AND p256dh=? AND auth=?", s.UserID, s.Endpoint, s.P256dh, s.Auth).Error; err != nil {
			return err
		}
		return ErrPushExpired
	}
	if response.StatusCode/100 != 2 {
		return ErrPushFailed
	}
	return nil
}

// SendPush attempts every subscription even if one device is stale or unreachable.
func SendPush(ctx context.Context, userID uint, message PushMessage) error {
	if config.GetVAPIDPublicKey() == "" {
		return ErrPushDisabled
	}
	var subscriptions []pushSubscription
	if err := db.DB.WithContext(ctx).Raw(`SELECT s.* FROM push_subscriptions s JOIN users u ON u.id=s.user_id
        WHERE u.id = ? AND u.deleted_at IS NULL
          AND (u.guest_expires_at IS NULL OR u.guest_expires_at > NOW() AT TIME ZONE 'UTC')`, userID).Scan(&subscriptions).Error; err != nil {
		return err
	}
	var failures []error
	for _, s := range subscriptions {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := deliverPush(ctx, s, message); err != nil && !errors.Is(err, ErrPushExpired) {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}

func SendTestPush(ctx context.Context, userID uint, endpoint string) error {
	if config.GetVAPIDPublicKey() == "" {
		return ErrPushDisabled
	}
	var s pushSubscription
	result := db.DB.WithContext(ctx).Raw(`UPDATE push_subscriptions SET last_test_at=NOW()
        WHERE user_id=? AND endpoint=? AND (last_test_at IS NULL OR last_test_at<NOW()-INTERVAL '30 seconds')
        RETURNING *`, userID, endpoint).Scan(&s)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		enabled, err := PushEnabled(userID, endpoint)
		if err != nil {
			return err
		}
		if !enabled {
			return ErrPushExpired
		}
		return ErrPushThrottled
	}
	user, err := GetUserByID(userID)
	if err != nil {
		return err
	}
	body := "Notifications are working on this device."
	if user.Settings.SystemLanguage == "ru" {
		body = "Уведомления на этом устройстве работают."
	}
	return deliverPush(ctx, s, PushMessage{Body: body, Tag: "test", Path: "/settings"})
}
