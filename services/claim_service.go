package services

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"insurance-claims-api/apperror"
	"insurance-claims-api/dto"
	"insurance-claims-api/models"
	"insurance-claims-api/repository"
)

var allowedClaimTransitions = map[models.ClaimStatus][]models.ClaimStatus{
	models.ClaimStatusSubmitted:   {models.ClaimStatusUnderReview},
	models.ClaimStatusUnderReview: {models.ClaimStatusApproved, models.ClaimStatusRejected},
	models.ClaimStatusApproved:    {models.ClaimStatusPaid},
	models.ClaimStatusRejected:    {},
	models.ClaimStatusPaid:        {},
}

// CanTransitionClaimStatus проверяет, разрешён ли переход статуса заявки
func CanTransitionClaimStatus(from, to models.ClaimStatus) bool {
	return slices.Contains(allowedClaimTransitions[from], to)
}

// ClaimService содержит бизнес-логику урегулирования страховых случаев
type ClaimService struct {
	claimRepo   repository.ClaimRepository
	policyRepo  repository.PolicyRepository
	calculators map[models.PolicyType]PayoutCalculator
	now         func() time.Time
}

// NewClaimService создаёт ClaimService со стандартными стратегиями расчёта выплат
func NewClaimService(
	claimRepo repository.ClaimRepository,
	policyRepo repository.PolicyRepository,
) *ClaimService {
	return NewClaimServiceWithCalculators(claimRepo, policyRepo, DefaultPayoutCalculators())
}

// NewClaimServiceWithCalculators создаёт ClaimService с переданными стратегиями расчёта
func NewClaimServiceWithCalculators(
	claimRepo repository.ClaimRepository,
	policyRepo repository.PolicyRepository,
	calculators map[models.PolicyType]PayoutCalculator,
) *ClaimService {
	calcs := DefaultPayoutCalculators()
	if calculators != nil {
		calcs = make(map[models.PolicyType]PayoutCalculator, len(calculators))
		maps.Copy(calcs, calculators)
	}
	return &ClaimService{
		claimRepo:   claimRepo,
		policyRepo:  policyRepo,
		calculators: calcs,
		now:         time.Now,
	}
}

func (s *ClaimService) Create(ctx context.Context, req dto.CreateClaimRequest) (models.Claim, error) {
	if err := req.Validate(); err != nil {
		return models.Claim{}, apperror.InvalidInput(err.Error())
	}

	incidentDate, err := req.ParseIncidentDate()
	if err != nil {
		return models.Claim{}, apperror.InvalidInput(err.Error())
	}

	policy, err := s.policyRepo.GetByID(ctx, req.PolicyID)
	if err != nil {
		return models.Claim{}, err
	}
	if auth, ok := models.AuthFromContext(ctx); ok && auth.Role == models.RoleClient && policy.UserID != auth.UserID {
		return models.Claim{}, apperror.Forbidden("нельзя подать заявку по чужому полису")
	}
	if policy.Status != models.PolicyStatusActive {
		return models.Claim{}, apperror.Conflict("подача заявки возможна только по активному полису")
	}

	incident := dateOnly(incidentDate)
	if incident.After(dateOnly(s.now())) {
		return models.Claim{}, apperror.InvalidInput("дата страхового случая не может быть в будущем")
	}
	if incident.Before(dateOnly(policy.ValidFrom)) || incident.After(dateOnly(policy.ValidTo)) {
		return models.Claim{}, apperror.InvalidInput("дата страхового случая не входит в срок действия полиса")
	}

	claim := models.Claim{
		PolicyID:      req.PolicyID,
		IncidentDate:  incident,
		Description:   strings.TrimSpace(req.Description),
		ClaimedAmount: req.ClaimedAmount,
		Status:        models.ClaimStatusSubmitted,
	}

	return s.claimRepo.Create(ctx, claim)
}

func (s *ClaimService) GetByID(ctx context.Context, id int64) (models.Claim, error) {
	if id <= 0 {
		return models.Claim{}, apperror.InvalidInput("некорректный id заявки")
	}
	claim, err := s.claimRepo.GetByID(ctx, id)
	if err != nil {
		return models.Claim{}, err
	}
	if auth, ok := models.AuthFromContext(ctx); ok && auth.Role == models.RoleClient {
		policy, err := s.policyRepo.GetByID(ctx, claim.PolicyID)
		if err != nil {
			return models.Claim{}, err
		}
		if policy.UserID != auth.UserID {
			return models.Claim{}, apperror.Forbidden("доступ к чужой заявке запрещён")
		}
	}
	return claim, nil
}

func (s *ClaimService) List(ctx context.Context, filter repository.ClaimFilter) ([]models.Claim, error) {
	if filter.Status != nil && !filter.Status.IsValid() {
		return nil, apperror.InvalidInput("недопустимый статус заявки")
	}
	if auth, ok := models.AuthFromContext(ctx); ok && auth.Role == models.RoleClient {
		if filter.UserID != nil && *filter.UserID != auth.UserID {
			return nil, apperror.Forbidden("доступ к чужим заявкам запрещён")
		}
		if filter.PolicyID != nil {
			policy, err := s.policyRepo.GetByID(ctx, *filter.PolicyID)
			if err != nil {
				return nil, err
			}
			if policy.UserID != auth.UserID {
				return nil, apperror.Forbidden("доступ к чужому полису запрещён")
			}
		}
		uid := auth.UserID
		filter.UserID = &uid
	}
	return s.claimRepo.List(ctx, filter)
}

// UpdateStatus проверяет допустимость перехода статуса и при одобрении рассчитывает
// или валидирует сумму выплаты через стратегию для типа полиса
func (s *ClaimService) UpdateStatus(ctx context.Context, id int64, req dto.UpdateClaimStatusRequest) (models.Claim, error) {
	if auth, ok := models.AuthFromContext(ctx); ok && auth.Role != models.RoleAdjuster {
		return models.Claim{}, apperror.Forbidden("смена статуса заявки доступна только роли adjuster")
	}
	if id <= 0 {
		return models.Claim{}, apperror.InvalidInput("некорректный id заявки")
	}
	if err := req.Validate(); err != nil {
		return models.Claim{}, apperror.InvalidInput(err.Error())
	}

	current, err := s.claimRepo.GetByID(ctx, id)
	if err != nil {
		return models.Claim{}, err
	}

	target := models.ClaimStatus(strings.TrimSpace(req.Status))
	if !CanTransitionClaimStatus(current.Status, target) {
		return models.Claim{}, apperror.Conflict(
			fmt.Sprintf("недопустимый переход статуса заявки: %s -> %s", current.Status, target),
		)
	}

	var approvedAmount *float64

	switch target {
	case models.ClaimStatusApproved:
		policy, err := s.policyRepo.GetByID(ctx, current.PolicyID)
		if err != nil {
			return models.Claim{}, err
		}

		if req.ApprovedAmount == nil {
			calculated, err := s.CalculatePayout(policy, current.ClaimedAmount)
			if err != nil {
				return models.Claim{}, err
			}
			if calculated <= 0 {
				return models.Claim{}, apperror.Conflict("расчётная выплата по условиям полиса равна 0, заявку можно только отклонить")
			}
			approvedAmount = &calculated
		} else {
			amount := *req.ApprovedAmount
			if amount > current.ClaimedAmount {
				return models.Claim{}, apperror.InvalidInput("одобренная сумма не может превышать заявленную")
			}
			if amount > policy.CoverageLimit {
				return models.Claim{}, apperror.InvalidInput("одобренная сумма не может превышать лимит покрытия полиса")
			}
			approvedAmount = &amount
		}
	case models.ClaimStatusPaid:
		if req.ApprovedAmount != nil {
			return models.Claim{}, apperror.InvalidInput("нельзя менять сумму выплаты при переводе в статус paid")
		}
		if current.ApprovedAmount == nil {
			return models.Claim{}, apperror.Conflict("нельзя оплатить заявку без утверждённой суммы")
		}
	case models.ClaimStatusUnderReview, models.ClaimStatusRejected:
		if req.ApprovedAmount != nil {
			return models.Claim{}, apperror.InvalidInput("сумма выплаты указывается только при одобрении заявки")
		}
	}

	return s.claimRepo.UpdateStatus(ctx, id, target, approvedAmount)
}

// CalculatePayout считает сумму выплаты по стратегии, соответствующей типу полиса
func (s *ClaimService) CalculatePayout(policy models.Policy, claimedAmount float64) (float64, error) {
	calc, ok := s.calculators[policy.Type]
	if !ok || calc == nil {
		return 0, apperror.InvalidInput(fmt.Sprintf("неизвестный тип полиса: %s", policy.Type))
	}
	return calc.Calculate(policy, claimedAmount), nil
}

func (s *ClaimService) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return apperror.InvalidInput("некорректный id заявки")
	}
	if auth, ok := models.AuthFromContext(ctx); ok && auth.Role == models.RoleClient {
		claim, err := s.claimRepo.GetByID(ctx, id)
		if err != nil {
			return err
		}
		policy, err := s.policyRepo.GetByID(ctx, claim.PolicyID)
		if err != nil {
			return err
		}
		if policy.UserID != auth.UserID {
			return apperror.Forbidden("удаление чужой заявки запрещено")
		}
		if claim.Status != models.ClaimStatusSubmitted {
			return apperror.Conflict("клиент может удалить только заявку в статусе submitted")
		}
	}
	return s.claimRepo.Delete(ctx, id)
}

func dateOnly(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
