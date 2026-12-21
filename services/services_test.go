package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"insurance-claims-api/apperror"
	"insurance-claims-api/dto"
	"insurance-claims-api/models"
	"insurance-claims-api/repository"
)

type fakeUserRepo struct {
	users map[int64]models.User
}

func (r *fakeUserRepo) Create(_ context.Context, user models.User) (models.User, error) {
	user.ID = int64(len(r.users) + 1)
	r.users[user.ID] = user
	return user, nil
}

func (r *fakeUserRepo) GetByID(_ context.Context, id int64) (models.User, error) {
	user, ok := r.users[id]
	if !ok {
		return models.User{}, apperror.NotFound("user not found")
	}
	return user, nil
}

func (r *fakeUserRepo) GetByEmail(_ context.Context, email string) (models.User, error) {
	for _, u := range r.users {
		if u.Email == email {
			return u, nil
		}
	}
	return models.User{}, apperror.NotFound("user not found")
}

type fakePolicyRepo struct {
	policies map[int64]models.Policy
	nextID   int64
}

func (r *fakePolicyRepo) Create(_ context.Context, p models.Policy) (models.Policy, error) {
	r.nextID++
	p.ID = r.nextID
	r.policies[p.ID] = p
	return p, nil
}

func (r *fakePolicyRepo) GetByID(_ context.Context, id int64) (models.Policy, error) {
	p, ok := r.policies[id]
	if !ok {
		return models.Policy{}, apperror.NotFound("policy not found")
	}
	return p, nil
}

func (r *fakePolicyRepo) GetByNumber(_ context.Context, number string) (models.Policy, error) {
	for _, p := range r.policies {
		if p.PolicyNumber == number {
			return p, nil
		}
	}
	return models.Policy{}, apperror.NotFound("policy not found")
}

func (r *fakePolicyRepo) List(_ context.Context, filter repository.PolicyFilter) ([]models.Policy, error) {
	res := make([]models.Policy, 0, len(r.policies))
	for _, p := range r.policies {
		if filter.UserID != nil && p.UserID != *filter.UserID {
			continue
		}
		if filter.Status != nil && p.Status != *filter.Status {
			continue
		}
		res = append(res, p)
	}
	return res, nil
}

func (r *fakePolicyRepo) UpdateStatus(_ context.Context, id int64, status models.PolicyStatus) (models.Policy, error) {
	p, ok := r.policies[id]
	if !ok {
		return models.Policy{}, apperror.NotFound("policy not found")
	}
	p.Status = status
	r.policies[id] = p
	return p, nil
}

func (r *fakePolicyRepo) Delete(_ context.Context, id int64) error {
	if _, ok := r.policies[id]; !ok {
		return apperror.NotFound("policy not found")
	}
	delete(r.policies, id)
	return nil
}

type fakeClaimRepo struct {
	claims map[int64]models.Claim
	nextID int64
}

func (r *fakeClaimRepo) Create(_ context.Context, c models.Claim) (models.Claim, error) {
	r.nextID++
	c.ID = r.nextID
	r.claims[c.ID] = c
	return c, nil
}

func (r *fakeClaimRepo) GetByID(_ context.Context, id int64) (models.Claim, error) {
	c, ok := r.claims[id]
	if !ok {
		return models.Claim{}, apperror.NotFound("claim not found")
	}
	return c, nil
}

func (r *fakeClaimRepo) List(_ context.Context, filter repository.ClaimFilter) ([]models.Claim, error) {
	res := make([]models.Claim, 0, len(r.claims))
	for _, c := range r.claims {
		if filter.PolicyID != nil && c.PolicyID != *filter.PolicyID {
			continue
		}
		if filter.Status != nil && c.Status != *filter.Status {
			continue
		}
		res = append(res, c)
	}
	return res, nil
}

func (r *fakeClaimRepo) UpdateStatus(_ context.Context, id int64, status models.ClaimStatus, approvedAmount *float64) (models.Claim, error) {
	c, ok := r.claims[id]
	if !ok {
		return models.Claim{}, apperror.NotFound("claim not found")
	}
	c.Status = status
	if approvedAmount != nil {
		val := *approvedAmount
		c.ApprovedAmount = &val
	}
	r.claims[id] = c
	return c, nil
}

func (r *fakeClaimRepo) Delete(_ context.Context, id int64) error {
	if _, ok := r.claims[id]; !ok {
		return apperror.NotFound("claim not found")
	}
	delete(r.claims, id)
	return nil
}

func TestPayoutCalculators(t *testing.T) {
	tests := []struct {
		name    string
		calc    PayoutCalculator
		policy  models.Policy
		claimed float64
		want    float64
	}{
		{
			name:    "auto ниже франшизы",
			calc:    AutoPayoutCalculator{},
			policy:  models.Policy{Type: models.PolicyTypeAuto, CoverageLimit: 500000, Deductible: 20000},
			claimed: 15000,
			want:    0,
		},
		{
			name:    "auto с вычетом франшизы",
			calc:    AutoPayoutCalculator{},
			policy:  models.Policy{Type: models.PolicyTypeAuto, CoverageLimit: 500000, Deductible: 20000},
			claimed: 150000,
			want:    130000,
		},
		{
			name:    "auto с ограничением по лимиту",
			calc:    AutoPayoutCalculator{},
			policy:  models.Policy{Type: models.PolicyTypeAuto, CoverageLimit: 100000, Deductible: 20000},
			claimed: 250000,
			want:    100000,
		},
		{
			name:    "health 80 процентов после франшизы",
			calc:    NewHealthPayoutCalculator(0.8),
			policy:  models.Policy{Type: models.PolicyTypeHealth, CoverageLimit: 200000, Deductible: 10000},
			claimed: 60000,
			want:    40000,
		},
		{
			name:    "health с ограничением по лимиту",
			calc:    NewHealthPayoutCalculator(0.8),
			policy:  models.Policy{Type: models.PolicyTypeHealth, CoverageLimit: 50000, Deductible: 10000},
			claimed: 150000,
			want:    50000,
		},
		{
			name:    "property равно франшизе - отказ",
			calc:    PropertyPayoutCalculator{},
			policy:  models.Policy{Type: models.PolicyTypeProperty, CoverageLimit: 1000000, Deductible: 30000},
			claimed: 30000,
			want:    0,
		},
		{
			name:    "property выше франшизы - полная сумма в пределах лимита",
			calc:    PropertyPayoutCalculator{},
			policy:  models.Policy{Type: models.PolicyTypeProperty, CoverageLimit: 1000000, Deductible: 30000},
			claimed: 250000,
			want:    250000,
		},
		{
			name:    "property с ограничением по лимиту",
			calc:    PropertyPayoutCalculator{},
			policy:  models.Policy{Type: models.PolicyTypeProperty, CoverageLimit: 200000, Deductible: 30000},
			claimed: 350000,
			want:    200000,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.calc.Calculate(tc.policy, tc.claimed)
			if got != tc.want {
				t.Errorf("Calculate() = %.2f, want %.2f", got, tc.want)
			}
		})
	}
}

func TestPolicyService(t *testing.T) {
	ctx := context.Background()
	userRepo := &fakeUserRepo{users: map[int64]models.User{1: {ID: 1, Email: "a@b.com", Role: models.RoleClient}}}
	policyRepo := &fakePolicyRepo{policies: map[int64]models.Policy{}}
	svc := NewPolicyService(policyRepo, userRepo)

	created, err := svc.Create(ctx, 1, dto.CreatePolicyRequest{
		PolicyNumber:  "POL-2026-001",
		Type:          "auto",
		CoverageLimit: 500000,
		Deductible:    20000,
		ValidFrom:     "2026-01-01",
		ValidTo:       "2026-12-31",
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if created.Status != models.PolicyStatusActive || created.UserID != 1 {
		t.Fatalf("unexpected policy: %+v", created)
	}

	if _, err := svc.Create(ctx, 999, dto.CreatePolicyRequest{
		PolicyNumber:  "POL-2026-002",
		Type:          "auto",
		CoverageLimit: 100000,
		ValidFrom:     "2026-01-01",
		ValidTo:       "2026-12-31",
	}); !errors.Is(err, apperror.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for missing user, got %v", err)
	}

	updated, err := svc.UpdateStatus(ctx, created.ID, dto.UpdatePolicyStatusRequest{Status: "cancelled"})
	if err != nil {
		t.Fatalf("UpdateStatus failed: %v", err)
	}
	if updated.Status != models.PolicyStatusCancelled {
		t.Fatalf("unexpected status: %s", updated.Status)
	}

	if _, err := svc.UpdateStatus(ctx, created.ID, dto.UpdatePolicyStatusRequest{Status: "active"}); !errors.Is(err, apperror.ErrConflict) {
		t.Fatalf("expected ErrConflict for cancelled -> active, got %v", err)
	}
}

func TestClaimServiceLifecycleAndStrategy(t *testing.T) {
	ctx := context.Background()
	policyRepo := &fakePolicyRepo{
		policies: map[int64]models.Policy{
			1: {
				ID:            1,
				UserID:        1,
				PolicyNumber:  "POL-AUTO-1",
				Type:          models.PolicyTypeAuto,
				CoverageLimit: 300000,
				Deductible:    20000,
				ValidFrom:     time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
				ValidTo:       time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC),
				Status:        models.PolicyStatusActive,
			},
			2: {
				ID:            2,
				UserID:        1,
				PolicyNumber:  "POL-EXP-2",
				Type:          models.PolicyTypeProperty,
				CoverageLimit: 500000,
				Deductible:    10000,
				ValidFrom:     time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
				ValidTo:       time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC),
				Status:        models.PolicyStatusExpired,
			},
		},
		nextID: 2,
	}
	claimRepo := &fakeClaimRepo{claims: map[int64]models.Claim{}}
	svc := NewClaimService(claimRepo, policyRepo)
	svc.now = func() time.Time { return time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC) }

	// Нельзя подать заявку по неактивному полису
	if _, err := svc.Create(ctx, dto.CreateClaimRequest{
		PolicyID:      2,
		IncidentDate:  "2026-06-01",
		Description:   "Залив",
		ClaimedAmount: 50000,
	}); !errors.Is(err, apperror.ErrConflict) {
		t.Fatalf("expected ErrConflict for expired policy, got %v", err)
	}

	// Дата из будущего отклоняется
	if _, err := svc.Create(ctx, dto.CreateClaimRequest{
		PolicyID:      1,
		IncidentDate:  "2026-07-02",
		Description:   "ДТП",
		ClaimedAmount: 100000,
	}); !errors.Is(err, apperror.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for future date, got %v", err)
	}

	// Дата вне срока полиса отклоняется
	if _, err := svc.Create(ctx, dto.CreateClaimRequest{
		PolicyID:      1,
		IncidentDate:  "2025-12-31",
		Description:   "ДТП",
		ClaimedAmount: 100000,
	}); !errors.Is(err, apperror.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for out-of-range date, got %v", err)
	}

	// Создание заявки -> submitted
	claim, err := svc.Create(ctx, dto.CreateClaimRequest{
		PolicyID:      1,
		IncidentDate:  "2026-06-15",
		Description:   "Повреждение бампера",
		ClaimedAmount: 120000,
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if claim.Status != models.ClaimStatusSubmitted {
		t.Fatalf("expected submitted, got %s", claim.Status)
	}

	// Нельзя перепрыгнуть submitted -> approved
	if _, err := svc.UpdateStatus(ctx, claim.ID, dto.UpdateClaimStatusRequest{Status: "approved"}); !errors.Is(err, apperror.ErrConflict) {
		t.Fatalf("expected ErrConflict for submitted -> approved, got %v", err)
	}

	// submitted -> under_review
	claim, err = svc.UpdateStatus(ctx, claim.ID, dto.UpdateClaimStatusRequest{Status: "under_review"})
	if err != nil {
		t.Fatalf("under_review transition failed: %v", err)
	}

	// Ручная сумма выше заявленной отклоняется
	tooHigh := 150000.0
	if _, err := svc.UpdateStatus(ctx, claim.ID, dto.UpdateClaimStatusRequest{
		Status:         "approved",
		ApprovedAmount: &tooHigh,
	}); !errors.Is(err, apperror.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for approved > claimed, got %v", err)
	}

	// Автоматический расчёт по стратегии auto: 120000 - 20000 = 100000
	claim, err = svc.UpdateStatus(ctx, claim.ID, dto.UpdateClaimStatusRequest{Status: "approved"})
	if err != nil {
		t.Fatalf("approved transition failed: %v", err)
	}
	if claim.ApprovedAmount == nil || *claim.ApprovedAmount != 100000 {
		t.Fatalf("expected auto payout 100000, got %v", claim.ApprovedAmount)
	}

	// approved -> paid (сумма сохраняется)
	claim, err = svc.UpdateStatus(ctx, claim.ID, dto.UpdateClaimStatusRequest{Status: "paid"})
	if err != nil {
		t.Fatalf("paid transition failed: %v", err)
	}
	if claim.Status != models.ClaimStatusPaid || claim.ApprovedAmount == nil || *claim.ApprovedAmount != 100000 {
		t.Fatalf("unexpected paid claim: %+v", claim)
	}

	// paid - финальный статус
	if _, err := svc.UpdateStatus(ctx, claim.ID, dto.UpdateClaimStatusRequest{Status: "rejected"}); !errors.Is(err, apperror.ErrConflict) {
		t.Fatalf("expected ErrConflict for paid -> rejected, got %v", err)
	}

	// Если расчётная выплата 0 (ниже франшизы), автоодобрение блокируется
	small, err := svc.Create(ctx, dto.CreateClaimRequest{
		PolicyID:      1,
		IncidentDate:  "2026-06-20",
		Description:   "Царапина",
		ClaimedAmount: 15000,
	})
	if err != nil {
		t.Fatalf("Create small failed: %v", err)
	}
	if _, err := svc.UpdateStatus(ctx, small.ID, dto.UpdateClaimStatusRequest{Status: "under_review"}); err != nil {
		t.Fatalf("under_review small failed: %v", err)
	}
	if _, err := svc.UpdateStatus(ctx, small.ID, dto.UpdateClaimStatusRequest{Status: "approved"}); !errors.Is(err, apperror.ErrConflict) {
		t.Fatalf("expected ErrConflict for zero calculated payout, got %v", err)
	}
	if _, err := svc.UpdateStatus(ctx, small.ID, dto.UpdateClaimStatusRequest{Status: "rejected"}); err != nil {
		t.Fatalf("rejected transition failed: %v", err)
	}
	if _, err := svc.UpdateStatus(ctx, small.ID, dto.UpdateClaimStatusRequest{Status: "paid"}); !errors.Is(err, apperror.ErrConflict) {
		t.Fatalf("expected ErrConflict for rejected -> paid, got %v", err)
	}
}

func TestServicesAdjusterOnlyOperations(t *testing.T) {
	clientCtx := models.WithAuth(context.Background(), 1, models.RoleClient)
	adjusterCtx := models.WithAuth(context.Background(), 2, models.RoleAdjuster)

	userRepo := &fakeUserRepo{users: map[int64]models.User{
		1: {ID: 1, Email: "client@example.com", Role: models.RoleClient},
	}}
	policyRepo := &fakePolicyRepo{
		policies: map[int64]models.Policy{
			1: {
				ID:            1,
				UserID:        1,
				PolicyNumber:  "POL-1",
				Type:          models.PolicyTypeAuto,
				CoverageLimit: 300000,
				Deductible:    20000,
				ValidFrom:     time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
				ValidTo:       time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC),
				Status:        models.PolicyStatusActive,
			},
		},
		nextID: 1,
	}
	claimRepo := &fakeClaimRepo{
		claims: map[int64]models.Claim{
			1: {
				ID:            1,
				PolicyID:      1,
				IncidentDate:  time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC),
				Description:   "ДТП",
				ClaimedAmount: 100000,
				Status:        models.ClaimStatusSubmitted,
			},
		},
		nextID: 1,
	}

	policySvc := NewPolicyService(policyRepo, userRepo)
	claimSvc := NewClaimService(claimRepo, policyRepo)

	if _, err := policySvc.UpdateStatus(clientCtx, 1, dto.UpdatePolicyStatusRequest{Status: "cancelled"}); !errors.Is(err, apperror.ErrForbidden) {
		t.Fatalf("PolicyService.UpdateStatus for client: got %v, want ErrForbidden", err)
	}
	if err := policySvc.Delete(clientCtx, 1); !errors.Is(err, apperror.ErrForbidden) {
		t.Fatalf("PolicyService.Delete for client: got %v, want ErrForbidden", err)
	}
	if _, err := claimSvc.UpdateStatus(clientCtx, 1, dto.UpdateClaimStatusRequest{Status: "under_review"}); !errors.Is(err, apperror.ErrForbidden) {
		t.Fatalf("ClaimService.UpdateStatus for client: got %v, want ErrForbidden", err)
	}
	if err := claimSvc.Delete(clientCtx, 1); !errors.Is(err, apperror.ErrForbidden) {
		t.Fatalf("ClaimService.Delete for client: got %v, want ErrForbidden", err)
	}

	if err := claimSvc.Delete(adjusterCtx, 1); err != nil {
		t.Fatalf("ClaimService.Delete for adjuster failed: %v", err)
	}
	if _, err := policySvc.UpdateStatus(adjusterCtx, 1, dto.UpdatePolicyStatusRequest{Status: "cancelled"}); err != nil {
		t.Fatalf("PolicyService.UpdateStatus for adjuster failed: %v", err)
	}
	if err := policySvc.Delete(adjusterCtx, 1); err != nil {
		t.Fatalf("PolicyService.Delete for adjuster failed: %v", err)
	}
}
