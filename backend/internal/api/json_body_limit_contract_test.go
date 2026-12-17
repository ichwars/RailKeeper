package api

import (
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"railkeeper/backend/internal/application"
	"railkeeper/backend/internal/infrastructure"
)

func TestWriteRoutesRejectOversizedJSONBodies(t *testing.T) {
	f := newContractFixture(t)
	f.config.DigitalCenterWorkspace = application.NewDigitalCenterWorkspaceService(
		infrastructure.NewDigitalCenterWorkspaceRepository(f.db),
		f.config.SettingsService, &apiWorkspaceECoSReader{}, nil, f.vehicles, f.auth,
	)
	f.router = NewRouter(f.config)

	cases := []struct {
		name, method, path string
		limit              int
	}{
		{"accessory import", http.MethodPost, "/api/v1/accessory-products/missing/documents/import-url", maxJSONBodyBytes},
		{"vehicle attachment import", http.MethodPost, "/api/v1/vehicles/missing/attachments/import-url", maxJSONBodyBytes},
		{"vehicle attachment update", http.MethodPut, "/api/v1/vehicles/missing/attachments/missing", maxJSONBodyBytes},
		{"master data create", http.MethodPost, "/api/v1/master-data/manufacturer", maxJSONBodyBytes},
		{"master data update", http.MethodPut, "/api/v1/master-data/manufacturer/missing", maxJSONBodyBytes},
		{"master data activity", http.MethodPatch, "/api/v1/master-data/manufacturer/missing/active", maxJSONBodyBytes},
		{"master data batch activity", http.MethodPatch, "/api/v1/master-data/manufacturer/active", maxJSONBodyBytes},
		{"symbol create", http.MethodPost, "/api/v1/master-data/symbols", maxSymbolMasterDataJSONBytes},
		{"symbol update", http.MethodPut, "/api/v1/master-data/symbols/missing", maxSymbolMasterDataJSONBytes},
		{"digital center preview", http.MethodPost, "/api/v1/digital-centers/read-sessions/missing/items/missing/write-preview", maxJSONBodyBytes},
		{"digital center confirm", http.MethodPost, "/api/v1/digital-centers/read-sessions/missing/items/missing/write-confirm", maxJSONBodyBytes},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// A streaming request can exceed the limit even when its first JSON value fits.
			body := io.MultiReader(strings.NewReader("{}"), strings.NewReader(strings.Repeat(" ", tc.limit-1)))
			request := httptest.NewRequest(tc.method, tc.path, body)
			request.Header.Set("Content-Type", "application/json")
			request.Header.Set("X-CSRF-Token", f.admin.CSRFToken)
			request.AddCookie(&http.Cookie{Name: "rk_session", Value: f.admin.SessionToken})
			response := httptest.NewRecorder()
			f.router.ServeHTTP(response, request)
			assertProblem(t, response, http.StatusRequestEntityTooLarge, "request_too_large")
		})
	}
}

func TestWriteRoutesKeepSupportedJSONRequests(t *testing.T) {
	f := newContractFixture(t)
	t.Run("accessory import rejects unknown fields", func(t *testing.T) {
		response := f.raw(t, http.MethodPost, "/api/v1/accessory-products/missing/documents/import-url",
			`{"unknownField":true}`)
		assertProblem(t, response, http.StatusBadRequest, "invalid_json")
	})
	t.Run("master data accepts exactly the default limit", func(t *testing.T) {
		body := `{"key":"json-limit-test","label":"JSON limit test"}`
		body += strings.Repeat(" ", maxJSONBodyBytes-len(body))
		response := f.raw(t, http.MethodPost, "/api/v1/master-data/manufacturer", body)
		assertStatus(t, response, http.StatusCreated)
	})
	t.Run("symbol create and update accept the supported image fields", func(t *testing.T) {
		imageData := "data:image/png;base64," + base64.StdEncoding.EncodeToString(make([]byte, 1024*1024))
		input := application.MasterDataInput{
			Key:   "json-limit-symbol",
			Label: "JSON limit symbol",
			Metadata: map[string]any{
				"imageData":         imageData,
				"activeImageData":   imageData,
				"inactiveImageData": imageData,
			},
		}
		symbolsPath := "/api/v1/master-data/symbols"
		assertStatus(t, f.call(t, http.MethodPost, symbolsPath, input), http.StatusCreated)
		assertStatus(t, f.call(t, http.MethodPut, symbolsPath+"/"+input.Key, input), http.StatusOK)
	})
}
