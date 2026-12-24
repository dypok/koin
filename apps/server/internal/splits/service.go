package splits

import (
	"context"
	"errors"
	"math"
	"strings"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"koin/server/internal/models"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateSplit(ctx context.Context, callerProfileID uuid.UUID, req models.CreateTransactionSplitRequest) (*models.AccountSplitsOverview, error) {
	if len(req.Participants) < 1 {
		return nil, errors.New("selecciona al menos un participante para dividir el gasto")
	}

	accountID, paidBy, txAmount, err := s.repo.GetTransactionInfo(ctx, req.TransactionID)
	if err != nil {
		return nil, err
	}

	if _, err := s.repo.CheckMembership(ctx, accountID, callerProfileID); err != nil {
		return nil, err
	}

	mode := strings.ToLower(strings.TrimSpace(req.Mode))
	if mode != "percentage" && mode != "exact" {
		mode = "equal"
	}

	rows := make([]splitRowInsert, 0, len(req.Participants))

	switch mode {
	case "equal":
		count := decimal.NewFromInt(int64(len(req.Participants)))
		baseShare := txAmount.Div(count).Round(2)
		pct := decimal.NewFromInt(100).DivRound(count, 2)
		allocated := decimal.Zero
		for i, p := range req.Participants {
			share := baseShare
			if i == 0 {
				// Keep exact sum by putting rounding diff on first participant
				share = txAmount.Sub(baseShare.Mul(decimal.NewFromInt(int64(len(req.Participants) - 1))))
			}
			allocated = allocated.Add(share)
			pctCopy := pct
			rows = append(rows, splitRowInsert{
				owedByProfileID: p.ProfileID,
				amount:          share,
				percentage:      &pctCopy,
			})
		}

	case "percentage":
		totalPct := 0.0
		for _, p := range req.Participants {
			if p.Percentage == nil || *p.Percentage < 0 {
				return nil, errors.New("todos los porcentajes deben ser válidos y positivos")
			}
			totalPct += *p.Percentage
		}
		if math.Abs(totalPct-100.0) > 0.05 {
			return nil, errors.New("los porcentajes deben sumar exactamente 100%")
		}
		for _, p := range req.Participants {
			pctDec := decimal.NewFromFloat(*p.Percentage).Round(2)
			share := txAmount.Mul(pctDec).Div(decimal.NewFromInt(100)).Round(2)
			rows = append(rows, splitRowInsert{
				owedByProfileID: p.ProfileID,
				amount:          share,
				percentage:      &pctDec,
			})
		}

	case "exact":
		total := decimal.Zero
		for _, p := range req.Participants {
			if p.Amount == nil || p.Amount.LessThan(decimal.Zero) {
				return nil, errors.New("todos los montos exactos deben ser positivos")
			}
			total = total.Add(*p.Amount)
		}
		diff := total.Sub(txAmount).Abs()
		if diff.GreaterThan(decimal.NewFromFloat(0.05)) {
			return nil, ErrInvalidSplits
		}
		for _, p := range req.Participants {
			rows = append(rows, splitRowInsert{
				owedByProfileID: p.ProfileID,
				amount:          p.Amount.Round(2),
			})
		}
	}

	if err := s.repo.ReplaceSplitsTx(ctx, req.TransactionID, accountID, paidBy, rows); err != nil {
		return nil, err
	}

	return s.repo.GetAccountOverview(ctx, accountID, callerProfileID)
}

func (s *Service) GetAccountOverview(ctx context.Context, accountID, profileID uuid.UUID) (*models.AccountSplitsOverview, error) {
	return s.repo.GetAccountOverview(ctx, accountID, profileID)
}

func (s *Service) Settle(ctx context.Context, callerProfileID uuid.UUID, req models.SettleSplitRequest) (int64, error) {
	if _, err := s.repo.CheckMembership(ctx, req.AccountID, callerProfileID); err != nil {
		return 0, err
	}
	if req.FromProfileID == uuid.Nil || req.ToProfileID == uuid.Nil || req.FromProfileID == req.ToProfileID {
		return 0, errors.New("los perfiles a liquidar deben ser distintos y válidos")
	}
	return s.repo.SettlePair(ctx, req.AccountID, req.FromProfileID, req.ToProfileID)
}
