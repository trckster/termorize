package services

import (
	"termorize/src/data/db"

	"github.com/google/uuid"
)

func RecordPwaInstall(id uuid.UUID, platform string) error {
	return db.DB.Exec("INSERT INTO pwa_installs (id, platform) VALUES (?, ?) ON CONFLICT (id) DO NOTHING", id, platform).Error
}

type InstallCounts struct {
	Last7Days  int64 `json:"last_7_days"`
	Last30Days int64 `json:"last_30_days"`
	Total      int64 `json:"total"`
}

func pwaInstallStats() (map[string]InstallCounts, error) {
	var rows []struct {
		Platform string
		InstallCounts
	}
	err := db.DB.Raw(`
        SELECT platform,
            COUNT(*) FILTER (WHERE first_seen_at >= NOW() - INTERVAL '168 hours') AS last7_days,
            COUNT(*) FILTER (WHERE first_seen_at >= NOW() - INTERVAL '720 hours') AS last30_days,
            COUNT(*) AS total
        FROM pwa_installs
        GROUP BY platform
    `).Scan(&rows).Error
	stats := map[string]InstallCounts{"iphone": {}, "android": {}}
	for _, row := range rows {
		stats[row.Platform] = row.InstallCounts
	}
	return stats, err
}
