package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"insurance-claims-api/apperror"
	"insurance-claims-api/models"
)

// PolicyFilter - необязательные фильтры для списка полисов
type PolicyFilter struct {
	UserID *int64
	Status *models.PolicyStatus
}

// PolicyRepository - интерфейс работы с таблицей policies
type PolicyRepository interface {
	Create(ctx context.Context, policy models.Policy) (models.Policy, error)
	GetByID(ctx context.Context, id int64) (models.Policy, error)
	GetByNumber(ctx context.Context, policyNumber string) (models.Policy, error)
	List(ctx context.Context, filter PolicyFilter) ([]models.Policy, error)
	UpdateStatus(ctx context.Context, id int64, status models.PolicyStatus) (models.Policy, error)
	Delete(ctx context.Context, id int64) error
}

// PostgresPolicyRepository - реализация PolicyRepository через database/sql
type PostgresPolicyRepository struct {
	db *sql.DB
}

// NewPostgresPolicyRepository создаёт репозиторий полисов для Postgres
func NewPostgresPolicyRepository(db *sql.DB) *PostgresPolicyRepository {
	return &PostgresPolicyRepository{db: db}
}

func (r *PostgresPolicyRepository) Create(ctx context.Context, policy models.Policy) (models.Policy, error) {
	status := policy.Status
	if status == "" {
		status = models.PolicyStatusActive
	}

	const query = `
		INSERT INTO policies (user_id, policy_number, type, coverage_limit, deductible, valid_from, valid_to, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, user_id, policy_number, type, coverage_limit, deductible, valid_from, valid_to, status`

	created, err := scanPolicy(r.db.QueryRowContext(
		ctx,
		query,
		policy.UserID,
		policy.PolicyNumber,
		policy.Type,
		policy.CoverageLimit,
		policy.Deductible,
		policy.ValidFrom,
		policy.ValidTo,
		status,
	))
	if err != nil {
		return models.Policy{}, mapQueryError(
			err,
			"create policy",
			"полис не найден",
			"полис с таким номером уже существует",
			"указанный пользователь не существует",
		)
	}
	return created, nil
}

func (r *PostgresPolicyRepository) GetByID(ctx context.Context, id int64) (models.Policy, error) {
	const query = `
		SELECT id, user_id, policy_number, type, coverage_limit, deductible, valid_from, valid_to, status
		FROM policies
		WHERE id = $1`

	policy, err := scanPolicy(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		return models.Policy{}, mapQueryError(err, "get policy by id", "полис не найден", "", "")
	}
	return policy, nil
}

func (r *PostgresPolicyRepository) GetByNumber(ctx context.Context, policyNumber string) (models.Policy, error) {
	const query = `
		SELECT id, user_id, policy_number, type, coverage_limit, deductible, valid_from, valid_to, status
		FROM policies
		WHERE policy_number = $1`

	policy, err := scanPolicy(r.db.QueryRowContext(ctx, query, policyNumber))
	if err != nil {
		return models.Policy{}, mapQueryError(err, "get policy by number", "полис не найден", "", "")
	}
	return policy, nil
}

func (r *PostgresPolicyRepository) List(ctx context.Context, filter PolicyFilter) ([]models.Policy, error) {
	var b strings.Builder
	b.WriteString(`
		SELECT id, user_id, policy_number, type, coverage_limit, deductible, valid_from, valid_to, status
		FROM policies`)

	conditions := make([]string, 0, 2)
	args := make([]any, 0, 2)

	if filter.UserID != nil {
		args = append(args, *filter.UserID)
		conditions = append(conditions, fmt.Sprintf("user_id = $%d", len(args)))
	}
	if filter.Status != nil {
		args = append(args, *filter.Status)
		conditions = append(conditions, fmt.Sprintf("status = $%d", len(args)))
	}
	if len(conditions) > 0 {
		b.WriteString(" WHERE ")
		b.WriteString(strings.Join(conditions, " AND "))
	}
	b.WriteString(" ORDER BY id")

	rows, err := r.db.QueryContext(ctx, b.String(), args...)
	if err != nil {
		return nil, mapPgError(err, "list policies", "", "", false)
	}
	defer rows.Close()

	policies := make([]models.Policy, 0)
	for rows.Next() {
		policy, err := scanPolicy(rows)
		if err != nil {
			return nil, fmt.Errorf("scan policy: %w", err)
		}
		policies = append(policies, policy)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate policies: %w", err)
	}
	return policies, nil
}

func (r *PostgresPolicyRepository) UpdateStatus(ctx context.Context, id int64, status models.PolicyStatus) (models.Policy, error) {
	const query = `
		UPDATE policies
		SET status = $1
		WHERE id = $2
		RETURNING id, user_id, policy_number, type, coverage_limit, deductible, valid_from, valid_to, status`

	updated, err := scanPolicy(r.db.QueryRowContext(ctx, query, status, id))
	if err != nil {
		return models.Policy{}, mapQueryError(err, "update policy status", "полис не найден", "", "")
	}
	return updated, nil
}

func (r *PostgresPolicyRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM policies WHERE id = $1`

	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return mapDeleteError(err, "delete policy", "невозможно удалить полис: к нему привязаны заявки")
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete policy rows affected: %w", err)
	}
	if affected == 0 {
		return apperror.NotFound("полис не найден")
	}
	return nil
}

func scanPolicy(scanner rowScanner) (models.Policy, error) {
	var policy models.Policy
	var pType string
	var status string

	err := scanner.Scan(
		&policy.ID,
		&policy.UserID,
		&policy.PolicyNumber,
		&pType,
		&policy.CoverageLimit,
		&policy.Deductible,
		&policy.ValidFrom,
		&policy.ValidTo,
		&status,
	)
	if err != nil {
		return models.Policy{}, err
	}
	policy.Type = models.PolicyType(pType)
	policy.Status = models.PolicyStatus(status)
	return policy, nil
}
