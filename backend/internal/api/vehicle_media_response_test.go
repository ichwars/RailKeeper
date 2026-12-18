package api

import (
	"bytes"
	"mime"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"railkeeper/backend/internal/application"
)

func TestVehicleMediaUsesContentInsteadOfStoredMetadata(t *testing.T) {
	f := newContractFixture(t)
	vehicleID := f.vehicle(t)
	base := "/api/v1/vehicles/" + vehicleID
	text := []byte("Inert fixture with preserved bytes.\n")
	png := testPNG(t)
	if err := os.Mkdir(filepath.Join(f.dataDir, "uploads"), 0o700); err != nil && !os.IsExist(err) {
		t.Fatal(err)
	}
	for _, fixture := range []struct {
		name, fileName, storedType, wantType, wantDisposition string
		content                                               []byte
		image                                                 bool
	}{
		{"attachment ignores stored type", "manual.txt", "application/xhtml+xml", "text/plain; charset=utf-8", "inline", text, false},
		{"attachment uses PDF signature", "manual.pdf", "text/html", "application/pdf", "inline", []byte("%PDF-1.7\n"), false},
		{"attachment isolates HTML preview", "legacy.html", "image/png", "text/html; charset=utf-8", "inline", []byte("<html><p>Manual</p></html>"), false},
		{"attachment refuses mislabeled markup preview", "document.pdf", "application/pdf", "application/octet-stream", "attachment", []byte("<html><p>Manual</p></html>"), false},
		{"attachment displays XML as text", "manual.xml", "application/xml", "text/plain; charset=utf-8", "inline", []byte("<?xml version='1.0'?><manual/>"), false},
		{"attachment retains unknown bytes", "unknown.dat", "image/png", "application/octet-stream", "attachment", []byte{0, 1, 2, 3}, false},
		{"image rejects non-raster content", "cover.png", "text/html", "application/octet-stream", "attachment", text, true},
		{"image recognises raster content", "cover.png", "text/html", "image/png", "inline", png, true},
	} {
		for _, storage := range []string{"blob", "legacy"} {
			t.Run(fixture.name+"/"+storage, func(t *testing.T) {
				var path, blobID string
				if storage == "blob" {
					var err error
					blobID, err = f.config.FileBlobService.Store(t.Context(), fixture.content)
					if err != nil {
						t.Fatal(err)
					}
				} else {
					path = "uploads/" + fixture.fileName
					if err := os.WriteFile(filepath.Join(f.dataDir, path), fixture.content, 0o600); err != nil {
						t.Fatal(err)
					}
				}
				var endpoints []string
				if fixture.image {
					image, err := f.vehicles.CreateImage(t.Context(), vehicleID, application.VehicleImageInput{
						FileName: fixture.fileName, MimeType: fixture.storedType, BlobID: blobID, StoragePath: path,
						ThumbnailBlobID: blobID, ThumbnailPath: path,
					})
					if err != nil {
						t.Fatal(err)
					}
					location := base + "/images/" + image.ID
					endpoints = []string{location + "/file", location + "/thumbnail"}
				} else {
					attachment, err := f.vehicles.CreateAttachment(t.Context(), vehicleID, application.VehicleAttachmentInput{
						FileName: fixture.fileName, OriginalName: fixture.fileName, MimeType: fixture.storedType,
						SizeBytes: int64(len(fixture.content)), BlobID: blobID, StoragePath: path,
					})
					if err != nil {
						t.Fatal(err)
					}
					endpoints = []string{base + "/attachments/" + attachment.ID + "/download?inline=true"}
				}
				for _, endpoint := range endpoints {
					response := f.call(t, "GET", endpoint, nil)
					assertStatus(t, response, http.StatusOK)
					headers := response.Header()
					disposition, _, err := mime.ParseMediaType(headers.Get("Content-Disposition"))
					if err != nil || headers.Get("Content-Type") != fixture.wantType || disposition != fixture.wantDisposition ||
						headers.Get("X-Content-Type-Options") != "nosniff" || !bytes.Equal(response.Body.Bytes(), fixture.content) {
						t.Fatalf("unexpected media delivery: %v, headers %v", err, headers)
					}
					if fixture.wantType == "text/html; charset=utf-8" {
						csp := headers.Get("Content-Security-Policy")
						if !strings.HasPrefix(csp, "sandbox;") || strings.Contains(csp, "allow-") {
							t.Fatalf("HTML preview lacks isolation: %s", csp)
						}
					}
					request := httptest.NewRequest("GET", endpoint, nil)
					request.AddCookie(&http.Cookie{Name: "rk_session", Value: f.admin.SessionToken})
					request.Header.Set("Range", "bytes=0-2")
					partial := httptest.NewRecorder()
					f.router.ServeHTTP(partial, request)
					assertStatus(t, partial, http.StatusPartialContent)
					if !bytes.Equal(partial.Body.Bytes(), fixture.content[:3]) ||
						partial.Header().Get("Content-Type") != fixture.wantType {
						t.Fatal("range response lost the checked type or changed the bytes")
					}
				}
			})
		}
	}
}
