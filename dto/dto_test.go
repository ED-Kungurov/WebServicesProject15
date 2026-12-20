package dto

import (
	"encoding/json"
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"insurance-claims-api/models"
)

func TestRegisterRequestValidate(t *testing.T) {
	valid := RegisterRequest{
		Email:    "client@example.com",
		Password: "secretPassword123",
		Role:     "client",
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("expected valid register request, got %v", err)
	}

	invalid := RegisterRequest{
		Email:    "Alice <alice@example.com>",
		Password: "short",
		Role:     "admin",
	}
	err := invalid.Validate()
	var vErr ValidationErrors
	if !errors.As(err, &vErr) {
		t.Fatalf("expected ValidationErrors, got %T: %v", err, err)
	}
	for _, field := range []string{"email", "password", "role"} {
		if _, ok := vErr[field]; !ok {
			t.Errorf("expected error for field %q, got %v", field, vErr)
		}
	}

	tooLong := RegisterRequest{
		Email:    "client@example.com",
		Password: strings.Repeat("a", 73),
	}
	if err := tooLong.Validate(); err == nil {
		t.Fatal("expected error for >72-byte password, got nil")
	}
}

func TestLoginRequestValidate(t *testing.T) {
	if err := (LoginRequest{Email: "user@example.com", Password: "x"}).Validate(); err != nil {
		t.Fatalf("expected valid login request, got %v", err)
	}
	if err := (LoginRequest{Email: "bad", Password: ""}).Validate(); err == nil {
		t.Fatal("expected error for invalid login request, got nil")
	}
}

func TestCreatePolicyRequestValidate(t *testing.T) {
	valid := CreatePolicyRequest{
		PolicyNumber:  "POL-2026-001",
		Type:          "auto",
		CoverageLimit: 500000.50,
		Deductible:    0,
		ValidFrom:     "2026-01-01",
		ValidTo:       "2026-01-01",
		Status:        "active",
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("expected valid policy request, got %v", err)
	}
	if _, _, err := valid.ParseDates(); err != nil {
		t.Fatalf("expected valid policy dates, got %v", err)
	}

	invalid := CreatePolicyRequest{
		UserID:        -1,
		PolicyNumber:  " ",
		Type:          "travel",
		CoverageLimit: 100.123,
		Deductible:    200,
		ValidFrom:     "2026-12-31",
		ValidTo:       "2026-01-01",
		Status:        "unknown",
	}
	err := invalid.Validate()
	var vErr ValidationErrors
	if !errors.As(err, &vErr) {
		t.Fatalf("expected ValidationErrors, got %T: %v", err, err)
	}
	for _, field := range []string{"userId", "policyNumber", "type", "coverageLimit", "validTo", "status"} {
		if _, ok := vErr[field]; !ok {
			t.Errorf("expected error for field %q, got %v", field, vErr)
		}
	}

	deductibleExceeds := valid
	deductibleExceeds.Deductible = 600000
	if err := deductibleExceeds.Validate(); err == nil {
		t.Fatal("expected error when deductible exceeds coverageLimit")
	}
}

func TestCreateAndUpdateClaimRequestValidate(t *testing.T) {
	validCreate := CreateClaimRequest{
		PolicyID:      1,
		IncidentDate:  "2026-06-15",
		Description:   "Повреждение бампера при ДТП",
		ClaimedAmount: 150000.25,
	}
	if err := validCreate.Validate(); err != nil {
		t.Fatalf("expected valid claim request, got %v", err)
	}
	if _, err := validCreate.ParseIncidentDate(); err != nil {
		t.Fatalf("expected valid incident date, got %v", err)
	}

	invalidCreate := CreateClaimRequest{
		PolicyID:      0,
		IncidentDate:  "15-06-2026",
		Description:   "",
		ClaimedAmount: math.NaN(),
	}
	err := invalidCreate.Validate()
	var vErr ValidationErrors
	if !errors.As(err, &vErr) {
		t.Fatalf("expected ValidationErrors, got %T: %v", err, err)
	}
	for _, field := range []string{"policyId", "incidentDate", "description", "claimedAmount"} {
		if _, ok := vErr[field]; !ok {
			t.Errorf("expected error for field %q, got %v", field, vErr)
		}
	}

	zero := 0.0
	invalidUpdate := UpdateClaimStatusRequest{
		Status:         "invalid",
		ApprovedAmount: &zero,
	}
	if err := invalidUpdate.Validate(); err == nil {
		t.Fatal("expected error for invalid claim status update")
	}

	approved := 120000.0
	validUpdate := UpdateClaimStatusRequest{
		Status:         "approved",
		ApprovedAmount: &approved,
	}
	if err := validUpdate.Validate(); err != nil {
		t.Fatalf("expected valid claim status update, got %v", err)
	}
}

func TestResponseMappersAndJSON(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)

	userResp := NewUserResponse(models.User{
		ID:           1,
		Email:        "client@example.com",
		PasswordHash: "super-secret-hash",
		Role:         models.RoleClient,
		CreatedAt:    now,
	})
	userJSON, err := json.Marshal(userResp)
	if err != nil {
		t.Fatalf("marshal user response: %v", err)
	}
	if strings.Contains(string(userJSON), "super-secret-hash") || strings.Contains(string(userJSON), "password") {
		t.Fatalf("user response leaked password field: %s", string(userJSON))
	}

	policyResp := NewPolicyResponse(models.Policy{
		ID:            2,
		UserID:        1,
		PolicyNumber:  "POL-2026-002",
		Type:          models.PolicyTypeHealth,
		CoverageLimit: 300000,
		Deductible:    5000,
		ValidFrom:     time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		ValidTo:       time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC),
		Status:        models.PolicyStatusActive,
	})
	if policyResp.ValidFrom != "2026-01-01" || policyResp.ValidTo != "2026-12-31" {
		t.Fatalf("unexpected policy date formatting: %+v", policyResp)
	}

	if empty := NewPolicyResponses(nil); empty == nil || len(empty) != 0 {
		t.Fatalf("expected non-nil empty policy slice, got %#v", empty)
	}

	approved := 140000.0
	claim := models.Claim{
		ID:             3,
		PolicyID:       2,
		IncidentDate:   time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC),
		Description:    "Test",
		ClaimedAmount:  150000,
		ApprovedAmount: &approved,
		Status:         models.ClaimStatusApproved,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	claimResp := NewClaimResponse(claim)
	approved = 1 
	if claimResp.ApprovedAmount == nil || *claimResp.ApprovedAmount != 140000.0 {
		t.Fatalf("expected isolated copy of ApprovedAmount, got %v", claimResp.ApprovedAmount)
	}
	if claimResp.IncidentDate != "2026-06-15" {
		t.Fatalf("unexpected claim incident date: %s", claimResp.IncidentDate)
	}

	if empty := NewClaimResponses(nil); empty == nil || len(empty) != 0 {
		t.Fatalf("expected non-nil empty claim slice, got %#v", empty)
	}

	claimNoApproved := NewClaimResponse(models.Claim{
		ID:            4,
		PolicyID:      2,
		IncidentDate:  time.Date(2026, 6, 16, 0, 0, 0, 0, time.UTC),
		Description:   "Pending",
		ClaimedAmount: 5000,
		Status:        models.ClaimStatusSubmitted,
		CreatedAt:     now,
		UpdatedAt:     now,
	})
	rawClaim, err := json.Marshal(claimNoApproved)
	if err != nil {
		t.Fatalf("marshal claim response: %v", err)
	}
	if !strings.Contains(string(rawClaim), `"approvedAmount":null`) {
		t.Fatalf("expected explicit null approvedAmount, got %s", string(rawClaim))
	}
}
