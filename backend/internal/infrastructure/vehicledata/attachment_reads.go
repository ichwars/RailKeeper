package vehicledata

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	vehiclemodel "railkeeper/backend/internal/inventory/vehicle"
)

type attachmentTable struct {
	table string
	owner string
	set   bool
}

var vehicleAttachmentTable = attachmentTable{table: "vehicle_attachments", owner: "vehicle_id"}
var setAttachmentTable = attachmentTable{table: "vehicle_set_attachments", owner: "vehicle_set_id", set: true}

type attachmentStore struct {
	db *sql.DB
	attachmentTable
}

type attachmentMutation struct {
	tx *sql.Tx
	attachmentTable
}

func NewAttachmentStore(db *sql.DB) vehiclemodel.AttachmentRepository {
	return &attachmentStore{db: db, attachmentTable: vehicleAttachmentTable}
}

func NewSetAttachmentStore(db *sql.DB) vehiclemodel.AttachmentRepository {
	return &attachmentStore{db: db, attachmentTable: setAttachmentTable}
}

func CheckSetAttachmentParent(ctx context.Context, db *sql.DB, id string) error {
	var exists bool
	if err := db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM vehicle_sets WHERE id=?)`, id).Scan(&exists); err != nil {
		return fmt.Errorf("check attachment set: %w", err)
	}
	if !exists {
		return vehiclemodel.ErrVehicleSetNotFound
	}
	return nil
}

func (s *attachmentStore) BeginAttachments(ctx context.Context) (vehiclemodel.AttachmentMutation, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	return &attachmentMutation{tx: tx, attachmentTable: s.attachmentTable}, nil
}
func (m *attachmentMutation) Commit() error   { return m.tx.Commit() }
func (m *attachmentMutation) Rollback() error { return m.tx.Rollback() }
func (s *attachmentStore) MaintenanceBelongs(ctx context.Context, id, maintenanceID string) (bool, error) {
	if s.set {
		return false, nil
	}
	return MaintenanceBelongsToVehicle(ctx, s.db, id, maintenanceID)
}
func (m *attachmentMutation) MaintenanceBelongs(ctx context.Context, id, maintenanceID string) (bool, error) {
	if m.set {
		return false, nil
	}
	return MaintenanceBelongsToVehicle(ctx, m.tx, id, maintenanceID)
}
func (s *attachmentStore) Attachment(ctx context.Context, id, attachmentID string) (*vehiclemodel.VehicleAttachment, error) {
	return s.readAttachment(ctx, s.db, id, attachmentID)
}
func (m *attachmentMutation) Attachment(ctx context.Context, id, attachmentID string) (*vehiclemodel.VehicleAttachment, error) {
	return m.readAttachment(ctx, m.tx, id, attachmentID)
}

func (s *attachmentStore) Attachments(ctx context.Context, vehicleID string) ([]vehiclemodel.VehicleAttachment, error) {
	return s.readAttachments(ctx, s.db, s.owner+"=?", vehicleID)
}

func ReadAttachmentsForVehicles(ctx context.Context, query vehicleMediaQuery, vehicleIDsJSON string) ([]vehiclemodel.VehicleAttachment, error) {
	return vehicleAttachmentTable.readAttachments(ctx, query, "vehicle_id IN (SELECT value FROM json_each(?))", vehicleIDsJSON)
}

func (t attachmentTable) readAttachments(ctx context.Context, query vehicleMediaQuery, filter string, arg string) ([]vehiclemodel.VehicleAttachment, error) {
	rows, err := query.QueryContext(ctx, `
SELECT id, `+t.owner+`, file_name, original_name, COALESCE(description, ''), COALESCE(category, ''),
       COALESCE(mime_type, ''), size_bytes, storage_path, COALESCE(blob_id, ''), COALESCE(maintenance_id, ''), created_at, updated_at
FROM `+t.table+`
WHERE `+filter+`
ORDER BY created_at ASC
`, arg)
	if err != nil {
		return nil, fmt.Errorf("list vehicle attachments: %w", err)
	}
	defer func() { _ = rows.Close() }()

	attachments := []vehiclemodel.VehicleAttachment{}
	for rows.Next() {
		var attachment vehiclemodel.VehicleAttachment
		if err := rows.Scan(
			&attachment.ID,
			&attachment.VehicleID,
			&attachment.FileName,
			&attachment.OriginalName,
			&attachment.Description,
			&attachment.Category,
			&attachment.MimeType,
			&attachment.SizeBytes,
			&attachment.StoragePath,
			&attachment.BlobID,
			&attachment.MaintenanceID,
			&attachment.CreatedAt,
			&attachment.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan vehicle attachment: %w", err)
		}
		attachment.Revision = vehiclemodel.AttachmentRevision(attachment)
		attachments = append(attachments, attachment)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate vehicle attachments: %w", err)
	}
	return attachments, nil
}
func (t attachmentTable) readAttachment(ctx context.Context, query queryRower, vehicleID, attachmentID string) (*vehiclemodel.VehicleAttachment, error) {
	var attachment vehiclemodel.VehicleAttachment
	err := query.QueryRowContext(ctx, `
SELECT id, `+t.owner+`, file_name, original_name, COALESCE(description, ''), COALESCE(category, ''),
       COALESCE(mime_type, ''), size_bytes, storage_path, COALESCE(blob_id, ''), COALESCE(maintenance_id, ''), created_at, updated_at
FROM `+t.table+`
WHERE id=? AND `+t.owner+`=?
`, strings.TrimSpace(attachmentID), strings.TrimSpace(vehicleID)).Scan(
		&attachment.ID,
		&attachment.VehicleID,
		&attachment.FileName,
		&attachment.OriginalName,
		&attachment.Description,
		&attachment.Category,
		&attachment.MimeType,
		&attachment.SizeBytes,
		&attachment.StoragePath,
		&attachment.BlobID,
		&attachment.MaintenanceID,
		&attachment.CreatedAt,
		&attachment.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, vehiclemodel.ErrVehicleNotFound
		}
		return nil, fmt.Errorf("get vehicle attachment: %w", err)
	}
	attachment.Revision = vehiclemodel.AttachmentRevision(attachment)
	return &attachment, nil
}
