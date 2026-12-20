package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"insurance-claims-api/apperror"
	"insurance-claims-api/dto"
	"insurance-claims-api/models"
	"insurance-claims-api/repository"
	"insurance-claims-api/services"
)

type PolicyHandler struct {
	service *services.PolicyService
}

func NewPolicyHandler(service *services.PolicyService) *PolicyHandler {
	return &PolicyHandler{service: service}
}

func (h *PolicyHandler) List(w http.ResponseWriter, r *http.Request) {
	var filter repository.PolicyFilter

	if rawUser := strings.TrimSpace(r.URL.Query().Get("userId")); rawUser != "" {
		uid, err := strconv.ParseInt(rawUser, 10, 64)
		if err != nil || uid <= 0 {
			apperror.WriteError(w, apperror.Validation("некорректный параметр userId"))
			return
		}
		filter.UserID = &uid
	}

	if rawStatus := strings.TrimSpace(r.URL.Query().Get("status")); rawStatus != "" {
		st := models.PolicyStatus(rawStatus)
		filter.Status = &st
	}

	list, err := h.service.List(r.Context(), filter)
	if err != nil {
		apperror.WriteError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, dto.NewPolicyResponses(list))
}

func (h *PolicyHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		apperror.WriteError(w, err)
		return
	}

	policy, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		apperror.WriteError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, dto.NewPolicyResponse(policy))
}

func (h *PolicyHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreatePolicyRequest
	if err := decodeJSON(r, &req); err != nil {
		apperror.WriteError(w, err)
		return
	}
	if err := req.Validate(); err != nil {
		apperror.WriteError(w, apperror.Validation(err.Error()))
		return
	}

	created, err := h.service.Create(r.Context(), 0, req)
	if err != nil {
		apperror.WriteError(w, err)
		return
	}

	resp := dto.NewPolicyResponse(created)
	w.Header().Set("Location", fmt.Sprintf("/api/policies/%d", resp.ID))
	writeJSON(w, http.StatusCreated, resp)
}

func (h *PolicyHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		apperror.WriteError(w, err)
		return
	}

	var req dto.UpdatePolicyStatusRequest
	if err := decodeJSON(r, &req); err != nil {
		apperror.WriteError(w, err)
		return
	}
	if err := req.Validate(); err != nil {
		apperror.WriteError(w, apperror.Validation(err.Error()))
		return
	}

	updated, err := h.service.UpdateStatus(r.Context(), id, req)
	if err != nil {
		apperror.WriteError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, dto.NewPolicyResponse(updated))
}

func (h *PolicyHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		apperror.WriteError(w, err)
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		apperror.WriteError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
