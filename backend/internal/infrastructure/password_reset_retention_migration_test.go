package infrastructure_test

import (
	"path/filepath"
	"testing"

	"railkeeper/backend/internal/infrastructure"
)

func TestPasswordResetRetentionMigrationPreservesNewestUsableProof(t *testing.T) {
	migrations := filepath.Join("..", "..", "migrations")
	previous := t.TempDir()
	copyMigrationsThrough(t, migrations, previous, "0086_accessory_set_contents.sql")

	db, err := infrastructure.OpenSQLite(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := infrastructure.Migrate(db, previous); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(t.Context(), `INSERT INTO users(id,username,password_hash,created_at,email)
VALUES ('user','user','fixture','2000-01-01T00:00:00Z','user@example.test');
INSERT INTO password_reset_requests(id,user_id,email,created_at,expires_at,token_hash,handled_at) VALUES
 ('unknown',NULL,'unknown@example.test','2000-01-01T00:00:00Z',NULL,NULL,NULL),
 ('expired','user','user@example.test','2000-01-01T00:00:00Z','2000-01-01T00:01:00Z','expired-hash',NULL),
 ('handled','user','user@example.test','2000-01-01T00:00:00Z','2099-01-01T00:00:00Z','handled-hash','2000-01-01T00:01:00Z'),
 ('valid-older','user','user@example.test','2000-01-01T00:00:00Z','2099-01-01T00:00:00Z','older-hash',NULL),
 ('valid-newest','user','user@example.test','2000-01-01T00:00:00Z','2099-01-01T00:00:00Z','newest-hash',NULL);
WITH RECURSIVE seq(n) AS (SELECT 1 UNION ALL SELECT n+1 FROM seq WHERE n<1001)
INSERT INTO audit_logs(id, action, created_at)
SELECT 'old-request-'||n, 'PasswordResetRequested', '2000-01-01T00:00:00Z' FROM seq ORDER BY n;
INSERT INTO audit_logs(id,action,created_at) VALUES ('login', 'Login', '2000-01-01T00:00:00Z');`); err != nil {
		t.Fatal(err)
	}
	if err := infrastructure.Migrate(db, migrations); err != nil {
		t.Fatal(err)
	}
	var resetCount, auditCount, oldestAudit, latestAudit, otherAudit int
	var resetID string
	if err := db.QueryRowContext(t.Context(), `SELECT
 (SELECT COUNT(*) FROM password_reset_requests),
 (SELECT COALESCE(MAX(id),'') FROM password_reset_requests),
 (SELECT COUNT(*) FROM audit_logs WHERE action='PasswordResetRequested'),
 (SELECT COUNT(*) FROM audit_logs WHERE id='old-request-1'),
 (SELECT COUNT(*) FROM audit_logs WHERE id='old-request-1001'),
 (SELECT COUNT(*) FROM audit_logs WHERE id='login')`).
		Scan(&resetCount, &resetID, &auditCount, &oldestAudit, &latestAudit, &otherAudit); err != nil {
		t.Fatal(err)
	}
	if resetCount != 1 || resetID != "valid-newest" || auditCount != 1000 || oldestAudit != 0 || latestAudit != 1 || otherAudit != 1 {
		t.Fatalf("unexpected upgrade: resets=%d retained=%q request audits=%d oldest=%d latest=%d other=%d",
			resetCount, resetID, auditCount, oldestAudit, latestAudit, otherAudit)
	}
}
