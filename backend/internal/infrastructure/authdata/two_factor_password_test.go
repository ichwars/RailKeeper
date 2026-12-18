package authdata_test

import (
	"errors"
	"testing"

	"railkeeper/backend/internal/authentication"
	"railkeeper/backend/internal/credentials"
	"railkeeper/backend/internal/infrastructure/authdata"
)

func TestTwoFactorEnrollmentRejectsStalePasswordProof(t *testing.T) {
	db, _, id := originDatabase(t)
	store := authdata.NewStore(db)
	ctx := t.Context()
	account, err := store.ReadCredential(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	staleHash := account.PasswordHash
	newHash, err := credentials.Hash("synthetic-replacement-password")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, "UPDATE users SET password_hash=? WHERE id=?", newHash, id); err != nil {
		t.Fatal(err)
	}
	rejected, err := store.PrepareTwoFactor(ctx, id, staleHash, func() (string, error) {
		t.Fatal("stale password proof generated a secret")
		return "", nil
	})
	if !errors.Is(err, authentication.ErrInvalidLogin) || rejected.Secret != "" {
		t.Fatal("stale password proof was accepted for preparation")
	}
	prepared, err := store.PrepareTwoFactor(ctx, id, newHash, credentials.GenerateTOTPSecret)
	if err != nil {
		t.Fatal(err)
	}
	rejected, err = store.PrepareTwoFactor(ctx, id, staleHash, credentials.GenerateTOTPSecret)
	if !errors.Is(err, authentication.ErrInvalidLogin) || rejected.Secret != "" {
		t.Fatal("stale password proof revealed a pending secret")
	}
	if err := store.CommitTwoFactorEnable(ctx, id, staleHash, prepared.Secret, 1); !errors.Is(err, authentication.ErrInvalidLogin) {
		t.Fatalf("activation accepted stale password proof: %v", err)
	}
	state, err := store.ReadTwoFactor(ctx, id)
	if err != nil || state.Enabled || state.Secret != prepared.Secret {
		t.Fatal("rejected activation changed the prepared factor", err)
	}
}
