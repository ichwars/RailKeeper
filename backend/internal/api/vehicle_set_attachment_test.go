package api

import (
	"encoding/json"
	"net/http"
	"testing"

	"railkeeper/backend/internal/application"
)

func TestVehicleSetAttachmentLifecycleAndBackup(t *testing.T) {
	f := newContractFixture(t)
	createSet := func(name string) *application.VehicleSet {
		t.Helper()
		set, err := f.vehicles.CreateSet(t.Context(), application.CreateVehicleSetInput{
			Set: application.VehicleSetInput{
				Name: name, Manufacturer: "Roco", Gauge: "H0", Category: "Wagen", Gattung: "Reisezugwagen",
			},
			Members: []application.CreateVehicleInput{{Name: "Wagen 1"}, {Name: "Wagen 2"}},
		}, f.adminID)
		if err != nil {
			t.Fatal(err)
		}
		return set
	}
	set, other := createSet("Set with manual"), createSet("Other set")
	path := "/api/v1/vehicle-sets/" + set.ID
	files := path + "/attachments"
	assertStatus(t, f.call(t, "GET", "/api/v1/vehicle-sets/missing/attachments", nil), http.StatusNotFound)
	assertStatus(t, authedJSONRequest(t, f.router, f.viewer, "POST", files, nil, true), http.StatusForbidden)

	importPath := files + "/import-url"
	assertStatus(t, authedJSONRequest(t, f.router, f.viewer, "POST", importPath, nil, true), http.StatusForbidden)
	assertStatus(t, f.call(t, "POST", importPath, map[string]string{"url": "invalid"}), http.StatusBadRequest)

	upload := f.upload(t, files, "set-manual.txt", []byte("set-specific file"), nil)
	assertStatus(t, upload, http.StatusCreated)
	var attachment setAttachmentResponse
	if err := json.Unmarshal(upload.Body.Bytes(), &attachment); err != nil {
		t.Fatal(err)
	}
	if attachment.VehicleSetID != set.ID || attachment.VehicleID != "" || attachment.Revision == "" {
		t.Fatal("response contains unexpected identity or revision")
	}
	entry := files + "/" + attachment.ID
	download := entry + "/download"
	for _, owner := range []string{"/api/v1/vehicles/" + set.Members[0].ID, "/api/v1/vehicle-sets/" + other.ID} {
		assertStatus(t, f.call(t, "GET", owner+"/attachments/"+attachment.ID+"/download", nil), http.StatusNotFound)
	}
	got := authedJSONRequest(t, f.router, f.viewer, "GET", download, nil, true)
	assertStatus(t, got, http.StatusOK)
	if got.Body.String() != "set-specific file" {
		t.Fatal("set attachment bytes differ from upload")
	}
	assertStatus(t, f.call(t, "GET", path+"/attachment-archive?file="+attachment.ID, nil), http.StatusOK)
	assertStatus(t, f.call(t, "PUT", entry, map[string]string{
		"description": "Annotated", "expectedRevision": attachment.Revision,
	}), http.StatusOK)
	assertStatus(t, f.call(t, "PUT", entry, map[string]string{
		"description": "Old revision", "expectedRevision": attachment.Revision,
	}), http.StatusConflict)

	backup, err := f.config.BackupService.Export(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	assertStatus(t, f.call(t, "DELETE", entry, nil), http.StatusNoContent)
	assertStatus(t, f.call(t, "GET", download, nil), http.StatusNotFound)
	if _, err := f.config.BackupService.Import(t.Context(), backup); err != nil {
		t.Fatal(err)
	}
	restored := f.call(t, "GET", download, nil)
	assertStatus(t, restored, http.StatusOK)
	if restored.Body.String() != got.Body.String() {
		t.Fatal("restored attachment bytes differ from upload")
	}
}
