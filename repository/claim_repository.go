package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"insurance-claims-api/apperror"
	"insurance-claims-api/models"
)

// ClaimFilter - необязательные фильтры для списка заявок
type ClaimFilter struct {
	PolicyID *int64
	UserID   *int64
	Status   *models.ClaimStatus
}

// ClaimRepository - интерфейс работы с таблицей claims
type ClaimRepository interface {
	Create(ctx context.Context, claim models.Claim) (models.Claim, error)
	GetByID(ctx context.Context, id int64) (models.Claim, error)
	List(ctx context.Context, filter ClaimFilter) ([]models.Claim, error)
	UpdateStatus(ctx context.Context, id int64, status models.ClaimStatus, approvedAmount *float64) (models.Claim, error)
	Delete(ctx context.Context, id int64) error
}

// PostgresClaimRepository - реализация ClaimRepository через database/sql
type PostgresClaimRepository struct {
	db *sql.DB
}

// NewPostgresClaimRepository создаёт репозиторий заявок для Postgres
func NewPostgresClaimRepository(db *sql.DB) *PostgresClaimRepository {
	return &PostgresClaimRepository{db: db}
}

func (r *PostgresClaimRepository) Create(ctx context.Context, claim models.Claim) (models.Claim, error) {
	status := claim.Status
	if status == "" {
		status = models.ClaimStatusSubmitted
	}

	const query = `
		INSERT INTO claims (policy_id, incident_date, description, claimed_amount, approved_amount, status)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, policy_id, incident_date, description, claimed_amount, approved_amount, status, created_at, updated_at`

	created, err := scanClaim(r.db.QueryRowContext(
		ctx,
		query,
		claim.PolicyID,
		claim.IncidentDate,
		claim.Description,
		claim.ClaimedAmount,
		toNullFloat64(claim.ApprovedAmount),
		status,
	))
	if err != nil {
		return models.Claim{}, mapQueryError(
			err,
			"create claim",
			"заявка не найдена",
			"",
			"указанный полис не существует",
		)
	}
	return created, nil
}

func (r *PostgresClaimRepository) GetByID(ctx context.Context, id int64) (models.Claim, error) {
	const query = `
		SELECT id, policy_id, incident_date, description, claimed_amount, approved_amount, status, created_at, updated_at
		FROM claims
		WHERE id = $1`

	claim, err := scanClaim(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		return models.Claim{}, mapQueryError(err, "get claim by id", "заявка не найдена", "", "")
	}
	return claim, nil
}

func (r *PostgresClaimRepository) List(ctx context.Context, filter ClaimFilter) ([]models.Claim, error) {
	var b strings.Builder
	b.WriteString(`
		SELECT c.id, c.policy_id, c.incident_date, c.description, c.claimed_amount, c.approved_amount, c.status, c.created_at, c.updated_at
		FROM claims c`)

	conditions := make([]string, 0, 3)
	args := make([]any, 0, 3)

	if filter.UserID != nil {
		b.WriteString(" JOIN policies p ON p.id = c.policy_id")
		args = append(args, *filter.UserID)
		conditions = append(conditions, fmt.Sprintf("p.user_id = $%d", len(args)))
	}
	if filter.PolicyID != nil {
		args = append(args, *filter.PolicyID)
		conditions = append(conditions, fmt.Sprintf("c.policy_id = $%d", len(args)))
	}
	if filter.Status != nil {
		args = append(args, *filter.Status)
		conditions = append(conditions, fmt.Sprintf("c.status = $%d", len(args)))
	}
	if len(conditions) > 0 {
		b.WriteString(" WHERE ")
		b.WriteString(strings.Join(conditions, " AND "))
	}
	b.WriteString(" ORDER BY c.id")

	rows, err := r.db.QueryContext(ctx, b.String(), args...)
	if err != nil {
		return nil, mapPgError(err, "list claims", "", "", false)
	}
	defer rows.Close()

	claims := make([]models.Claim, 0)
	for rows.Next() {
		claim, err := scanClaim(rows)
		if err != nil {
			return nil, fmt.Errorf("scan claim: %w", err)
		}
		claims = append(claims, claim)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate claims: %w", err)
	}
	return claims, nil
}

// UpdateStatus меняет статус заявки; если approvedAmount == nil,
// старую одобренную сумму не трогаем (удобно при переходе approved -> paid)
func (r *PostgresClaimRepository) UpdateStatus(ctx context.Context, id int64, status models.ClaimStatus, approvedAmount *float64) (models.Claim, error) {
	const query = `
		UPDATE claims
		SET status = $1,
		    approved_amount = COALESCE($2, approved_amount)
		WHERE id = $3
		RETURNING id, policy_id, incident_date, description, claimed_amount, approved_amount, status, created_at, updated_at`

	updated, err := scanClaim(r.db.QueryRowContext(
		ctx,
		query,
		status,
		toNullFloat64(approvedAmount),
		id,
	))
	if err != nil {
		return models.Claim{}, mapQueryError(err, "update claim status", "заявка не найдена", "", "")
	}
	return updated, nil
}

func (r *PostgresClaimRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM claims WHERE id = $1`

	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return mapDeleteError(err, "delete claim", "невозможно удалить заявку")
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete claim rows affected: %w", err)
	}
	if affected == 0 {
		return apperror.NotFound("заявка не найдена")
	}
	return nil
}

func scanClaim(scanner rowScanner) (models.Claim, error) {
	var claim models.Claim
	var approved sql.NullFloat64
	var status string

	err := scanner.Scan(
		&claim.ID,
		&claim.PolicyID,
		&claim.IncidentDate,
		&claim.Description,
		&claim.ClaimedAmount,
		&approved,
		&status,
		&claim.CreatedAt,
		&claim.UpdatedAt,
	)
	if err != nil {
		return models.Claim{}, err
	}
	claim.ApprovedAmount = fromNullFloat64(approved)
	claim.Status = models.ClaimStatus(status)
	return claim, nil
}
