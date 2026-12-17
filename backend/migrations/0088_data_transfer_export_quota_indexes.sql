CREATE INDEX idx_data_transfer_exports_owner ON data_transfer_jobs(created_by_user_id)
  WHERE direction='export';
CREATE INDEX idx_data_transfer_exports_expiry ON data_transfer_jobs(updated_at, id)
  WHERE direction='export';
