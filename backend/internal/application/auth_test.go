package application_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"railkeeper/backend/internal/application"
)

func TestPasswordResetResultDoesNotExposeAccountDependentExpiry(t *testing.T) {
	data, err := json.Marshal(application.PasswordResetRequestResult{
		Status:    "ready",
		Message:   "generic",
		ExpiresAt: "2030-01-01T00:00:00Z",
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "expiresAt") || strings.Contains(string(data), "2030-01-01") {
		t.Fatalf("password reset response exposes account-dependent expiry: %s", data)
	}
}

func TestLoginCreatesReadableSession(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	setup := application.NewSetupService(db)
	auth := application.NewAuthService(db)

	if err := setup.CreateAdmin(ctx, application.CreateAdminInput{
		Username: "admin",
		Email:    "admin@example.test",
		Password: "very-secure-password",
	}); err != nil {
		t.Fatal(err)
	}

	result, err := auth.Login(ctx, application.LoginInput{
		Username: "admin",
		Password: "very-secure-password",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.SessionToken == "" || result.CSRFToken == "" {
		t.Fatal("login should return session and csrf tokens")
	}
	if result.Session.Username != "admin" {
		t.Fatalf("unexpected username %q", result.Session.Username)
	}

	session, err := auth.CurrentSession(ctx, result.SessionToken)
	if err != nil {
		t.Fatal(err)
	}
	if session.CSRFToken != result.CSRFToken {
		t.Fatal("session should return the stored csrf token")
	}
	if len(session.Roles) != 3 {
		t.Fatalf("expected 3 roles, got %d", len(session.Roles))
	}
}

func TestLoginRejectsInvalidPassword(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	setup := application.NewSetupService(db)
	auth := application.NewAuthService(db)

	if err := setup.CreateAdmin(ctx, application.CreateAdminInput{
		Username: "admin",
		Email:    "admin@example.test",
		Password: "very-secure-password",
	}); err != nil {
		t.Fatal(err)
	}

	_, err := auth.Login(ctx, application.LoginInput{
		Username: "admin",
		Password: "wrong-password",
	})
	if !errors.Is(err, application.ErrInvalidLogin) {
		t.Fatalf("expected invalid login error, got %v", err)
	}
}

func TestTwoFactorProtectsLogin(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	setup := application.NewSetupService(db)
	now := time.Unix(1700000000, 0)
	auth := application.NewAuthService(db, application.WithAuthClock(func() time.Time { return now }))

	if err := setup.CreateAdmin(ctx, application.CreateAdminInput{
		Username: "admin",
		Email:    "admin@example.test",
		Password: "very-secure-password",
	}); err != nil {
		t.Fatal(err)
	}
	users, err := auth.ListUsers(ctx)
	if err != nil {
		t.Fatal(err)
	}
	userID := users[0].ID
	prepared, err := auth.PrepareTwoFactor(ctx, userID, application.TwoFactorSetupInput{CurrentPassword: "very-secure-password"})
	if err != nil {
		t.Fatal(err)
	}
	if prepared.Secret == "" || prepared.OtpauthURL == "" {
		t.Fatalf("expected setup secret and provisioning url, got %#v", prepared)
	}
	code := testTOTPCode(t, prepared.Secret, now)
	status, err := auth.EnableTwoFactor(ctx, userID, application.TwoFactorEnableInput{CurrentPassword: "very-secure-password", Code: code})
	if err != nil {
		t.Fatal(err)
	}
	if !status.Enabled {
		t.Fatalf("expected enabled status, got %#v", status)
	}
	if _, err := auth.Login(ctx, application.LoginInput{Username: "admin", Password: "very-secure-password"}); !errors.Is(err, application.ErrTwoFactorRequired) {
		t.Fatalf("expected two factor required, got %v", err)
	}
	now = now.Add(90 * time.Second)
	result, err := auth.Login(ctx, application.LoginInput{
		Username:      "admin",
		Password:      "very-secure-password",
		TwoFactorCode: testTOTPCode(t, prepared.Secret, now),
	})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Session.TwoFactorEnabled {
		t.Fatal("session should report enabled two-factor auth")
	}
	now = now.Add(90 * time.Second)
	if err := auth.DisableTwoFactor(ctx, userID, result.SessionToken, application.TwoFactorDisableInput{
		CurrentPassword: "very-secure-password",
		Code:            testTOTPCode(t, prepared.Secret, now),
	}); err != nil {
		t.Fatal(err)
	}
	disabled, err := auth.TwoFactorStatus(ctx, userID)
	if err != nil {
		t.Fatal(err)
	}
	if disabled.Enabled || disabled.Prepared {
		t.Fatalf("expected disabled and cleared two-factor auth, got %#v", disabled)
	}
}

func TestPasswordResetRequestIsRecorded(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	setup := application.NewSetupService(db)
	auth := application.NewAuthService(db)

	if err := setup.CreateAdmin(ctx, application.CreateAdminInput{
		Username: "admin",
		Email:    "admin@example.test",
		Password: "very-secure-password",
	}); err != nil {
		t.Fatal(err)
	}

	result, err := auth.RequestPasswordReset(ctx, application.PasswordResetRequestInput{Email: "admin@example.test"})
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "ready" || result.ResetToken == "" || result.ExpiresAt == "" {
		t.Fatalf("expected ready reset with token, got %#v", result)
	}
	var count int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM password_reset_requests WHERE email='admin@example.test' AND token_hash IS NOT NULL`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("expected one reset request, got %d", count)
	}
}

func testTOTPCode(t *testing.T, secret string, at time.Time) string {
	t.Helper()
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(strings.ToUpper(strings.TrimSpace(secret)))
	if err != nil {
		t.Fatal(err)
	}
	var counter [8]byte
	binary.BigEndian.PutUint64(counter[:], uint64(at.Unix()/30))
	mac := hmac.New(sha1.New, key)
	if _, err := mac.Write(counter[:]); err != nil {
		t.Fatal(err)
	}
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	value := binary.BigEndian.Uint32(sum[offset:offset+4]) & 0x7fffffff
	return fmt.Sprintf("%06d", value%1000000)
}

func TestPasswordResetChangesPasswordOnce(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	setup := application.NewSetupService(db)
	auth := application.NewAuthService(db)

	if err := setup.CreateAdmin(ctx, application.CreateAdminInput{
		Username: "admin",
		Email:    "admin@example.test",
		Password: "very-secure-password",
	}); err != nil {
		t.Fatal(err)
	}

	result, err := auth.RequestPasswordReset(ctx, application.PasswordResetRequestInput{Email: "admin@example.test"})
	if err != nil {
		t.Fatal(err)
	}
	if err := auth.ResetPassword(ctx, application.PasswordResetConfirmInput{
		Token:       result.ResetToken,
		NewPassword: "new-secure-password",
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := auth.Login(ctx, application.LoginInput{Username: "admin", Password: "very-secure-password"}); !errors.Is(err, application.ErrInvalidLogin) {
		t.Fatalf("expected old password to fail, got %v", err)
	}
	if _, err := auth.Login(ctx, application.LoginInput{Username: "admin", Password: "new-secure-password"}); err != nil {
		t.Fatalf("expected new password to work: %v", err)
	}
	if err := auth.ResetPassword(ctx, application.PasswordResetConfirmInput{
		Token:       result.ResetToken,
		NewPassword: "another-secure-password",
	}); !errors.Is(err, application.ErrPasswordResetInvalid) {
		t.Fatalf("expected used reset token to fail, got %v", err)
	}
}

func TestLogoutRevokesSession(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	setup := application.NewSetupService(db)
	auth := application.NewAuthService(db)

	if err := setup.CreateAdmin(ctx, application.CreateAdminInput{
		Username: "admin",
		Email:    "admin@example.test",
		Password: "very-secure-password",
	}); err != nil {
		t.Fatal(err)
	}

	result, err := auth.Login(ctx, application.LoginInput{
		Username: "admin",
		Password: "very-secure-password",
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := auth.ValidateCSRF(ctx, result.SessionToken, result.CSRFToken); err != nil {
		t.Fatal(err)
	}

	if err := auth.Logout(ctx, result.SessionToken); err != nil {
		t.Fatal(err)
	}

	_, err = auth.CurrentSession(ctx, result.SessionToken)
	if !errors.Is(err, application.ErrUnauthorized) {
		t.Fatalf("expected unauthorized after logout, got %v", err)
	}
}

func TestListAndRevokeSessions(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	setup := application.NewSetupService(db)
	auth := application.NewAuthService(db)

	if err := setup.CreateAdmin(ctx, application.CreateAdminInput{
		Username: "admin",
		Email:    "admin@example.test",
		Password: "very-secure-password",
	}); err != nil {
		t.Fatal(err)
	}
	result, err := auth.Login(ctx, application.LoginInput{
		Username: "admin",
		Password: "very-secure-password",
	})
	if err != nil {
		t.Fatal(err)
	}
	sessions, err := auth.ListSessions(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) != 1 || !sessions[0].Active || sessions[0].Username != "admin" {
		t.Fatalf("expected active admin session, got %#v", sessions)
	}
	if err := auth.RevokeSession(ctx, "", sessions[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, err := auth.CurrentSession(ctx, result.SessionToken); !errors.Is(err, application.ErrUnauthorized) {
		t.Fatalf("expected revoked session to be unauthorized, got %v", err)
	}
}

func TestListSessionsHonorsLimit(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	setup := application.NewSetupService(db)
	auth := application.NewAuthService(db)

	if err := setup.CreateAdmin(ctx, application.CreateAdminInput{
		Username: "admin",
		Email:    "admin@example.test",
		Password: "very-secure-password",
	}); err != nil {
		t.Fatal(err)
	}
	for range 4 {
		if _, err := auth.Login(ctx, application.LoginInput{
			Username: "admin",
			Password: "very-secure-password",
		}); err != nil {
			t.Fatal(err)
		}
	}

	sessions, err := auth.ListSessions(ctx, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) != 2 {
		t.Fatalf("expected two limited sessions, got %#v", sessions)
	}
}

func TestChangeOwnPasswordKeepsCurrentSessionAndRevokesOthers(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	setup := application.NewSetupService(db)
	auth := application.NewAuthService(db)

	if err := setup.CreateAdmin(ctx, application.CreateAdminInput{
		Username: "admin",
		Email:    "admin@example.test",
		Password: "very-secure-password",
	}); err != nil {
		t.Fatal(err)
	}
	current, err := auth.Login(ctx, application.LoginInput{
		Username: "admin",
		Password: "very-secure-password",
	})
	if err != nil {
		t.Fatal(err)
	}
	other, err := auth.Login(ctx, application.LoginInput{
		Username: "admin",
		Password: "very-secure-password",
	})
	if err != nil {
		t.Fatal(err)
	}
	sessions, err := auth.ListSessions(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) != 2 {
		t.Fatalf("expected two sessions, got %#v", sessions)
	}

	if err := auth.ChangeOwnPassword(ctx, sessions[0].UserID, current.SessionToken, application.ChangePasswordInput{
		CurrentPassword: "very-secure-password",
		NewPassword:     "even-more-secure-password",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := auth.CurrentSession(ctx, current.SessionToken); err != nil {
		t.Fatalf("current session should remain valid, got %v", err)
	}
	if _, err := auth.CurrentSession(ctx, other.SessionToken); !errors.Is(err, application.ErrUnauthorized) {
		t.Fatalf("other session should be revoked, got %v", err)
	}
	if _, err := auth.Login(ctx, application.LoginInput{Username: "admin", Password: "very-secure-password"}); !errors.Is(err, application.ErrInvalidLogin) {
		t.Fatalf("old password should fail, got %v", err)
	}
	if _, err := auth.Login(ctx, application.LoginInput{Username: "admin", Password: "even-more-secure-password"}); err != nil {
		t.Fatalf("new password should work, got %v", err)
	}
}

func TestListAuditLogReturnsRecentSecurityEvents(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	setup := application.NewSetupService(db)
	auth := application.NewAuthService(db)

	if err := setup.CreateAdmin(ctx, application.CreateAdminInput{
		Username: "admin",
		Email:    "admin@example.test",
		Password: "very-secure-password",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := auth.Login(ctx, application.LoginInput{
		Username: "admin",
		Password: "wrong-password",
	}); !errors.Is(err, application.ErrInvalidLogin) {
		t.Fatalf("expected invalid login, got %v", err)
	}
	if _, err := auth.Login(ctx, application.LoginInput{
		Username: "admin",
		Password: "very-secure-password",
	}); err != nil {
		t.Fatal(err)
	}

	entries, err := auth.ListAuditLog(ctx, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 {
		t.Fatalf("expected three audit entries, got %d", len(entries))
	}
	actions := map[string]application.AuditLogEntry{}
	for _, entry := range entries {
		actions[entry.Action] = entry
	}
	if actions["Login"].ActorUsername != "admin" {
		t.Fatalf("expected login entry for admin, got %#v", actions["Login"])
	}
	if actions["LoginFailed"].TargetID != "admin" {
		t.Fatalf("expected failed login target, got %#v", actions["LoginFailed"])
	}
}

func TestValidateCSRFRejectsWrongToken(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	setup := application.NewSetupService(db)
	auth := application.NewAuthService(db)

	if err := setup.CreateAdmin(ctx, application.CreateAdminInput{
		Username: "admin",
		Email:    "admin@example.test",
		Password: "very-secure-password",
	}); err != nil {
		t.Fatal(err)
	}

	result, err := auth.Login(ctx, application.LoginInput{
		Username: "admin",
		Password: "very-secure-password",
	})
	if err != nil {
		t.Fatal(err)
	}

	err = auth.ValidateCSRF(ctx, result.SessionToken, "wrong-token")
	if !errors.Is(err, application.ErrInvalidCSRF) {
		t.Fatalf("expected invalid csrf error, got %v", err)
	}
}

func TestRequireRoleAllowsEditorForViewerEndpoints(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	setup := application.NewSetupService(db)
	auth := application.NewAuthService(db)

	if err := setup.CreateAdmin(ctx, application.CreateAdminInput{
		Username: "admin",
		Email:    "admin@example.test",
		Password: "very-secure-password",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := auth.CreateUser(ctx, "", application.CreateUserInput{
		Username: "editor",
		Password: "editor-secure-password",
		Roles:    []string{"Editor"},
	}); err != nil {
		t.Fatal(err)
	}

	result, err := auth.Login(ctx, application.LoginInput{
		Username: "editor",
		Password: "editor-secure-password",
	})
	if err != nil {
		t.Fatal(err)
	}

	userID, err := auth.RequireRole(ctx, result.SessionToken, "Viewer")
	if err != nil {
		t.Fatal(err)
	}
	if userID == "" {
		t.Fatal("expected actor user id")
	}
}

func TestRequireRoleDoesNotTreatMesseAsViewer(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	setup := application.NewSetupService(db)
	auth := application.NewAuthService(db)

	if err := setup.CreateAdmin(ctx, application.CreateAdminInput{
		Username: "admin",
		Email:    "admin@example.test",
		Password: "very-secure-password",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := auth.CreateUser(ctx, "", application.CreateUserInput{
		Username: "messe",
		Email:    "messe@example.test",
		Password: "messe-secure-password",
		Roles:    []string{"Messe"},
	}); err != nil {
		t.Fatal(err)
	}

	result, err := auth.Login(ctx, application.LoginInput{
		Username: "messe",
		Password: "messe-secure-password",
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := auth.RequireRole(ctx, result.SessionToken, "Viewer"); !errors.Is(err, application.ErrForbidden) {
		t.Fatalf("expected messe user to be forbidden from viewer role, got %v", err)
	}
	if userID, err := auth.RequireAnyRole(ctx, result.SessionToken, "Viewer", "Messe"); err != nil || userID == "" {
		t.Fatalf("expected messe user to pass explicit messe fallback, userID=%q err=%v", userID, err)
	}
}

func TestCreateUserAssignsMesseRole(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	setup := application.NewSetupService(db)
	auth := application.NewAuthService(db)

	if err := setup.CreateAdmin(ctx, application.CreateAdminInput{
		Username: "admin",
		Email:    "admin@example.test",
		Password: "very-secure-password",
	}); err != nil {
		t.Fatal(err)
	}

	user, err := auth.CreateUser(ctx, "", application.CreateUserInput{
		Username: "messe",
		Email:    "messe@example.test",
		Password: "very-secure-password",
		Roles:    []string{"Messe"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if user.Username != "messe" || !testHasRole(user.Roles, "Messe") {
		t.Fatalf("expected messe user with Messe role, got %#v", user)
	}
}

func TestUpdateUserProtectsLastAdmin(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	setup := application.NewSetupService(db)
	auth := application.NewAuthService(db)

	if err := setup.CreateAdmin(ctx, application.CreateAdminInput{
		Username: "admin",
		Email:    "admin@example.test",
		Password: "very-secure-password",
	}); err != nil {
		t.Fatal(err)
	}
	users, err := auth.ListUsers(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(users) != 1 {
		t.Fatalf("expected one admin, got %d", len(users))
	}

	_, err = auth.UpdateUser(ctx, "", users[0].ID, application.UpdateUserInput{
		Username: "admin",
		Roles:    []string{"Viewer"},
	})
	if !errors.Is(err, application.ErrLastAdmin) {
		t.Fatalf("expected last admin error, got %v", err)
	}
}

func TestUpdateUserPasswordRevokesExistingSessions(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	setup := application.NewSetupService(db)
	auth := application.NewAuthService(db)

	if err := setup.CreateAdmin(ctx, application.CreateAdminInput{
		Username: "admin",
		Email:    "admin@example.test",
		Password: "very-secure-password",
	}); err != nil {
		t.Fatal(err)
	}
	user, err := auth.CreateUser(ctx, "", application.CreateUserInput{
		Username: "viewer",
		Password: "very-secure-password",
		Roles:    []string{"Viewer"},
	})
	if err != nil {
		t.Fatal(err)
	}
	viewerSession, err := auth.Login(ctx, application.LoginInput{
		Username: "viewer",
		Password: "very-secure-password",
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := auth.UpdateUser(ctx, "", user.ID, application.UpdateUserInput{
		Username: "viewer",
		Password: "new-secure-password",
		Roles:    []string{"Viewer"},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := auth.CurrentSession(ctx, viewerSession.SessionToken); !errors.Is(err, application.ErrUnauthorized) {
		t.Fatalf("expected old session to be revoked, got %v", err)
	}
	if _, err := auth.Login(ctx, application.LoginInput{Username: "viewer", Password: "very-secure-password"}); !errors.Is(err, application.ErrInvalidLogin) {
		t.Fatalf("old password should fail, got %v", err)
	}
	if _, err := auth.Login(ctx, application.LoginInput{Username: "viewer", Password: "new-secure-password"}); err != nil {
		t.Fatalf("new password should work, got %v", err)
	}
}

func TestDeleteUserAllowsRemovingSecondAdmin(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	setup := application.NewSetupService(db)
	auth := application.NewAuthService(db)

	if err := setup.CreateAdmin(ctx, application.CreateAdminInput{
		Username: "admin",
		Email:    "admin@example.test",
		Password: "very-secure-password",
	}); err != nil {
		t.Fatal(err)
	}
	second, err := auth.CreateUser(ctx, "", application.CreateUserInput{
		Username: "second-admin",
		Password: "very-secure-password",
		Roles:    []string{"Admin", "Editor", "Viewer"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := auth.DeleteUser(ctx, "", second.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := auth.GetUser(ctx, second.ID); !errors.Is(err, application.ErrUserNotFound) {
		t.Fatalf("expected user not found after delete, got %v", err)
	}
}

func testHasRole(roles []string, role string) bool {
	for _, current := range roles {
		if current == role {
			return true
		}
	}
	return false
}
