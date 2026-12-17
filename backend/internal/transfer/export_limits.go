package transfer

import "time"

const (
	MaxExportBytes           = 25 * 1024 * 1024
	MaxExportRecords         = 20_000
	MaxExportJobsPerOwner    = 40
	MaxExportJobs            = 400
	MaxActiveExportsPerOwner = 1
	MaxActiveExports         = 2
	MaxExportBytesPerOwner   = 250 * 1024 * 1024
	MaxStoredExportBytes     = 1024 * 1024 * 1024
	ExportRetention          = 30 * 24 * time.Hour
	AbandonedExportAge       = time.Hour
)

type ExpiredExport struct {
	JobID        string
	RelativePath string
}
