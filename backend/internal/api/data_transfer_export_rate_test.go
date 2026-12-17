package api

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"railkeeper/backend/internal/application"
	"railkeeper/backend/internal/infrastructure"
)

func TestExportCreationRateIncludesRetryAndSeparatesActors(t *testing.T) {
	f := newContractFixture(t)
	repo := infrastructure.NewDataTransferRepository(f.db)
	service := configureExportRateTest(t, f, repo)
	profile, err := service.CreateProfile(t.Context(), application.CreateDataTransferProfileInput{
		Name: "Vehicles", Direction: application.TransferExport, Format: application.TransferCSV,
		Areas: []application.TransferArea{application.TransferVehicles},
	}, f.adminID)
	if err != nil {
		t.Fatal(err)
	}
	history, err := repo.CreateJob(t.Context(), application.DataTransferJob{
		ProfileID: profile.ID, CreatedByUserID: f.adminID, Direction: application.TransferExport,
		State: application.TransferJobFailed, Format: profile.Format, Areas: profile.Areas,
	})
	if err != nil {
		t.Fatal(err)
	}
	createPath := "/api/v1/data-transfer/jobs/export"
	createBody := map[string]string{"profileId": profile.ID}
	for range 4 {
		assertStatus(t, f.call(t, http.MethodPost, createPath, createBody), http.StatusCreated)
	}
	retryPath := "/api/v1/data-transfer/jobs/" + history.ID + "/retry"
	assertStatus(t, f.call(t, http.MethodPost, retryPath, nil), http.StatusCreated)
	assertExportRateRejected(t, f.call(t, http.MethodPost, createPath, createBody))
	assertExportRateRejected(t, f.call(t, http.MethodPost, retryPath, nil))
	assertStatus(t, authedJSONRequest(t, f.router, f.viewer, http.MethodPost, createPath, createBody, true),
		http.StatusCreated)
}

func TestExportExecutionRateUsesCallerAndLeavesRejectedJobInDraft(t *testing.T) {
	f := newContractFixture(t)
	repo := infrastructure.NewDataTransferRepository(f.db)
	configureExportRateTest(t, f, repo)
	for index := range 4 {
		job, err := repo.CreateJob(t.Context(), application.DataTransferJob{
			CreatedByUserID: f.adminID, Direction: application.TransferExport,
			State: application.TransferJobDraft, Format: application.TransferCSV,
			Areas: []application.TransferArea{application.TransferVehicles},
		})
		if err != nil {
			t.Fatal(err)
		}
		path := "/api/v1/data-transfer/jobs/" + job.ID + "/execute"
		response := authedJSONRequest(t, f.router, f.viewer, http.MethodPost, path, nil, true)
		if index < 3 {
			assertStatus(t, response, http.StatusOK)
			continue
		}
		assertExportRateRejected(t, response)
		saved, err := repo.GetJob(t.Context(), job.ID)
		if err != nil || saved.State != application.TransferJobDraft {
			t.Fatalf("rejected export was claimed: state=%q error=%v", saved.State, err)
		}
		assertStatus(t, f.call(t, http.MethodPost, path, nil), http.StatusOK)
	}
}

func TestExportGlobalRatesAreIndependentAndApplyAcrossUsers(t *testing.T) {
	f := newContractFixture(t)
	repo := infrastructure.NewDataTransferRepository(f.db)
	service := configureExportRateTest(t, f, repo)
	profile, err := service.CreateProfile(t.Context(), application.CreateDataTransferProfileInput{
		Name: "Vehicles", Direction: application.TransferExport, Format: application.TransferCSV,
		Areas: []application.TransferArea{application.TransferVehicles},
	}, f.adminID)
	if err != nil {
		t.Fatal(err)
	}
	fillBudget := func(scope string, attempts, globalLimit int) {
		t.Helper()
		for index := range attempts {
			allowed, err := f.config.RateLimitService.AllowWithGlobal(t.Context(), scope,
				fmt.Sprintf("other-%d", index), 1, globalLimit, application.ExportRateWindow)
			if err != nil || !allowed {
				t.Fatalf("prepare %s attempt %d: allowed=%v error=%v", scope, index, allowed, err)
			}
		}
	}
	fillBudget("data_transfer_export_execute", 12, 12)
	createPath := "/api/v1/data-transfer/jobs/export"
	createBody := map[string]string{"profileId": profile.ID}
	created := f.call(t, http.MethodPost, createPath, createBody)
	assertStatus(t, created, http.StatusCreated)
	jobID := responseID(t, created)
	executePath := "/api/v1/data-transfer/jobs/" + jobID + "/execute"
	assertExportRateRejected(t, authedJSONRequest(t, f.router, f.viewer, http.MethodPost, executePath, nil, true))

	fillBudget("data_transfer_export_create", 29, 30)
	assertExportRateRejected(t, authedJSONRequest(t, f.router, f.viewer, http.MethodPost, createPath, createBody, true))
}

func configureExportRateTest(t *testing.T, f *contractFixture, repo *infrastructure.DataTransferRepository) *application.DataTransferService {
	t.Helper()
	rateLimits := application.NewRateLimitService(f.db)
	service := application.NewDataTransferService(repo, f.dataDir, application.WithExportRateLimiter(rateLimits))
	f.config.DataTransferService = service
	f.config.RateLimitService = rateLimits
	f.router = NewRouter(f.config)
	return service
}

func assertExportRateRejected(t *testing.T, response *httptest.ResponseRecorder) {
	t.Helper()
	assertProblem(t, response, http.StatusTooManyRequests, "data_transfer_export_rate_limited")
	if got := response.Header().Get("Retry-After"); got != "60" {
		t.Fatalf("Retry-After=%q, want 60", got)
	}
}
