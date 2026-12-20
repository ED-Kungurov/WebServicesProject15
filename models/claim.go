package models

import "time"

// ClaimStatus - на каком этапе сейчас страховой случай
type ClaimStatus string

const (
	ClaimStatusSubmitted   ClaimStatus = "submitted"
	ClaimStatusUnderReview ClaimStatus = "under_review"
	ClaimStatusApproved    ClaimStatus = "approved"
	ClaimStatusRejected    ClaimStatus = "rejected"
	ClaimStatusPaid        ClaimStatus = "paid"
)

func (s ClaimStatus) IsValid() bool {
	switch s {
	case ClaimStatusSubmitted,
		ClaimStatusUnderReview,
		ClaimStatusApproved,
		ClaimStatusRejected,
		ClaimStatusPaid:
		return true
	default:
		return false
	}
}

// Claim - строка из таблицы claims
type Claim struct {
	ID             int64
	PolicyID       int64
	IncidentDate   time.Time
	Description    string
	ClaimedAmount  float64
	ApprovedAmount *float64
	Status         ClaimStatus
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
