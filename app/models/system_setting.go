package models

import "database/sql"

type SystemSetting struct {
	ID       int64
	KeyName  string
	KeyValue string
}

func (s *SystemSetting) TableName() string { return "system_settings" }

func GetSystemSetting(db *sql.DB, key, fallback string) string {
	var val string
	if err := db.QueryRow(`SELECT key_value FROM system_settings WHERE key_name = ? LIMIT 1`, key).Scan(&val); err != nil {
		return fallback
	}
	return val
}
