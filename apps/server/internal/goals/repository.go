package goals

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
	"koin/server/internal/models"
)

var (
	ErrGoalNotFound       = errors.New("meta de ahorro no encontrada")
	ErrInsufficientFunds  = errors.New("no puedes retirar más del saldo acumulado en esta meta")
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) ListByProfile(ctx context.Context, profileID uuid.UUID) ([]models.SavingsGoal, error) {
	query := `
		SELECT
			g.id, g.profile_id, g.account_id, a.name, g.name,
			g.target_amount, g.current_amount, g.currency,
			TO_CHAR(g.target_date, 'YYYY-MM-DD'),
			g.icon, g.color, g.status, g.notes, g.created_at, g.updated_at
		FROM koin_finance.savings_goals g
		LEFT JOIN koin_finance.accounts a ON a.id = g.account_id
		WHERE g.profile_id = $1
		ORDER BY
			CASE WHEN g.status = 'active' THEN 0 WHEN g.status = 'completed' THEN 1 ELSE 2 END,
			g.created_at DESC
	`
	rows, err := r.pool.Query(ctx, query, profileID)
	if err != nil {
		return nil, fmt.Errorf("error querying savings goals: %w", err)
	}
	defer rows.Close()

	goals := make([]models.SavingsGoal, 0)
	for rows.Next() {
		var g models.SavingsGoal
		if err := rows.Scan(
			&g.ID, &g.ProfileID, &g.AccountID, &g.AccountName, &g.Name,
			&g.TargetAmount, &g.CurrentAmount, &g.Currency,
			&g.TargetDate,
			&g.Icon, &g.Color, &g.Status, &g.Notes, &g.CreatedAt, &g.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("error scanning savings goal: %w", err)
		}
		goals = append(goals, g)
	}
	return goals, nil
}

func (r *Repository) GetByID(ctx context.Context, id, profileID uuid.UUID) (*models.SavingsGoal, error) {
	query := `
		SELECT
			g.id, g.profile_id, g.account_id, a.name, g.name,
			g.target_amount, g.current_amount, g.currency,
			TO_CHAR(g.target_date, 'YYYY-MM-DD'),
			g.icon, g.color, g.status, g.notes, g.created_at, g.updated_at
		FROM koin_finance.savings_goals g
		LEFT JOIN koin_finance.accounts a ON a.id = g.account_id
		WHERE g.id = $1 AND g.profile_id = $2
	`
	var g models.SavingsGoal
	err := r.pool.QueryRow(ctx, query, id, profileID).Scan(
		&g.ID, &g.ProfileID, &g.AccountID, &g.AccountName, &g.Name,
		&g.TargetAmount, &g.CurrentAmount, &g.Currency,
		&g.TargetDate,
		&g.Icon, &g.Color, &g.Status, &g.Notes, &g.CreatedAt, &g.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrGoalNotFound
		}
		return nil, fmt.Errorf("error getting savings goal: %w", err)
	}
	return &g, nil
}

func (r *Repository) Create(ctx context.Context, profileID uuid.UUID, req models.CreateSavingsGoalRequest, targetDate *time.Time) (*models.SavingsGoal, error) {
	initial := decimal.Zero
	if req.InitialAmount != nil && req.InitialAmount.GreaterThan(decimal.Zero) {
		initial = *req.InitialAmount
	}

	status := "active"
	if initial.GreaterThanOrEqual(req.TargetAmount) {
		status = "completed"
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var goalID uuid.UUID
	err = tx.QueryRow(ctx, `
		INSERT INTO koin_finance.savings_goals (
			profile_id, account_id, name, target_amount, current_amount,
			currency, target_date, icon, color, status, notes, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, NOW(), NOW())
		RETURNING id
	`, profileID, req.AccountID, req.Name, req.TargetAmount, initial, req.Currency, targetDate, req.Icon, req.Color, status, req.Notes).Scan(&goalID)
	if err != nil {
		return nil, fmt.Errorf("error creating savings goal: %w", err)
	}

	if initial.GreaterThan(decimal.Zero) {
		note := "Aporte inicial"
		_, err = tx.Exec(ctx, `
			INSERT INTO koin_finance.savings_goal_contributions (goal_id, profile_id, amount, type, note, created_at)
			VALUES ($1, $2, $3, 'deposit', $4, NOW())
		`, goalID, profileID, initial, note)
		if err != nil {
			return nil, fmt.Errorf("error recording initial contribution: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return r.GetByID(ctx, goalID, profileID)
}

func (r *Repository) Update(ctx context.Context, id, profileID uuid.UUID, req models.UpdateSavingsGoalRequest, targetDate *time.Time, clearDate bool) (*models.SavingsGoal, error) {
	current, err := r.GetByID(ctx, id, profileID)
	if err != nil {
		return nil, err
	}

	name := current.Name
	if req.Name != nil {
		name = *req.Name
	}
	accountID := current.AccountID
	if req.AccountID != nil {
		accountID = req.AccountID
	}
	targetAmount := current.TargetAmount
	if req.TargetAmount != nil {
		targetAmount = *req.TargetAmount
	}
	currency := current.Currency
	if req.Currency != nil {
		currency = *req.Currency
	}
	icon := current.Icon
	if req.Icon != nil {
		icon = *req.Icon
	}
	color := current.Color
	if req.Color != nil {
		color = *req.Color
	}
	notes := current.Notes
	if req.Notes != nil {
		notes = req.Notes
	}
	status := current.Status
	if req.Status != nil {
		status = *req.Status
	} else if current.CurrentAmount.GreaterThanOrEqual(targetAmount) {
		status = "completed"
	} else if status == "completed" {
		status = "active"
	}

	var query string
	var args []any
	if clearDate {
		query = `
			UPDATE koin_finance.savings_goals
			SET name = $1, account_id = $2, target_amount = $3, currency = $4,
			    target_date = NULL, icon = $5, color = $6, status = $7, notes = $8, updated_at = NOW()
			WHERE id = $9 AND profile_id = $10
		`
		args = []any{name, accountID, targetAmount, currency, icon, color, status, notes, id, profileID}
	} else if targetDate != nil {
		query = `
			UPDATE koin_finance.savings_goals
			SET name = $1, account_id = $2, target_amount = $3, currency = $4,
			    target_date = $5, icon = $6, color = $7, status = $8, notes = $9, updated_at = NOW()
			WHERE id = $10 AND profile_id = $11
		`
		args = []any{name, accountID, targetAmount, currency, *targetDate, icon, color, status, notes, id, profileID}
	} else {
		query = `
			UPDATE koin_finance.savings_goals
			SET name = $1, account_id = $2, target_amount = $3, currency = $4,
			    icon = $5, color = $6, status = $7, notes = $8, updated_at = NOW()
			WHERE id = $9 AND profile_id = $10
		`
		args = []any{name, accountID, targetAmount, currency, icon, color, status, notes, id, profileID}
	}

	if _, err := r.pool.Exec(ctx, query, args...); err != nil {
		return nil, fmt.Errorf("error updating savings goal: %w", err)
	}
	return r.GetByID(ctx, id, profileID)
}

func (r *Repository) Delete(ctx context.Context, id, profileID uuid.UUID) error {
	res, err := r.pool.Exec(ctx, `DELETE FROM koin_finance.savings_goals WHERE id = $1 AND profile_id = $2`, id, profileID)
	if err != nil {
		return fmt.Errorf("error deleting savings goal: %w", err)
	}
	if res.RowsAffected() == 0 {
		return ErrGoalNotFound
	}
	return nil
}

func (r *Repository) Contribute(ctx context.Context, goalID, profileID uuid.UUID, req models.GoalContributionRequest) (*models.SavingsGoal, *models.GoalContribution, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var currentAmount, targetAmount decimal.Decimal
	var status string
	err = tx.QueryRow(ctx, `
		SELECT current_amount, target_amount, status
		FROM koin_finance.savings_goals
		WHERE id = $1 AND profile_id = $2
		FOR UPDATE
	`, goalID, profileID).Scan(&currentAmount, &targetAmount, &status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil, ErrGoalNotFound
		}
		return nil, nil, err
	}

	newAmount := currentAmount
	if req.Type == "withdraw" {
		if req.Amount.GreaterThan(currentAmount) {
			return nil, nil, ErrInsufficientFunds
		}
		newAmount = currentAmount.Sub(req.Amount)
	} else {
		newAmount = currentAmount.Add(req.Amount)
	}

	newStatus := status
	if status != "archived" {
		if newAmount.GreaterThanOrEqual(targetAmount) {
			newStatus = "completed"
		} else {
			newStatus = "active"
		}
	}

	if _, err := tx.Exec(ctx, `
		UPDATE koin_finance.savings_goals
		SET current_amount = $1, status = $2, updated_at = NOW()
		WHERE id = $3 AND profile_id = $4
	`, newAmount, newStatus, goalID, profileID); err != nil {
		return nil, nil, err
	}

	var contrib models.GoalContribution
	err = tx.QueryRow(ctx, `
		INSERT INTO koin_finance.savings_goal_contributions (goal_id, profile_id, amount, type, note, created_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		RETURNING id, goal_id, profile_id, amount, type, note, created_at
	`, goalID, profileID, req.Amount, req.Type, req.Note).Scan(
		&contrib.ID, &contrib.GoalID, &contrib.ProfileID, &contrib.Amount, &contrib.Type, &contrib.Note, &contrib.CreatedAt,
	)
	if err != nil {
		return nil, nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, nil, err
	}

	goal, err := r.GetByID(ctx, goalID, profileID)
	if err != nil {
		return nil, &contrib, err
	}
	return goal, &contrib, nil
}

func (r *Repository) ListContributions(ctx context.Context, goalID, profileID uuid.UUID) ([]models.GoalContribution, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, goal_id, profile_id, amount, type, note, created_at
		FROM koin_finance.savings_goal_contributions
		WHERE goal_id = $1 AND profile_id = $2
		ORDER BY created_at DESC
		LIMIT 50
	`, goalID, profileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]models.GoalContribution, 0)
	for rows.Next() {
		var c models.GoalContribution
		if err := rows.Scan(&c.ID, &c.GoalID, &c.ProfileID, &c.Amount, &c.Type, &c.Note, &c.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, c)
	}
	return items, nil
}
