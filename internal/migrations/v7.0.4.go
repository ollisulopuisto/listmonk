package migrations

import (
	"log"

	"github.com/jmoiron/sqlx"
	"github.com/knadh/koanf/v2"
	"github.com/knadh/stuffbin"
)

// V7_0_4 backfills the mandatory 2FA setting, user_passkeys.user_id index,
// and user_log audit log table that upstream added to its v7.0.0 migration body
// after this fork had already shipped v7.0.0 through v7.0.3. A DB at v7.0.3
// never reruns v7.0.0, so those objects would otherwise be missing on upgrade.
// The statements are identical to v7.0.0 and idempotent.
func V7_0_4(db *sqlx.DB, fs stuffbin.FileSystem, ko *koanf.Koanf, lo *log.Logger) error {
	if _, err := db.Exec(`
        INSERT INTO settings (key, value) VALUES
            ('security.mandatory_twofa', '{"enabled": false, "user_roles": []}')
        ON CONFLICT (key) DO NOTHING;

        CREATE INDEX IF NOT EXISTS idx_user_passkeys_user_id ON user_passkeys (user_id);

        CREATE TABLE IF NOT EXISTS user_log (
            id          BIGSERIAL PRIMARY KEY,
            user_id     INTEGER NULL,
            username    TEXT NOT NULL DEFAULT '',
            event       TEXT NOT NULL,
            ip          TEXT NOT NULL DEFAULT '',
            user_agent  TEXT NOT NULL DEFAULT '',
            meta        JSONB NOT NULL DEFAULT '{}',
            created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
        );
        -- Keep historical actor IDs even when the acting account deletes itself.
        ALTER TABLE user_log DROP CONSTRAINT IF EXISTS user_log_user_id_fkey;
        CREATE INDEX IF NOT EXISTS idx_user_log_user_id ON user_log (user_id);
        CREATE INDEX IF NOT EXISTS idx_user_log_event ON user_log (event);
	`); err != nil {
		return err
	}

	return nil
}
