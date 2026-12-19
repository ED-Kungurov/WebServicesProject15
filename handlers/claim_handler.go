package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"insurance-claims-api/services"
)

type statusInput struct {
	Status string `json:"status"`
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.Error(w, "Route not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"service": "Insurance Claims API",
		"routes": []string{
			"GET /health",
			"GET /claims",
			"GET /claims/{id}",
			"POST /claims",
			"PATCH /claims/{id}/status",
			"DELETE /claims/{id}",
		},
	})
}

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
	})
}

func GetClaimsHandler(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	list := services.GetAllClaims(status)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(list)
}

func GetClaimByIDHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid claim ID", http.StatusBadRequest)
		return
	}

	claim, found := services.GetClaimByID(id)
	if !found {
		http.Error(w, "Claim not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(claim)
}

func CreateClaimHandler(w http.ResponseWriter, r *http.Request) {
	var input services.Claim
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	created, err := services.CreateClaim(input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(created)
}

func UpdateClaimStatusHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid claim ID", http.StatusBadRequest)
		return
	}

	var body statusInput
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	updated, err := services.UpdateClaimStatus(id, body.Status)
	if err != nil {
		if err.Error() == "not found" {
			http.Error(w, "Claim not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updated)
}

func DeleteClaimHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid claim ID", http.StatusBadRequest)
		return
	}

	if !services.DeleteClaim(id) {
		http.Error(w, "Claim not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
