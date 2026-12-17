package infrastructure

import (
	"context"
	"database/sql"
	"fmt"

	"railkeeper/backend/internal/transfer"
)

// Count child records too, so one exhibition or accessory cannot bypass the snapshot budget.
func checkExportSnapshotSize(ctx context.Context, tx *sql.Tx, areas []transfer.TransferArea) error {
	remaining := transfer.MaxExportRecords
	for _, area := range areas {
		var query string
		switch area {
		case transfer.TransferVehicles:
			query = `SELECT (SELECT COUNT(*) FROM vehicles) + (SELECT COUNT(*) FROM vehicle_sets)
				+ (SELECT COUNT(*) FROM vehicle_set_members)`
		case transfer.TransferAccessories:
			query = `SELECT (SELECT COUNT(*) FROM accessory_products) + (SELECT COUNT(*) FROM accessory_stock)
				+ (SELECT COUNT(*) FROM accessory_assets)`
		case transfer.TransferExhibitionLists:
			query = `SELECT (SELECT COUNT(*) FROM exhibition_lists) + (SELECT COUNT(*) FROM exhibition_entries)`
		default:
			return transfer.ErrDataTransferValidation
		}
		var count int
		if err := tx.QueryRowContext(ctx, query).Scan(&count); err != nil {
			return fmt.Errorf("count %s export records: %w", area, err)
		}
		if count > remaining {
			return transfer.ErrDataTransferExportTooLarge
		}
		remaining -= count
	}
	return nil
}
