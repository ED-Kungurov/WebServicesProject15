package handlers

import (
	"net/http"

	"insurance-claims-api/apperror"
	"insurance-claims-api/dto"
	"insurance-claims-api/services"
)

type AuthHandler struct {
	service *services.AuthService
}

func NewAuthHandler(service *services.AuthService) *AuthHandler {
	return &AuthHandler{service: service}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req dto.RegisterRequest
	if err := decodeJSON(r, &req); err != nil {
		apperror.WriteError(w, err)
		return
	}
	if err := req.Validate(); err != nil {
		apperror.WriteError(w, apperror.Validation(err.Error()))
		return
	}

	resp, err := h.service.Register(r.Context(), req)
	if err != nil {
		apperror.WriteError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, resp)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest
	if err := decodeJSON(r, &req); err != nil {
		apperror.WriteError(w, err)
		return
	}
	if err := req.Validate(); err != nil {
		apperror.WriteError(w, apperror.Validation(err.Error()))
		return
	}

	resp, err := h.service.Login(r.Context(), req)
	if err != nil {
		apperror.WriteError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, resp)
}
