package authdata_test

import (
	"errors"
	"testing"

	"railkeeper/backend/internal/application"
	"railkeeper/backend/internal/credentials"
	"railkeeper/backend/internal/infrastructure/authdata"
)

func TestPasswordResetRequestStorageKeepsOneProofPerAccount(t *testing.T) {
	db, auth, adminID := originDatabase(t)
	store := authdata.NewStore(db)
	if _, err := auth.CreateUser(t.Context(), adminID, application.CreateUserInput{
		Username: "viewer", Email: "viewer@example.test", Password: "viewer-secure-password", Roles: []string{"Viewer"},
	}); err != nil {
		t.Fatal(err)
	}
	request := func(email string) string {
		t.Helper()
		result, err := auth.RequestPasswordReset(t.Context(), application.PasswordResetRequestInput{Email: email})
		if err != nil {
			t.Fatal(err)
		}
		return result.ResetToken
	}

	original := request("admin@example.test")
	other := request("viewer@example.test")
	current := request("admin@example.test")
	if original == "" || other == "" || current == "" || original == current {
		t.Fatal("expected independently issued reset links")
	}
	if _, err := store.ReadResetRequest(t.Context(), credentials.HashToken(original)); !errors.Is(err, application.ErrPasswordResetInvalid) {
		t.Fatalf("replaced proof was still readable: %v", err)
	}

	if _, err := db.ExecContext(t.Context(), `UPDATE password_reset_requests SET expires_at='2000-01-01T00:00:00Z' WHERE token_hash=?`, credentials.HashToken(other)); err != nil {
		t.Fatal(err)
	}
	if unissued := request("unknown@example.test"); unissued != "" {
		t.Fatal("unknown address received a reset token")
	}

	var stored, unknownAudits int
	if err := db.QueryRowContext(t.Context(), `SELECT
 (SELECT COUNT(*) FROM password_reset_requests),
 (SELECT COUNT(*) FROM audit_logs WHERE action='PasswordResetRequested' AND target_id='unknown@example.test')`).Scan(&stored, &unknownAudits); err != nil {
		t.Fatal(err)
	}
	if stored != 1 || unknownAudits != 1 {
		t.Fatalf("expected one active proof and one audit event for the unknown address, got %d and %d", stored, unknownAudits)
	}
	if _, err := store.ReadResetRequest(t.Context(), credentials.HashToken(other)); !errors.Is(err, application.ErrPasswordResetInvalid) {
		t.Fatalf("expired proof was retained: %v", err)
	}
	if err := auth.ResetPassword(t.Context(), application.PasswordResetConfirmInput{
		Token: current, NewPassword: "replacement-password",
	}); err != nil {
		t.Fatalf("latest valid reset link could not be used: %v", err)
	}
}

func TestPasswordResetRequestAuditRetentionIsScoped(t *testing.T) {
	db, auth, _ := originDatabase(t)
	if _, err := db.ExecContext(t.Context(), `WITH RECURSIVE seq(n) AS (SELECT 1 UNION ALL SELECT n+1 FROM seq WHERE n<1000)
INSERT INTO audit_logs(id, action, created_at)
SELECT 'request-'||n, 'PasswordResetRequested', '2000-01-01T00:00:00Z' FROM seq ORDER BY n;
INSERT INTO audit_logs(id,action,created_at)
VALUES ('completed', 'PasswordResetCompleted', '2000-01-01T00:00:00Z');`); err != nil {
		t.Fatal(err)
	}
	if _, err := auth.RequestPasswordReset(t.Context(), application.PasswordResetRequestInput{Email: "new@example.test"}); err != nil {
		t.Fatal(err)
	}

	var requests, oldest, newest, completed int
	if err := db.QueryRowContext(t.Context(), `SELECT
 (SELECT COUNT(*) FROM audit_logs WHERE action='PasswordResetRequested'),
 (SELECT COUNT(*) FROM audit_logs WHERE id='request-1'),
 (SELECT COUNT(*) FROM audit_logs WHERE action='PasswordResetRequested' AND target_id='new@example.test'),
 (SELECT COUNT(*) FROM audit_logs WHERE id='completed')`).Scan(&requests, &oldest, &newest, &completed); err != nil {
		t.Fatal(err)
	}
	if requests != 1000 || oldest != 0 || newest != 1 || completed != 1 {
		t.Fatalf("unexpected retention: requests=%d oldest=%d newest=%d completed=%d", requests, oldest, newest, completed)
	}
}
