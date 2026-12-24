package analytics

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
	"koin/server/internal/models"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// GetExchangeRate converts from one currency to another using koin_system.exchange_rates.
func (r *Repository) GetExchangeRate(ctx context.Context, from, to string) (decimal.Decimal, error) {
	from = strings.ToUpper(strings.TrimSpace(from))
	to = strings.ToUpper(strings.TrimSpace(to))

	if from == "" || to == "" || from == to {
		return decimal.NewFromInt(1), nil
	}

	var rate decimal.Decimal
	query := `SELECT rate FROM koin_system.exchange_rates WHERE from_currency = $1 AND to_currency = $2`
	err := r.pool.QueryRow(ctx, query, from, to).Scan(&rate)
	if err == nil && !rate.IsZero() {
		return rate, nil
	}

	var invRate decimal.Decimal
	err = r.pool.QueryRow(ctx, query, to, from).Scan(&invRate)
	if err == nil && !invRate.IsZero() {
		return decimal.NewFromInt(1).DivRound(invRate, 6), nil
	}

	if from != "USD" && to != "USD" {
		rateFromUSD, errFrom := r.GetExchangeRate(ctx, from, "USD")
		rateUSDTo, errTo := r.GetExchangeRate(ctx, "USD", to)
		if errFrom == nil && errTo == nil && !rateFromUSD.IsZero() && !rateUSDTo.IsZero() {
			return rateFromUSD.Mul(rateUSDTo).Round(6), nil
		}
	}

	return decimal.NewFromInt(1), nil
}

// GetSummary calculates net worth, month income, month expense, net savings, and savings rate.
func (r *Repository) GetSummary(ctx context.Context, profileID uuid.UUID, month string) (*models.AnalyticsSummary, error) {
	// 1. Get profile base currency
	var baseCurrency string
	err := r.pool.QueryRow(ctx, `SELECT base_currency FROM koin_auth.profiles WHERE id = $1`, profileID).Scan(&baseCurrency)
	if err != nil {
		return nil, fmt.Errorf("error getting profile base currency: %w", err)
	}
	if baseCurrency == "" {
		baseCurrency = "USD"
	}

	// 2. Calculate Net Worth from active accounts converted to base currency
	accountRows, err := r.pool.Query(ctx, `
		SELECT 
			a.currency,
			(
				a.initial_balance + COALESCE((
					SELECT SUM(
						CASE 
							WHEN t.type = 'income' THEN t.amount
							WHEN t.type = 'expense' THEN -t.amount
							WHEN t.type = 'transfer' AND t.to_account_id = a.id THEN COALESCE(t.to_amount, t.amount)
							WHEN t.type = 'transfer' AND t.account_id = a.id THEN -t.amount
							ELSE 0
						END
					)
					FROM koin_finance.transactions t
					WHERE t.account_id = a.id OR t.to_account_id = a.id
				), 0)
			) AS current_balance
		FROM koin_finance.accounts a
		LEFT JOIN koin_finance.account_members am ON am.account_id = a.id AND am.profile_id = $1 AND am.status = 'accepted'
		WHERE (a.created_by_profile_id = $1 OR am.profile_id = $1) AND a.is_archived = false
	`, profileID)
	if err != nil {
		return nil, fmt.Errorf("error querying accounts for net worth: %w", err)
	}
	defer accountRows.Close()

	netWorth := decimal.Zero
	for accountRows.Next() {
		var cur string
		var bal decimal.Decimal
		if err := accountRows.Scan(&cur, &bal); err != nil {
			return nil, fmt.Errorf("error scanning account balance: %w", err)
		}

		rate, _ := r.GetExchangeRate(ctx, cur, baseCurrency)
		convertedBal := bal.Mul(rate).Round(2)
		netWorth = netWorth.Add(convertedBal)
	}

	// 3. Month income and expenses (dynamic or current)
	currentPeriod := strings.TrimSpace(month)
	if currentPeriod == "" {
		currentPeriod = time.Now().Format("2006-01")
	}
	var monthIncome, monthExpense decimal.Decimal
	txQuery := `
		SELECT 
			COALESCE(SUM(CASE WHEN type = 'income' THEN base_amount ELSE 0 END), 0) AS month_income,
			COALESCE(SUM(CASE WHEN type = 'expense' THEN base_amount ELSE 0 END), 0) AS month_expense
		FROM koin_finance.transactions
		WHERE profile_id = $1 AND to_char(date, 'YYYY-MM') = $2
	`
	err = r.pool.QueryRow(ctx, txQuery, profileID, currentPeriod).Scan(&monthIncome, &monthExpense)
	if err != nil {
		return nil, fmt.Errorf("error querying monthly transactions: %w", err)
	}

	netSavings := monthIncome.Sub(monthExpense)
	savingsRate := decimal.Zero
	if monthIncome.GreaterThan(decimal.Zero) {
		savingsRate = netSavings.Div(monthIncome).Mul(decimal.NewFromInt(100)).Round(2)
	}

	return &models.AnalyticsSummary{
		NetWorth:           netWorth,
		MonthIncome:        monthIncome,
		MonthExpense:       monthExpense,
		NetSavings:         netSavings,
		SavingsRatePercent: savingsRate,
		Currency:           baseCurrency,
	}, nil
}

// GetCategoryExpenses returns expenses aggregated by category for a given month (YYYY-MM).
func (r *Repository) GetCategoryExpenses(ctx context.Context, profileID uuid.UUID, monthPeriod string) ([]models.CategoryExpenseItem, error) {
	if monthPeriod == "" {
		monthPeriod = time.Now().Format("2006-01")
	}

	query := `
		SELECT 
			c.id AS category_id,
			c.name AS category_name,
			c.icon AS category_icon,
			c.color AS category_color,
			to_char(t.date, 'YYYY-MM') AS month_period,
			COUNT(t.id) AS transaction_count,
			COALESCE(SUM(t.base_amount), 0) AS total_spent,
			COALESCE(ROUND(AVG(t.base_amount), 2), 0) AS average_ticket
		FROM koin_finance.transactions t
		JOIN koin_finance.categories c ON t.category_id = c.id
		WHERE t.profile_id = $1 AND t.type = 'expense' AND to_char(t.date, 'YYYY-MM') = $2
		GROUP BY c.id, c.name, c.icon, c.color, to_char(t.date, 'YYYY-MM')
		ORDER BY total_spent DESC
	`

	rows, err := r.pool.Query(ctx, query, profileID, monthPeriod)
	if err != nil {
		return nil, fmt.Errorf("error querying category expenses: %w", err)
	}
	defer rows.Close()

	items := make([]models.CategoryExpenseItem, 0)
	totalAll := decimal.Zero

	for rows.Next() {
		var item models.CategoryExpenseItem
		err := rows.Scan(
			&item.CategoryID,
			&item.CategoryName,
			&item.CategoryIcon,
			&item.CategoryColor,
			&item.MonthPeriod,
			&item.TransactionCount,
			&item.TotalSpent,
			&item.AverageTicket,
		)
		if err != nil {
			return nil, fmt.Errorf("error scanning category expense item: %w", err)
		}
		totalAll = totalAll.Add(item.TotalSpent)
		items = append(items, item)
	}

	// Calculate percentages
	if totalAll.GreaterThan(decimal.Zero) {
		for i := range items {
			items[i].Percentage = items[i].TotalSpent.Div(totalAll).Mul(decimal.NewFromInt(100)).Round(1)
		}
	}

	return items, nil
}

// GetMonthlyCashflow returns monthly cashflow for the last N months.
func (r *Repository) GetMonthlyCashflow(ctx context.Context, profileID uuid.UUID, months int) ([]models.MonthlyCashflowItem, error) {
	if months <= 0 || months > 24 {
		months = 6
	}

	query := `
		SELECT 
			to_char(t.date, 'YYYY-MM') AS month_period,
			COALESCE(SUM(CASE WHEN t.type = 'income' THEN t.base_amount ELSE 0 END), 0) AS total_income,
			COALESCE(SUM(CASE WHEN t.type = 'expense' THEN t.base_amount ELSE 0 END), 0) AS total_expense,
			COALESCE(SUM(CASE WHEN t.type = 'income' THEN t.base_amount ELSE -t.base_amount END), 0) AS net_savings,
			CASE 
				WHEN SUM(CASE WHEN t.type = 'income' THEN t.base_amount ELSE 0 END) > 0 
				THEN ROUND(
					((SUM(CASE WHEN t.type = 'income' THEN t.base_amount ELSE 0 END) - 
					  SUM(CASE WHEN t.type = 'expense' THEN t.base_amount ELSE 0 END)) / 
					 SUM(CASE WHEN t.type = 'income' THEN t.base_amount ELSE 0 END)) * 100, 2
				)
				ELSE 0 
			END AS savings_rate_percent
		FROM koin_finance.transactions t
		WHERE t.profile_id = $1
		GROUP BY to_char(t.date, 'YYYY-MM')
		ORDER BY month_period DESC
		LIMIT $2
	`

	rows, err := r.pool.Query(ctx, query, profileID, months)
	if err != nil {
		return nil, fmt.Errorf("error querying monthly cashflow: %w", err)
	}
	defer rows.Close()

	var descItems []models.MonthlyCashflowItem
	for rows.Next() {
		var item models.MonthlyCashflowItem
		err := rows.Scan(
			&item.MonthPeriod,
			&item.TotalIncome,
			&item.TotalExpense,
			&item.NetSavings,
			&item.SavingsRatePercent,
		)
		if err != nil {
			return nil, fmt.Errorf("error scanning cashflow item: %w", err)
		}
		descItems = append(descItems, item)
	}

	// Reverse so results are chronological (oldest to newest) for charts
	chronological := make([]models.MonthlyCashflowItem, len(descItems))
	for i, item := range descItems {
		chronological[len(descItems)-1-i] = item
	}

	return chronological, nil
}

// GetNetWorthHistory returns historical net worth points (assets - liabilities) for the last N months.
func (r *Repository) GetNetWorthHistory(ctx context.Context, profileID uuid.UUID, months int) ([]models.NetWorthHistoryPoint, error) {
	if months < 2 || months > 24 {
		months = 6
	}

	// 1. Profile base currency
	var baseCurrency string
	err := r.pool.QueryRow(ctx, `SELECT base_currency FROM koin_auth.profiles WHERE id = $1`, profileID).Scan(&baseCurrency)
	if err != nil {
		return nil, fmt.Errorf("error getting profile base currency: %w", err)
	}
	if baseCurrency == "" {
		baseCurrency = "USD"
	}

	// 2. Current assets, liabilities, and net worth from active accounts
	accountRows, err := r.pool.Query(ctx, `
		SELECT
			a.currency,
			(
				a.initial_balance + COALESCE((
					SELECT SUM(
						CASE
							WHEN t.type = 'income' THEN t.amount
							WHEN t.type = 'expense' THEN -t.amount
							WHEN t.type = 'transfer' AND t.to_account_id = a.id THEN COALESCE(t.to_amount, t.amount)
							WHEN t.type = 'transfer' AND t.account_id = a.id THEN -t.amount
							ELSE 0
						END
					)
					FROM koin_finance.transactions t
					WHERE t.account_id = a.id OR t.to_account_id = a.id
				), 0)
			) AS current_balance
		FROM koin_finance.accounts a
		LEFT JOIN koin_finance.account_members am ON am.account_id = a.id AND am.profile_id = $1 AND am.status = 'accepted'
		WHERE (a.created_by_profile_id = $1 OR am.profile_id = $1) AND a.is_archived = false
	`, profileID)
	if err != nil {
		return nil, fmt.Errorf("error querying accounts for net worth history: %w", err)
	}
	defer accountRows.Close()

	currentAssets := decimal.Zero
	currentLiabilities := decimal.Zero
	for accountRows.Next() {
		var cur string
		var bal decimal.Decimal
		if err := accountRows.Scan(&cur, &bal); err != nil {
			return nil, fmt.Errorf("error scanning account balance: %w", err)
		}
		rate, _ := r.GetExchangeRate(ctx, cur, baseCurrency)
		converted := bal.Mul(rate).Round(2)
		if converted.GreaterThanOrEqual(decimal.Zero) {
			currentAssets = currentAssets.Add(converted)
		} else {
			currentLiabilities = currentLiabilities.Add(converted.Abs())
		}
	}
	currentNetWorth := currentAssets.Sub(currentLiabilities)

	// 3. Monthly net cashflow deltas (income - expense)
	deltaByMonth := make(map[string]decimal.Decimal)
	deltaRows, err := r.pool.Query(ctx, `
		SELECT
			to_char(date, 'YYYY-MM') AS month_period,
			COALESCE(SUM(CASE WHEN type = 'income' THEN base_amount WHEN type = 'expense' THEN -base_amount ELSE 0 END), 0) AS net_delta
		FROM koin_finance.transactions
		WHERE profile_id = $1
		GROUP BY to_char(date, 'YYYY-MM')
	`, profileID)
	if err != nil {
		return nil, fmt.Errorf("error querying monthly net deltas: %w", err)
	}
	defer deltaRows.Close()

	for deltaRows.Next() {
		var period string
		var delta decimal.Decimal
		if err := deltaRows.Scan(&period, &delta); err == nil {
			deltaByMonth[period] = delta
		}
	}

	// 4. Build continuous monthly timeline ending with current month
	now := time.Now().UTC()
	periods := make([]string, months)
	for i := 0; i < months; i++ {
		d := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, -(months - 1 - i), 0)
		periods[i] = d.Format("2006-01")
	}

	// 5. Walk backward from currentNetWorth
	points := make([]models.NetWorthHistoryPoint, months)
	running := currentNetWorth
	for i := months - 1; i >= 0; i-- {
		period := periods[i]
		delta := deltaByMonth[period]
		if i == months-1 {
			points[i] = models.NetWorthHistoryPoint{
				MonthPeriod:  period,
				NetWorth:     running,
				Assets:       currentAssets,
				Liabilities:  currentLiabilities,
				MonthlyDelta: delta,
			}
		} else {
			nextPeriod := periods[i+1]
			running = running.Sub(deltaByMonth[nextPeriod])
			assets := decimal.Zero
			liabilities := decimal.Zero
			if running.GreaterThanOrEqual(decimal.Zero) {
				assets = running
			} else {
				liabilities = running.Abs()
			}
			points[i] = models.NetWorthHistoryPoint{
				MonthPeriod:  period,
				NetWorth:     running,
				Assets:       assets,
				Liabilities:  liabilities,
				MonthlyDelta: delta,
			}
		}
	}

	return points, nil
}
