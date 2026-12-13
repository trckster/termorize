package services

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestCalendarDateAcrossSkippedMidnight(t *testing.T) {
	location, err := time.LoadLocation("America/Santiago")
	require.NoError(t, err)
	// At 04:00 UTC the local clock jumps from 23:59 to 01:00.
	after := time.Date(2026, 9, 6, 4, 0, 0, 0, time.UTC).In(location)
	today := calendarDate(after)
	require.Equal(t, "2026-09-06", today.Format(time.DateOnly))
	require.Equal(t, calendarDate(after.Add(-time.Minute)), today.AddDate(0, 0, -1))
}
