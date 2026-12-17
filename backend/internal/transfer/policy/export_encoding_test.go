package policy

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"railkeeper/backend/internal/transfer"
)

func TestBoundedTransferJSONKeepsExistingExportFormat(t *testing.T) {
	snapshot := DataTransferSnapshot{
		Vehicles:        []TransferVehicle{{InventoryNumber: "RK-1", Description: "Beispiel\n& <Hinweis>"}},
		Accessories:     []TransferAccessory{},
		ExhibitionLists: []TransferExhibitionList{{Designation: "Show", Entries: []TransferExhibitionEntry{{Owner: "Fixture"}}}},
	}
	for _, snapshot := range []DataTransferSnapshot{snapshot, {}} {
		const createdAt = "2026-01-01T10:00:00Z"
		want, err := json.MarshalIndent(DataTransferPackage{
			Format: DataTransferPackageFormat, Version: DataTransferPackageVersion, CreatedAt: createdAt,
			Areas: DataTransferPackageAreas(snapshot),
		}, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		got, err := MarshalDataTransferPackage(snapshot, createdAt)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, append(want, '\n')) {
			t.Fatalf("export format changed\ngot:\n%s\nwant:\n%s", got, want)
		}
	}
}

func TestTransferExportEncodersStopAtFileSizeLimit(t *testing.T) {
	description := strings.Repeat("x", 1024*1024)
	vehicles := make([]TransferVehicle, transfer.MaxExportBytes/len(description))
	for i := range vehicles {
		vehicles[i] = TransferVehicle{Description: description}
	}
	snapshot := DataTransferSnapshot{Vehicles: vehicles}
	jsonPayload, jsonErr := MarshalDataTransferPackage(snapshot, "2026-01-01T10:00:00Z")
	if jsonPayload != nil || !errors.Is(jsonErr, transfer.ErrDataTransferExportTooLarge) {
		t.Fatalf("large JSON returned %d bytes: %v", len(jsonPayload), jsonErr)
	}
	csvPayload, csvErr := MarshalDataTransferCSV(TransferVehicles, snapshot)
	if csvPayload != nil || !errors.Is(csvErr, transfer.ErrDataTransferExportTooLarge) {
		t.Fatalf("large CSV returned %d bytes: %v", len(csvPayload), csvErr)
	}
}
