package dto

import (
	"strings"
	"time"

	"insurance-claims-api/models"
)

// CreatePolicyRequest содержит данные для создания страхового полиса
type CreatePolicyRequest struct {
	UserID        int64   `json:"userId,omitempty"`
	PolicyNumber  string  `json:"policyNumber"`
	Type          string  `json:"type"`
	CoverageLimit float64 `json:"coverageLimit"`
	Deductible    float64 `json:"deductible"`
	ValidFrom     string  `json:"validFrom"`
	ValidTo       string  `json:"validTo"`
	Status        string  `json:"status,omitempty"`
}

func (r CreatePolicyRequest) Validate() error {
	errs := make(ValidationErrors)

	if r.UserID < 0 {
		errs["userId"] = "must be greater than 0"
	}
	if strings.TrimSpace(r.PolicyNumber) == "" {
		errs["policyNumber"] = "is required"
	}
	if pType := strings.TrimSpace(r.Type); pType == "" {
		errs["type"] = "is required"
	} else if !models.PolicyType(pType).IsValid() {
		errs["type"] = "must be one of: auto, health, property"
	}

	limitMsg := validateAmount(r.CoverageLimit, false)
	if limitMsg != "" {
		errs["coverageLimit"] = limitMsg
	}
	deductibleMsg := validateAmount(r.Deductible, true)
	if deductibleMsg != "" {
		errs["deductible"] = deductibleMsg
	} else if limitMsg == "" && r.Deductible > r.CoverageLimit {
		errs["deductible"] = "must not exceed coverageLimit"
	}

	fromDate, fromMsg := parseDate(r.ValidFrom)
	if fromMsg != "" {
		errs["validFrom"] = fromMsg
	}
	toDate, toMsg := parseDate(r.ValidTo)
	if toMsg != "" {
		errs["validTo"] = toMsg
	} else if fromMsg == "" && toDate.Before(fromDate) {
		errs["validTo"] = "must not be earlier than validFrom"
	}

	if status := strings.TrimSpace(r.Status); status != "" {
		if !models.PolicyStatus(status).IsValid() {
			errs["status"] = "must be one of: active, expired, cancelled"
		}
	}

	return errs.result()
}

// ParseDates разбирает ValidFrom и ValidTo после валидации
func (r CreatePolicyRequest) ParseDates() (time.Time, time.Time, error) {
	errs := make(ValidationErrors)
	from, fromMsg := parseDate(r.ValidFrom)
	if fromMsg != "" {
		errs["validFrom"] = fromMsg
	}
	to, toMsg := parseDate(r.ValidTo)
	if toMsg != "" {
		errs["validTo"] = toMsg
	} else if fromMsg == "" && to.Before(from) {
		errs["validTo"] = "must not be earlier than validFrom"
	}
	if err := errs.result(); err != nil {
		return time.Time{}, time.Time{}, err
	}
	return from, to, nil
}

// UpdatePolicyStatusRequest содержит данные для смены статуса полиса
type UpdatePolicyStatusRequest struct {
	Status string `json:"status"`
}

func (r UpdatePolicyStatusRequest) Validate() error {
	errs := make(ValidationErrors)

	status := strings.TrimSpace(r.Status)
	if status == "" {
		errs["status"] = "is required"
	} else if !models.PolicyStatus(status).IsValid() {
		errs["status"] = "must be one of: active, expired, cancelled"
	}

	return errs.result()
}

// PolicyResponse - публичное представление models.Policy
type PolicyResponse struct {
	ID            int64   `json:"id"`
	UserID        int64   `json:"userId"`
	PolicyNumber  string  `json:"policyNumber"`
	Type          string  `json:"type"`
	CoverageLimit float64 `json:"coverageLimit"`
	Deductible    float64 `json:"deductible"`
	ValidFrom     string  `json:"validFrom"`
	ValidTo       string  `json:"validTo"`
	Status        string  `json:"status"`
}

func NewPolicyResponse(p models.Policy) PolicyResponse {
	return PolicyResponse{
		ID:            p.ID,
		UserID:        p.UserID,
		PolicyNumber:  p.PolicyNumber,
		Type:          string(p.Type),
		CoverageLimit: p.CoverageLimit,
		Deductible:    p.Deductible,
		ValidFrom:     p.ValidFrom.Format(DateLayout),
		ValidTo:       p.ValidTo.Format(DateLayout),
		Status:        string(p.Status),
	}
}

func NewPolicyResponses(list []models.Policy) []PolicyResponse {
	res := make([]PolicyResponse, 0, len(list))
	for _, p := range list {
		res = append(res, NewPolicyResponse(p))
	}
	return res
}
