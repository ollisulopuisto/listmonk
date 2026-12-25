package migrations

import (
	"log"

	"github.com/jmoiron/sqlx"
	"github.com/knadh/koanf/v2"
	"github.com/knadh/stuffbin"
)

// V7_0_3 backfills the login method settings and user_passkeys table that
// upstream added to its v7.0.0 migration body after this fork had already
// shipped v7.0.0, v7.0.1, and v7.0.2. A DB at v7.0.2 never reruns v7.0.0, so
// passkey login and password-login-disable settings would otherwise be missing.
// The statements are identical to v7.0.0 and idempotent.
func V7_0_3(db *sqlx.DB, fs stuffbin.FileSystem, ko *koanf.Koanf, lo *log.Logger) error {
	_, err := db.Exec(`
        -- Login methods.
        INSERT INTO settings (key, value) VALUES
            ('security.enable_passkey_login', 'false'),
            ('security.enable_password_login', 'true')
        ON CONFLICT (key) DO NOTHING;

        CREATE TABLE IF NOT EXISTS user_passkeys (
            id          SERIAL PRIMARY KEY,
            user_id     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
            name        TEXT NOT NULL,
            credential  JSONB NOT NULL,
            created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
        );
        CREATE UNIQUE INDEX IF NOT EXISTS idx_user_passkeys_credential ON user_passkeys ((credential->>'id'));
	`)
	return err
}
