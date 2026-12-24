package splits

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
	"koin/server/internal/models"
)

var (
	ErrForbidden     = errors.New("no tienes acceso a esta cuenta compartida")
	ErrTxNotFound    = errors.New("movimiento no encontrado")
	ErrInvalidSplits = errors.New("la distribución de los montos no coincide con el total del gasto")
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) CheckMembership(ctx context.Context, accountID, profileID uuid.UUID) (string, error) {
	var currency string
	err := r.pool.QueryRow(ctx, `
		SELECT a.currency
		FROM koin_finance.accounts a
		LEFT JOIN koin_finance.account_members am
			ON am.account_id = a.id AND am.profile_id = $2 AND am.status = 'accepted'
		WHERE a.id = $1 AND (a.created_by_profile_id = $2 OR am.profile_id = $2)
		LIMIT 1
	`, accountID, profileID).Scan(&currency)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrForbidden
		}
		return "", err
	}
	return currency, nil
}

func (r *Repository) GetTransactionInfo(ctx context.Context, txID uuid.UUID) (uuid.UUID, uuid.UUID, decimal.Decimal, error) {
	var accountID, paidByProfileID uuid.UUID
	var amount decimal.Decimal
	err := r.pool.QueryRow(ctx, `
		SELECT account_id, profile_id, amount
		FROM koin_finance.transactions
		WHERE id = $1
	`, txID).Scan(&accountID, &paidByProfileID, &amount)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil, uuid.Nil, decimal.Zero, ErrTxNotFound
		}
		return uuid.Nil, uuid.Nil, decimal.Zero, err
	}
	return accountID, paidByProfileID, amount, nil
}

type splitRowInsert struct {
	owedByProfileID uuid.UUID
	amount          decimal.Decimal
	percentage      *decimal.Decimal
}

func (r *Repository) ReplaceSplitsTx(ctx context.Context, txID, accountID, paidBy uuid.UUID, rows []splitRowInsert) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `
		DELETE FROM koin_finance.transaction_splits
		WHERE transaction_id = $1 AND is_settled = false
	`, txID); err != nil {
		return err
	}

	for _, row := range rows {
		if row.owedByProfileID == paidBy || row.amount.LessThanOrEqual(decimal.Zero) {
			continue
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO koin_finance.transaction_splits (
				transaction_id, account_id, paid_by_profile_id, owed_by_profile_id,
				amount, percentage, is_settled, created_at
			) VALUES ($1, $2, $3, $4, $5, $6, false, NOW())
		`, txID, accountID, paidBy, row.owedByProfileID, row.amount, row.percentage); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *Repository) GetAccountOverview(ctx context.Context, accountID, profileID uuid.UUID) (*models.AccountSplitsOverview, error) {
	currency, err := r.CheckMembership(ctx, accountID, profileID)
	if err != nil {
		return nil, err
	}

	rows, err := r.pool.Query(ctx, `
		SELECT
			s.id, s.transaction_id, s.account_id,
			s.paid_by_profile_id, p1.name,
			s.owed_by_profile_id, p2.name,
			s.amount, s.percentage, s.is_settled, s.settled_at,
			t.note, TO_CHAR(t.date, 'YYYY-MM-DD'),
			s.created_at
		FROM koin_finance.transaction_splits s
		LEFT JOIN koin_auth.profiles p1 ON p1.id = s.paid_by_profile_id
		LEFT JOIN koin_auth.profiles p2 ON p2.id = s.owed_by_profile_id
		LEFT JOIN koin_finance.transactions t ON t.id = s.transaction_id
		WHERE s.account_id = $1
		ORDER BY s.is_settled ASC, s.created_at DESC
		LIMIT 100
	`, accountID)
	if err != nil {
		return nil, fmt.Errorf("error querying account splits: %w", err)
	}
	defer rows.Close()

	splitsList := make([]models.TransactionSplit, 0)
	names := make(map[uuid.UUID]string)
	pairNet := make(map[string]decimal.Decimal)
	pairMeta := make(map[string][2]uuid.UUID)

	for rows.Next() {
		var sp models.TransactionSplit
		if err := rows.Scan(
			&sp.ID, &sp.TransactionID, &sp.AccountID,
			&sp.PaidByProfileID, &sp.PaidByProfileName,
			&sp.OwedByProfileID, &sp.OwedByProfileName,
			&sp.Amount, &sp.Percentage, &sp.IsSettled, &sp.SettledAt,
			&sp.TransactionNote, &sp.TransactionDate,
			&sp.CreatedAt,
		); err != nil {
			return nil, err
		}
		if sp.PaidByProfileName != nil {
			names[sp.PaidByProfileID] = *sp.PaidByProfileName
		}
		if sp.OwedByProfileName != nil {
			names[sp.OwedByProfileID] = *sp.OwedByProfileName
		}

		if !sp.IsSettled && sp.OwedByProfileID != sp.PaidByProfileID {
			a := sp.OwedByProfileID
			b := sp.PaidByProfileID
			if a.String() < b.String() {
				key := a.String() + "|" + b.String()
				pairNet[key] = pairNet[key].Add(sp.Amount)
				pairMeta[key] = [2]uuid.UUID{a, b}
			} else {
				key := b.String() + "|" + a.String()
				pairNet[key] = pairNet[key].Sub(sp.Amount)
				pairMeta[key] = [2]uuid.UUID{b, a}
			}
		}

		splitsList = append(splitsList, sp)
	}

	balances := make([]models.SettlementBalance, 0)
	for key, net := range pairNet {
		if net.IsZero() {
			continue
		}
		meta := pairMeta[key]
		fromID, toID := meta[0], meta[1]
		amt := net
		if net.LessThan(decimal.Zero) {
			fromID, toID = meta[1], meta[0]
			amt = net.Abs()
		}
		fromName := names[fromID]
		if fromName == "" {
			fromName = "Perfil"
		}
		toName := names[toID]
		if toName == "" {
			toName = "Perfil"
		}
		balances = append(balances, models.SettlementBalance{
			FromProfileID:   fromID,
			FromProfileName: fromName,
			ToProfileID:     toID,
			ToProfileName:   toName,
			Amount:          amt.Round(2),
			Currency:        currency,
		})
	}

	sort.Slice(balances, func(i, j int) bool {
		return balances[i].Amount.GreaterThan(balances[j].Amount)
	})

	return &models.AccountSplitsOverview{
		AccountID: accountID,
		Currency:  currency,
		Balances:  balances,
		Splits:    splitsList,
	}, nil
}

func (r *Repository) SettlePair(ctx context.Context, accountID, fromID, toID uuid.UUID) (int64, error) {
	res, err := r.pool.Exec(ctx, `
		UPDATE koin_finance.transaction_splits
		SET is_settled = true, settled_at = NOW()
		WHERE account_id = $1
		  AND is_settled = false
		  AND (
		      (owed_by_profile_id = $2 AND paid_by_profile_id = $3)
		      OR (owed_by_profile_id = $3 AND paid_by_profile_id = $2)
		  )
	`, accountID, fromID, toID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected(), nil
}
