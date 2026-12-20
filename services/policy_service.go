package services

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"insurance-claims-api/apperror"
	"insurance-claims-api/dto"
	"insurance-claims-api/models"
	"insurance-claims-api/repository"
)

var allowedPolicyTransitions = map[models.PolicyStatus][]models.PolicyStatus{
	models.PolicyStatusActive:    {models.PolicyStatusExpired, models.PolicyStatusCancelled},
	models.PolicyStatusExpired:   {},
	models.PolicyStatusCancelled: {},
}

// CanTransitionPolicyStatus проверяет, разрешён ли переход статуса полиса
func CanTransitionPolicyStatus(from, to models.PolicyStatus) bool {
	return slices.Contains(allowedPolicyTransitions[from], to)
}

// PolicyService содержит бизнес-логику работы со страховыми полисами
type PolicyService struct {
	policyRepo repository.PolicyRepository
	userRepo   repository.UserRepository
}

// NewPolicyService создаёт PolicyService с зависимостями через интерфейсы репозиториев
func NewPolicyService(
	policyRepo repository.PolicyRepository,
	userRepo repository.UserRepository,
) *PolicyService {
	return &PolicyService{
		policyRepo: policyRepo,
		userRepo:   userRepo,
	}
}

func (s *PolicyService) Create(ctx context.Context, userID int64, req dto.CreatePolicyRequest) (models.Policy, error) {
	if err := req.Validate(); err != nil {
		return models.Policy{}, apperror.InvalidInput(err.Error())
	}

	ownerID := userID
	if auth, ok := models.AuthFromContext(ctx); ok {
		if auth.Role == models.RoleClient {
			if req.UserID > 0 && req.UserID != auth.UserID {
				return models.Policy{}, apperror.Forbidden("клиент не может создавать полис для другого пользователя")
			}
			ownerID = auth.UserID
		} else if ownerID <= 0 {
			if req.UserID > 0 {
				ownerID = req.UserID
			} else {
				ownerID = auth.UserID
			}
		}
	} else if ownerID <= 0 {
		ownerID = req.UserID
	}
	if ownerID <= 0 {
		return models.Policy{}, apperror.InvalidInput("userId должен быть больше 0")
	}

	if _, err := s.userRepo.GetByID(ctx, ownerID); err != nil {
		return models.Policy{}, err
	}

	validFrom, validTo, err := req.ParseDates()
	if err != nil {
		return models.Policy{}, apperror.InvalidInput(err.Error())
	}

	status := models.PolicyStatus(strings.TrimSpace(req.Status))
	if status == "" {
		status = models.PolicyStatusActive
	}

	policy := models.Policy{
		UserID:        ownerID,
		PolicyNumber:  strings.TrimSpace(req.PolicyNumber),
		Type:          models.PolicyType(strings.TrimSpace(req.Type)),
		CoverageLimit: req.CoverageLimit,
		Deductible:    req.Deductible,
		ValidFrom:     validFrom,
		ValidTo:       validTo,
		Status:        status,
	}

	return s.policyRepo.Create(ctx, policy)
}

func (s *PolicyService) GetByID(ctx context.Context, id int64) (models.Policy, error) {
	if id <= 0 {
		return models.Policy{}, apperror.InvalidInput("некорректный id полиса")
	}
	policy, err := s.policyRepo.GetByID(ctx, id)
	if err != nil {
		return models.Policy{}, err
	}
	if auth, ok := models.AuthFromContext(ctx); ok && auth.Role == models.RoleClient && policy.UserID != auth.UserID {
		return models.Policy{}, apperror.Forbidden("доступ к чужому полису запрещён")
	}
	return policy, nil
}

func (s *PolicyService) GetByNumber(ctx context.Context, policyNumber string) (models.Policy, error) {
	trimmed := strings.TrimSpace(policyNumber)
	if trimmed == "" {
		return models.Policy{}, apperror.InvalidInput("номер полиса обязателен")
	}
	policy, err := s.policyRepo.GetByNumber(ctx, trimmed)
	if err != nil {
		return models.Policy{}, err
	}
	if auth, ok := models.AuthFromContext(ctx); ok && auth.Role == models.RoleClient && policy.UserID != auth.UserID {
		return models.Policy{}, apperror.Forbidden("доступ к чужому полису запрещён")
	}
	return policy, nil
}

func (s *PolicyService) List(ctx context.Context, filter repository.PolicyFilter) ([]models.Policy, error) {
	if filter.Status != nil && !filter.Status.IsValid() {
		return nil, apperror.InvalidInput("недопустимый статус полиса")
	}
	if auth, ok := models.AuthFromContext(ctx); ok && auth.Role == models.RoleClient {
		if filter.UserID != nil && *filter.UserID != auth.UserID {
			return nil, apperror.Forbidden("доступ к чужим полисам запрещён")
		}
		uid := auth.UserID
		filter.UserID = &uid
	}
	return s.policyRepo.List(ctx, filter)
}

func (s *PolicyService) UpdateStatus(ctx context.Context, id int64, req dto.UpdatePolicyStatusRequest) (models.Policy, error) {
	if id <= 0 {
		return models.Policy{}, apperror.InvalidInput("некорректный id полиса")
	}
	if err := req.Validate(); err != nil {
		return models.Policy{}, apperror.InvalidInput(err.Error())
	}

	current, err := s.policyRepo.GetByID(ctx, id)
	if err != nil {
		return models.Policy{}, err
	}
	if auth, ok := models.AuthFromContext(ctx); ok && auth.Role == models.RoleClient && current.UserID != auth.UserID {
		return models.Policy{}, apperror.Forbidden("управление чужим полисом запрещено")
	}

	target := models.PolicyStatus(strings.TrimSpace(req.Status))
	if !CanTransitionPolicyStatus(current.Status, target) {
		return models.Policy{}, apperror.Conflict(
			fmt.Sprintf("недопустимый переход статуса полиса: %s -> %s", current.Status, target),
		)
	}

	return s.policyRepo.UpdateStatus(ctx, id, target)
}

func (s *PolicyService) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return apperror.InvalidInput("некорректный id полиса")
	}
	if auth, ok := models.AuthFromContext(ctx); ok && auth.Role == models.RoleClient {
		current, err := s.policyRepo.GetByID(ctx, id)
		if err != nil {
			return err
		}
		if current.UserID != auth.UserID {
			return apperror.Forbidden("удаление чужого полиса запрещено")
		}
	}
	return s.policyRepo.Delete(ctx, id)
}
