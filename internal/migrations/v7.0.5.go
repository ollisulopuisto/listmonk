package migrations

import (
	"log"

	"github.com/jmoiron/sqlx"
	"github.com/knadh/koanf/v2"
	"github.com/knadh/stuffbin"
)

// V7_0_5 adds the fork's optional per-list sender for opt-in confirmations.
func V7_0_5(db *sqlx.DB, fs stuffbin.FileSystem, ko *koanf.Koanf, lo *log.Logger) error {
	_, err := db.Exec(`ALTER TABLE lists ADD COLUMN IF NOT EXISTS from_email TEXT NOT NULL DEFAULT ''`)
	return err
}
