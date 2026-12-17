-- Keep only usable proofs from older installs, with the newest request per user.
DELETE FROM password_reset_requests
WHERE user_id IS NULL OR token_hash IS NULL OR token_hash = ''
   OR expires_at IS NULL OR expires_at <= strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
   OR handled_at IS NOT NULL OR used_at IS NOT NULL;

DELETE FROM password_reset_requests
WHERE rowid NOT IN (SELECT MAX(rowid) FROM password_reset_requests GROUP BY user_id);

-- A user deletion may leave a NULL user_id until the next reset request.
CREATE UNIQUE INDEX idx_password_reset_requests_user ON password_reset_requests(user_id);

CREATE INDEX idx_audit_logs_reset_requested ON audit_logs(action)
WHERE action = 'PasswordResetRequested';

-- Match passwordResetRequestAuditLimit in the reset store.
DELETE FROM audit_logs WHERE rowid IN (
  SELECT rowid FROM audit_logs WHERE action = 'PasswordResetRequested'
  ORDER BY rowid DESC LIMIT -1 OFFSET 1000
);
