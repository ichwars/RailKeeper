package policy

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"railkeeper/backend/internal/transfer"
)

func MarshalDataTransferExport(
	job DataTransferJob,
	snapshot DataTransferSnapshot,
	createdAt string,
) ([]byte, string, string, error) {
	switch job.Format {
	case TransferJSON:
		payload, err := MarshalDataTransferPackage(snapshot, createdAt)
		return payload, "railkeeper-transfer.json", "application/json", err
	case TransferCSV:
		if len(job.Areas) != 1 {
			return nil, "", "", ErrDataTransferValidation
		}
		payload, err := MarshalDataTransferCSV(job.Areas[0], snapshot)
		return payload, "railkeeper-" + string(job.Areas[0]) + ".csv", "text/csv; charset=utf-8", err
	default:
		return nil, "", "", ErrDataTransferValidation
	}
}

func MarshalDataTransferPackage(snapshot DataTransferSnapshot, createdAt string) ([]byte, error) {
	prepareDataTransferSnapshotForExport(&snapshot)
	output := &exportBuffer{}
	createdAtJSON, _ := json.Marshal(createdAt)
	if _, err := fmt.Fprintf(output, "{\n  \"format\": %q,\n  \"version\": %d,\n  \"createdAt\": %s,\n  \"areas\": {",
		DataTransferPackageFormat, DataTransferPackageVersion, createdAtJSON); err != nil {
		return nil, err
	}
	hasAreas := false
	for _, writeArea := range []func() error{
		func() error { return appendTransferArea(output, &hasAreas, "vehicles", snapshot.Vehicles) },
		func() error { return appendTransferArea(output, &hasAreas, "vehicleSets", snapshot.VehicleSets) },
		func() error { return appendTransferArea(output, &hasAreas, "accessories", snapshot.Accessories) },
		func() error {
			return appendTransferArea(output, &hasAreas, "exhibitionLists", snapshot.ExhibitionLists)
		},
	} {
		if err := writeArea(); err != nil {
			return nil, err
		}
	}
	ending := "}\n}\n"
	if hasAreas {
		ending = "\n  " + ending
	}
	if _, err := output.Write([]byte(ending)); err != nil {
		return nil, err
	}
	return output.buffer.Bytes(), nil
}

// Encode each row separately so the JSON encoder never assembles the entire snapshot.
func appendTransferArea[T any](output *exportBuffer, hasAreas *bool, name string, records []T) error {
	if records == nil {
		return nil
	}
	if *hasAreas {
		if _, err := output.Write([]byte(",")); err != nil {
			return err
		}
	}
	*hasAreas = true
	if _, err := fmt.Fprintf(output, "\n    %q: [", name); err != nil {
		return err
	}
	for index, record := range records {
		if index > 0 {
			if _, err := output.Write([]byte(",")); err != nil {
				return err
			}
		}
		encoded, err := json.MarshalIndent(record, "      ", "  ")
		if err != nil {
			return fmt.Errorf("encode transfer %s record: %w", name, err)
		}
		if _, err := output.Write([]byte("\n      ")); err != nil {
			return err
		}
		if _, err := output.Write(encoded); err != nil {
			return err
		}
	}
	if len(records) > 0 {
		if _, err := output.Write([]byte("\n    ")); err != nil {
			return err
		}
	}
	_, err := output.Write([]byte("]"))
	return err
}

type exportBuffer struct{ buffer bytes.Buffer }

func (b *exportBuffer) Write(body []byte) (int, error) {
	if len(body) > transfer.MaxExportBytes-b.buffer.Len() {
		return 0, transfer.ErrDataTransferExportTooLarge
	}
	return b.buffer.Write(body)
}

func MarshalDataTransferCSV(area TransferArea, snapshot DataTransferSnapshot) ([]byte, error) {
	prepareDataTransferSnapshotForExport(&snapshot)
	output := &exportBuffer{}
	writer := csv.NewWriter(output)
	writer.Comma = ';'
	switch area {
	case TransferVehicles:
		if err := writer.Write(transferVehicleCSVHeaders()); err != nil {
			return nil, err
		}
		membersByID, membersByInventory, err := transferVehicleSetCSVMemberLookups(snapshot.VehicleSets)
		if err != nil {
			return nil, err
		}
		for _, vehicle := range snapshot.Vehicles {
			member := membersByID[vehicle.ID]
			if member == nil {
				member = membersByInventory[transferIdentity(vehicle.InventoryNumber)]
			}
			if err := writer.Write(SafeDataTransferCSVRow(transferVehicleCSVValues(vehicle, member))); err != nil {
				return nil, err
			}
		}
	case TransferAccessories:
		if err := writer.Write([]string{
			"Inventarnummer", "Hersteller", "Artikelnummer", "Bezeichnung", "Kategorie", "Erfassungsart",
			"Beschreibung", "EAN", "Artikelart", "Unterart", "Spurweiten", "Maßstab", "Listenpreis",
			"Packungsmenge", "Bestandseinheit", "Mindestbestand", "Inventarstrategie", "Bestand", "Einzelobjekte", "Setbestandteile",
		}); err != nil {
			return nil, err
		}
		for _, accessory := range snapshot.Accessories {
			contents, err := json.Marshal(accessory.SetContents)
			if err != nil {
				return nil, err
			}
			stock, err := json.Marshal(accessory.Stock)
			if err != nil {
				return nil, err
			}
			assets, err := json.Marshal(accessory.Assets)
			if err != nil {
				return nil, err
			}
			if err := writer.Write(SafeDataTransferCSVRow([]string{
				accessory.InventoryNumber, accessory.Manufacturer, accessory.ArticleNumber, accessory.Name,
				accessory.Category, accessory.TrackingMode, accessory.Description, accessory.EAN,
				accessory.ArticleType, accessory.Subtype, strings.Join(accessory.Gauges, ","), accessory.Scale,
				accessory.ListPrice, fmt.Sprintf("%d", accessory.PackageQuantity), accessory.StockUnit,
				fmt.Sprintf("%d", accessory.MinimumStock), accessory.InventoryStrategy, string(stock), string(assets), string(contents),
			})); err != nil {
				return nil, err
			}
		}
	default:
		return nil, fmt.Errorf("%w: unsupported CSV area %q", ErrDataTransferValidation, area)
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, fmt.Errorf("encode transfer CSV: %w", err)
	}
	return output.buffer.Bytes(), nil
}

func DataTransferAreasAllowed(selected, allowed []TransferArea) bool {
	if len(allowed) == 0 {
		return true
	}
	for _, area := range selected {
		if !slices.Contains(allowed, area) {
			return false
		}
	}
	return true
}

func DataTransferRecordCount(snapshot DataTransferSnapshot, areas []TransferArea) int {
	total := 0
	for _, area := range areas {
		switch area {
		case TransferVehicles:
			total += len(snapshot.Vehicles)
		case TransferAccessories:
			total += len(snapshot.Accessories)
		case TransferExhibitionLists:
			total += len(snapshot.ExhibitionLists)
		}
	}
	return total
}

func CloneTransferOptions(options map[string]any) map[string]any {
	if options == nil {
		return map[string]any{}
	}
	clone := make(map[string]any, len(options))
	for key, value := range options {
		clone[key] = value
	}
	return clone
}
