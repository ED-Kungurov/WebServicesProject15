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

type ClaimHandler struct {
	service *services.ClaimService
}

func NewClaimHandler(service *services.ClaimService) *ClaimHandler {
	return &ClaimHandler{service: service}
}

func (h *ClaimHandler) List(w http.ResponseWriter, r *http.Request) {
	var filter repository.ClaimFilter

	if rawPolicy := strings.TrimSpace(r.URL.Query().Get("policyId")); rawPolicy != "" {
		pid, err := strconv.ParseInt(rawPolicy, 10, 64)
		if err != nil || pid <= 0 {
			apperror.WriteError(w, apperror.Validation("некорректный параметр policyId"))
			return
		}
		filter.PolicyID = &pid
	}

	if rawUser := strings.TrimSpace(r.URL.Query().Get("userId")); rawUser != "" {
		uid, err := strconv.ParseInt(rawUser, 10, 64)
		if err != nil || uid <= 0 {
			apperror.WriteError(w, apperror.Validation("некорректный параметр userId"))
			return
		}
		filter.UserID = &uid
	}

	if rawStatus := strings.TrimSpace(r.URL.Query().Get("status")); rawStatus != "" {
		st := models.ClaimStatus(rawStatus)
		filter.Status = &st
	}

	list, err := h.service.List(r.Context(), filter)
	if err != nil {
		apperror.WriteError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, dto.NewClaimResponses(list))
}

func (h *ClaimHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		apperror.WriteError(w, err)
		return
	}

	claim, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		apperror.WriteError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, dto.NewClaimResponse(claim))
}

func (h *ClaimHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateClaimRequest
	if err := decodeJSON(r, &req); err != nil {
		apperror.WriteError(w, err)
		return
	}
	if err := req.Validate(); err != nil {
		apperror.WriteError(w, apperror.Validation(err.Error()))
		return
	}

	created, err := h.service.Create(r.Context(), req)
	if err != nil {
		apperror.WriteError(w, err)
		return
	}

	resp := dto.NewClaimResponse(created)
	w.Header().Set("Location", fmt.Sprintf("/api/claims/%d", resp.ID))
	writeJSON(w, http.StatusCreated, resp)
}

func (h *ClaimHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		apperror.WriteError(w, err)
		return
	}

	var req dto.UpdateClaimStatusRequest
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

	writeJSON(w, http.StatusOK, dto.NewClaimResponse(updated))
}

func (h *ClaimHandler) Delete(w http.ResponseWriter, r *http.Request) {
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
