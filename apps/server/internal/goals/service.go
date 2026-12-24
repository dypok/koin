package goals

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"koin/server/internal/models"
)

var (
	ErrInvalidName   = errors.New("el nombre de la meta es obligatorio")
	ErrInvalidTarget = errors.New("el objetivo debe ser mayor a cero")
	ErrInvalidAmount = errors.New("el monto debe ser mayor a cero")
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func ComputeGoalMetrics(g *models.SavingsGoal) {
	remaining := g.TargetAmount.Sub(g.CurrentAmount)
	if remaining.LessThan(decimal.Zero) {
		remaining = decimal.Zero
	}
	g.RemainingAmount = remaining

	if g.TargetAmount.GreaterThan(decimal.Zero) {
		pct, _ := g.CurrentAmount.Div(g.TargetAmount).Mul(decimal.NewFromInt(100)).Round(1).Float64()
		if pct > 100 {
			pct = 100
		}
		if pct < 0 {
			pct = 0
		}
		g.Percentage = pct
	}

	if g.TargetDate != nil && *g.TargetDate != "" && remaining.GreaterThan(decimal.Zero) {
		if targetTime, err := time.Parse("2006-01-02", *g.TargetDate); err == nil {
			days := targetTime.Sub(time.Now().UTC().Truncate(24 * time.Hour)).Hours() / 24.0
			months := int(math.Ceil(days / 30.4375))
			if months < 1 {
				months = 1
			}
			g.MonthsRemaining = &months
			suggested := remaining.DivRound(decimal.NewFromInt(int64(months)), 2)
			g.SuggestedMonthlyContribution = &suggested
		}
	}
}

func (s *Service) List(ctx context.Context, profileID uuid.UUID) ([]models.SavingsGoal, error) {
	items, err := s.repo.ListByProfile(ctx, profileID)
	if err != nil {
		return nil, err
	}
	for i := range items {
		ComputeGoalMetrics(&items[i])
	}
	return items, nil
}

func (s *Service) Create(ctx context.Context, profileID uuid.UUID, req models.CreateSavingsGoalRequest) (*models.SavingsGoal, error) {
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		return nil, ErrInvalidName
	}
	if req.TargetAmount.LessThanOrEqual(decimal.Zero) {
		return nil, ErrInvalidTarget
	}
	req.Currency = strings.ToUpper(strings.TrimSpace(req.Currency))
	if len(req.Currency) != 3 {
		req.Currency = "USD"
	}
	if req.Icon == "" {
		req.Icon = "PiggyBank"
	}
	if req.Color == "" {
		req.Color = "#10B981"
	}

	var targetDate *time.Time
	if req.TargetDate != nil && strings.TrimSpace(*req.TargetDate) != "" {
		parsed, err := time.Parse("2006-01-02", strings.TrimSpace(*req.TargetDate))
		if err != nil {
			return nil, errors.New("fecha objetivo inválida (usa formato YYYY-MM-DD)")
		}
		targetDate = &parsed
	}

	g, err := s.repo.Create(ctx, profileID, req, targetDate)
	if err != nil {
		return nil, err
	}
	ComputeGoalMetrics(g)
	return g, nil
}

func (s *Service) Update(ctx context.Context, id, profileID uuid.UUID, req models.UpdateSavingsGoalRequest) (*models.SavingsGoal, error) {
	if req.Name != nil {
		trimmed := strings.TrimSpace(*req.Name)
		if trimmed == "" {
			return nil, ErrInvalidName
		}
		req.Name = &trimmed
	}
	if req.TargetAmount != nil && req.TargetAmount.LessThanOrEqual(decimal.Zero) {
		return nil, ErrInvalidTarget
	}

	var targetDate *time.Time
	clearDate := false
	if req.TargetDate != nil {
		trimmed := strings.TrimSpace(*req.TargetDate)
		if trimmed == "" {
			clearDate = true
		} else {
			parsed, err := time.Parse("2006-01-02", trimmed)
			if err != nil {
				return nil, errors.New("fecha objetivo inválida (usa formato YYYY-MM-DD)")
			}
			targetDate = &parsed
		}
	}

	g, err := s.repo.Update(ctx, id, profileID, req, targetDate, clearDate)
	if err != nil {
		return nil, err
	}
	ComputeGoalMetrics(g)
	return g, nil
}

func (s *Service) Delete(ctx context.Context, id, profileID uuid.UUID) error {
	return s.repo.Delete(ctx, id, profileID)
}

func (s *Service) Contribute(ctx context.Context, goalID, profileID uuid.UUID, req models.GoalContributionRequest) (*models.SavingsGoal, *models.GoalContribution, error) {
	if req.Amount.LessThanOrEqual(decimal.Zero) {
		return nil, nil, ErrInvalidAmount
	}
	req.Type = strings.ToLower(strings.TrimSpace(req.Type))
	if req.Type != "withdraw" {
		req.Type = "deposit"
	}

	g, c, err := s.repo.Contribute(ctx, goalID, profileID, req)
	if err != nil {
		return nil, nil, err
	}
	ComputeGoalMetrics(g)
	return g, c, nil
}

func (s *Service) ListContributions(ctx context.Context, goalID, profileID uuid.UUID) ([]models.GoalContribution, error) {
	return s.repo.ListContributions(ctx, goalID, profileID)
}
