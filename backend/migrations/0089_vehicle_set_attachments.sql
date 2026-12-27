CREATE TABLE vehicle_set_attachments (
  id TEXT PRIMARY KEY,
  vehicle_set_id TEXT NOT NULL REFERENCES vehicle_sets(id) ON DELETE CASCADE,
  file_name TEXT NOT NULL,
  original_name TEXT NOT NULL,
  description TEXT,
  category TEXT,
  mime_type TEXT,
  size_bytes INTEGER NOT NULL CHECK (size_bytes > 0),
  storage_path TEXT NOT NULL DEFAULT '' CHECK (storage_path = ''),
  blob_id TEXT NOT NULL REFERENCES file_blobs(id) CHECK (length(blob_id) > 0),
  maintenance_id TEXT NOT NULL DEFAULT '' CHECK (maintenance_id = ''),
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE INDEX idx_vehicle_set_attachments_owner ON vehicle_set_attachments(vehicle_set_id, created_at);
CREATE INDEX idx_vehicle_set_attachments_blob ON vehicle_set_attachments(blob_id);
