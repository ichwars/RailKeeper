package api

import (
	"errors"
	"net/http"

	"railkeeper/backend/internal/application"
	vehiclemodel "railkeeper/backend/internal/inventory/vehicle"
)

type setAttachmentResponse struct {
	VehicleSetID string `json:"vehicleSetId"`
	application.VehicleAttachment
}

func setAttachment(attachment application.VehicleAttachment) setAttachmentResponse {
	id := attachment.VehicleID
	attachment.VehicleID = ""
	return setAttachmentResponse{VehicleSetID: id, VehicleAttachment: attachment}
}

func (a *App) attachmentTarget(r *http.Request) (*vehiclemodel.AttachmentService, string) {
	if setID := r.PathValue("setID"); setID != "" {
		return a.vehicleService.AttachmentCollection(true), setID
	}
	return a.vehicleService.AttachmentCollection(false), r.PathValue("id")
}

func respondAttachment(w http.ResponseWriter, r *http.Request, status int, attachment *application.VehicleAttachment) {
	if r.PathValue("setID") != "" {
		respondJSON(w, status, setAttachment(*attachment))
		return
	}
	respondJSON(w, status, attachment)
}

func (a *App) listVehicleSetAttachments(w http.ResponseWriter, r *http.Request) {
	service, id := a.attachmentTarget(r)
	if err := service.CheckParent(r.Context(), id); err != nil {
		if errors.Is(err, application.ErrVehicleSetNotFound) {
			respondProblem(w, http.StatusNotFound, "vehicle_set_not_found", "Vehicle set not found.")
			return
		}
		a.logger.Error("set attachment parent lookup failed", "error", err)
		respondProblem(w, http.StatusInternalServerError, "attachment_list_failed", "Could not list attachments.")
		return
	}
	items, err := service.Attachments(r.Context(), id)
	if err != nil {
		a.logger.Error("set attachment list failed", "error", err)
		respondProblem(w, http.StatusInternalServerError, "attachment_list_failed", "Could not list attachments.")
		return
	}
	result := make([]setAttachmentResponse, 0, len(items))
	for _, item := range items {
		result = append(result, setAttachment(item))
	}
	respondJSON(w, http.StatusOK, result)
}
