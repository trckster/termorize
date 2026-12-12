package google

import (
	"context"
	"net/http"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
)

type stalledDetection struct{}

func (stalledDetection) RoundTrip(req *http.Request) (*http.Response, error) {
	<-req.Context().Done()
	return nil, req.Context().Err()
}

func TestLanguageDetectionTimesOutOnStalledRequest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		previous := http.DefaultTransport
		http.DefaultTransport = stalledDetection{}
		t.Cleanup(func() { http.DefaultTransport = previous })
		started := time.Now()
		_, err := (&translateClient{apiKey: "test"}).DetectLanguage("a test sentence")
		require.ErrorIs(t, err, context.DeadlineExceeded)
		require.Equal(t, 10*time.Second, time.Since(started))
	})
}
