package authdata

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"railkeeper/backend/internal/authentication/management"
)

func (s *Store) FindResetUser(ctx context.Context, email string) (string, error) {
	var userID string
	err := s.db.QueryRowContext(ctx, `SELECT id FROM users WHERE lower(email)=lower(?)`, email).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		userID = ""
	} else if err != nil {
		return "", fmt.Errorf("read reset user: %w", err)
	}

	return userID, nil
}

// Keep the newest request events while retaining completed resets and other audit actions.
const passwordResetRequestAuditLimit = 1000

func (s *Store) CreateResetRequest(ctx context.Context, request management.ResetRequest) (bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("begin password reset request: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	now := s.now().UTC().Format(time.RFC3339)
	if _, err := tx.ExecContext(ctx, `DELETE FROM password_reset_requests WHERE expires_at<=? OR user_id IS NULL`, now); err != nil {
		return false, fmt.Errorf("remove expired or orphaned password reset requests: %w", err)
	}
	issued := false
	target := request.Email
	if request.UserID != "" {
		// The unique user_id index makes issuance conditional on there being no usable link.
		result, err := tx.ExecContext(ctx, `INSERT INTO password_reset_requests
 (id,user_id,email,token_hash,created_at,expires_at) VALUES(?,?,?,?,?,?)
 ON CONFLICT(user_id) DO UPDATE SET id=excluded.id,email=excluded.email,token_hash=excluded.token_hash,
 created_at=excluded.created_at,expires_at=excluded.expires_at,used_at=NULL,handled_at=NULL
 WHERE used_at IS NOT NULL OR handled_at IS NOT NULL OR expires_at IS NULL OR COALESCE(token_hash,'')=''`,
			randomID(), request.UserID, request.Email, nullableString(request.TokenHash), now, nullableString(request.ExpiresAt))
		if err != nil {
			return false, fmt.Errorf("create password reset request: %w", err)
		}
		count, err := result.RowsAffected()
		if err != nil {
			return false, fmt.Errorf("read password reset issuance: %w", err)
		}
		issued = count == 1
		target = request.UserID
	}
	if err := s.auditTx(ctx, tx, "", "PasswordResetRequested", "user", target, "{}"); err != nil {
		return false, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM audit_logs WHERE rowid IN (
 SELECT rowid FROM audit_logs WHERE action='PasswordResetRequested'
 ORDER BY rowid DESC LIMIT -1 OFFSET ?
)`, passwordResetRequestAuditLimit); err != nil {
		return false, fmt.Errorf("limit password reset request audit log: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("commit password reset request: %w", err)
	}
	return issued, nil
}
func (s *Store) ReadResetRequest(ctx context.Context, hash string) (management.ResetProof, error) {
	var proof management.ResetProof
	err := s.db.QueryRowContext(ctx, `SELECT id,COALESCE(user_id,''),COALESCE(expires_at,''),COALESCE(used_at,''),COALESCE(handled_at,'') FROM password_reset_requests WHERE token_hash=?`, hash).Scan(&proof.ID, &proof.UserID, &proof.ExpiresAt, &proof.UsedAt, &proof.HandledAt)
	if errors.Is(err, sql.ErrNoRows) {
		return proof, management.ErrPasswordResetInvalid
	}
	if err != nil {
		return proof, fmt.Errorf("read password reset token: %w", err)
	}
	return proof, nil
}
func (s *Store) CommitPasswordReset(ctx context.Context, proof management.ResetCommit) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin password reset: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	var current management.ResetProof
	err = tx.QueryRowContext(ctx, `SELECT id,COALESCE(user_id,''),COALESCE(expires_at,''),COALESCE(used_at,''),COALESCE(handled_at,'') FROM password_reset_requests WHERE id=? AND user_id=? AND token_hash=?`, proof.RequestID, proof.UserID, proof.TokenHash).Scan(&current.ID, &current.UserID, &current.ExpiresAt, &current.UsedAt, &current.HandledAt)
	if errors.Is(err, sql.ErrNoRows) {
		return management.ErrPasswordResetInvalid
	}
	if err != nil {
		return fmt.Errorf("recheck password reset: %w", err)
	}
	now := s.now().UTC()
	if !management.ValidResetProof(current, now) {
		return management.ErrPasswordResetInvalid
	}
	timestamp := now.Format(time.RFC3339)
	result, err := tx.ExecContext(ctx, `UPDATE password_reset_requests SET used_at=?,handled_at=? WHERE id=? AND used_at IS NULL AND handled_at IS NULL`, timestamp, timestamp, proof.RequestID)
	if err != nil {
		return fmt.Errorf("consume password reset: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read reset consumption: %w", err)
	}
	if count != 1 {
		return management.ErrPasswordResetInvalid
	}
	if err := requireOne(tx.ExecContext(ctx, `UPDATE users SET password_hash=? WHERE id=?`, proof.NextHash, proof.UserID)); err != nil {
		return fmt.Errorf("update reset password: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE sessions SET revoked_at=? WHERE user_id=? AND revoked_at IS NULL`, timestamp, proof.UserID); err != nil {
		return fmt.Errorf("revoke reset sessions: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE password_reset_requests SET handled_at=? WHERE user_id=? AND id<>? AND handled_at IS NULL`, timestamp, proof.UserID, proof.RequestID); err != nil {
		return fmt.Errorf("close other password reset requests: %w", err)
	}
	if err := s.auditTx(ctx, tx, proof.UserID, "PasswordResetCompleted", "user", proof.UserID, "{}"); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit password reset: %w", err)
	}
	return nil
}
