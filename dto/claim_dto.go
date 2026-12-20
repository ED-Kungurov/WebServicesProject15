package dto

import (
	"strings"
	"time"

	"insurance-claims-api/models"
)

// CreateClaimRequest содержит данные для подачи нового страхового случая
type CreateClaimRequest struct {
	PolicyID      int64   `json:"policyId"`
	IncidentDate  string  `json:"incidentDate"`
	Description   string  `json:"description"`
	ClaimedAmount float64 `json:"claimedAmount"`
}

func (r CreateClaimRequest) Validate() error {
	errs := make(ValidationErrors)

	if r.PolicyID <= 0 {
		errs["policyId"] = "must be greater than 0"
	}
	if _, msg := parseDate(r.IncidentDate); msg != "" {
		errs["incidentDate"] = msg
	}
	if strings.TrimSpace(r.Description) == "" {
		errs["description"] = "is required"
	}
	if msg := validateAmount(r.ClaimedAmount, false); msg != "" {
		errs["claimedAmount"] = msg
	}

	return errs.result()
}

// ParseIncidentDate разбирает IncidentDate в формате YYYY-MM-DD
func (r CreateClaimRequest) ParseIncidentDate() (time.Time, error) {
	parsed, msg := parseDate(r.IncidentDate)
	if msg != "" {
		return time.Time{}, ValidationErrors{"incidentDate": msg}
	}
	return parsed, nil
}

// UpdateClaimStatusRequest содержит данные для смены статуса заявки и суммы выплаты
type UpdateClaimStatusRequest struct {
	Status         string   `json:"status"`
	ApprovedAmount *float64 `json:"approvedAmount,omitempty"`
}

func (r UpdateClaimStatusRequest) Validate() error {
	errs := make(ValidationErrors)

	status := strings.TrimSpace(r.Status)
	if status == "" {
		errs["status"] = "is required"
	} else if !models.ClaimStatus(status).IsValid() {
		errs["status"] = "must be one of: submitted, under_review, approved, rejected, paid"
	}

	if r.ApprovedAmount != nil {
		if msg := validateAmount(*r.ApprovedAmount, false); msg != "" {
			errs["approvedAmount"] = msg
		}
	}

	return errs.result()
}

// ClaimResponse — публичное представление models.Claim
type ClaimResponse struct {
	ID             int64     `json:"id"`
	PolicyID       int64     `json:"policyId"`
	IncidentDate   string    `json:"incidentDate"`
	Description    string    `json:"description"`
	ClaimedAmount  float64   `json:"claimedAmount"`
	ApprovedAmount *float64  `json:"approvedAmount"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

func NewClaimResponse(c models.Claim) ClaimResponse {
	var approved *float64
	if c.ApprovedAmount != nil {
		val := *c.ApprovedAmount
		approved = &val
	}
	return ClaimResponse{
		ID:             c.ID,
		PolicyID:       c.PolicyID,
		IncidentDate:   c.IncidentDate.Format(DateLayout),
		Description:    c.Description,
		ClaimedAmount:  c.ClaimedAmount,
		ApprovedAmount: approved,
		Status:         string(c.Status),
		CreatedAt:      c.CreatedAt,
		UpdatedAt:      c.UpdatedAt,
	}
}

func NewClaimResponses(list []models.Claim) []ClaimResponse {
	res := make([]ClaimResponse, 0, len(list))
	for _, c := range list {
		res = append(res, NewClaimResponse(c))
	}
	return res
}
