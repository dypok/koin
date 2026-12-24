package export

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"
	"koin/server/internal/models"
	"koin/server/internal/response"
	"koin/server/internal/transactions"
)

func recalculateAccountBalanceTx(ctx context.Context, tx pgx.Tx, accountID uuid.UUID) error {
	query := `
		UPDATE koin_finance.accounts a
		SET current_balance = a.initial_balance + COALESCE((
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
		), 0),
		updated_at = NOW()
		WHERE a.id = $1
	`
	_, err := tx.Exec(ctx, query, accountID)
	return err
}

func parseFlexibleDate(raw string) (time.Time, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return time.Time{}, errors.New("fecha vacía")
	}

	layouts := []string{
		time.RFC3339,
		"2006-01-02 15:04:05",
		"2006-01-02",
		"2006/01/02",
		"02/01/2006",
		"01/02/2006",
		"02-01-2006",
	}

	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC(), nil
		}
	}

	return time.Time{}, fmt.Errorf("formato de fecha no reconocido: %s", s)
}

func parseFlexibleAmount(raw string) (decimal.Decimal, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return decimal.Zero, errors.New("monto vacío")
	}
	// Remove common currency symbols and spaces
	replacer := strings.NewReplacer("$", "", "€", "", "£", "", "COP", "", "USD", "", "EUR", "", " ", "")
	s = replacer.Replace(s)

	d, err := decimal.NewFromString(s)
	if err != nil {
		return decimal.Zero, err
	}
	return d.Abs(), nil
}

// ImportJSON restores a profile backup atomically inside a single PostgreSQL transaction.
func (h *Handler) ImportJSON(w http.ResponseWriter, r *http.Request) {
	profileID, err := h.getAuthenticatedProfile(r)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, err.Error())
		return
	}

	var backup models.ExportBackupData
	limited := io.LimitReader(r.Body, 25<<20) // 25 MB limit
	if err := json.NewDecoder(limited).Decode(&backup); err != nil {
		response.Error(w, http.StatusBadRequest, "Archivo JSON de respaldo inválido")
		return
	}

	ctx := r.Context()
	tx, err := h.pool.Begin(ctx)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Error al iniciar la transacción de restauración")
		return
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	var summary models.JSONImportSummary

	// 1. Load existing accounts and map backup IDs -> DB IDs
	accKeyToID := make(map[string]uuid.UUID)
	accRows, err := tx.Query(ctx, `SELECT id, LOWER(name), UPPER(currency) FROM koin_finance.accounts WHERE created_by_profile_id = $1`, profileID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Error al consultar cuentas existentes")
		return
	}
	for accRows.Next() {
		var id uuid.UUID
		var nameLower, currUpper string
		if err := accRows.Scan(&id, &nameLower, &currUpper); err == nil {
			accKeyToID[nameLower+"|"+currUpper] = id
		}
	}
	accRows.Close()

	accIDMap := make(map[uuid.UUID]uuid.UUID)
	touchedAccounts := make(map[uuid.UUID]bool)

	for _, a := range backup.Accounts {
		nameTrim := strings.TrimSpace(a.Name)
		currUpper := strings.ToUpper(strings.TrimSpace(a.Currency))
		if nameTrim == "" {
			continue
		}
		if len(currUpper) != 3 {
			currUpper = "USD"
		}
		key := strings.ToLower(nameTrim) + "|" + currUpper
		if existingID, ok := accKeyToID[key]; ok {
			accIDMap[a.ID] = existingID
			touchedAccounts[existingID] = true
			continue
		}

		accType := a.Type
		if accType == "" {
			accType = "bank"
		}
		color := a.Color
		if color == "" {
			color = "#10B981"
		}
		icon := a.Icon
		if icon == "" {
			icon = "Wallet"
		}

		var newAccID uuid.UUID
		err := tx.QueryRow(ctx, `
			INSERT INTO koin_finance.accounts (
				created_by_profile_id, name, institution_name, type, currency,
				initial_balance, current_balance, is_shared, color, icon, is_archived, created_at, updated_at
			) VALUES ($1, $2, $3, $4, $5, $6, $6, false, $7, $8, $9, NOW(), NOW())
			RETURNING id
		`, profileID, nameTrim, a.InstitutionName, accType, currUpper, a.InitialBalance, color, icon, a.IsArchived).Scan(&newAccID)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, fmt.Sprintf("Error al restaurar la cuenta '%s'", nameTrim))
			return
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO koin_finance.account_members (account_id, profile_id, role, status)
			VALUES ($1, $2, 'owner', 'accepted')
		`, newAccID, profileID)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "Error al vincular propietario de cuenta restaurada")
			return
		}

		accKeyToID[key] = newAccID
		accIDMap[a.ID] = newAccID
		touchedAccounts[newAccID] = true
		summary.AccountsImported++
	}

	// 2. Load existing categories and map backup IDs -> DB IDs
	catKeyToID := make(map[string]uuid.UUID)
	catRows, err := tx.Query(ctx, `SELECT id, LOWER(name), LOWER(type) FROM koin_finance.categories WHERE profile_id = $1`, profileID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Error al consultar categorías existentes")
		return
	}
	for catRows.Next() {
		var id uuid.UUID
		var nameLower, typeLower string
		if err := catRows.Scan(&id, &nameLower, &typeLower); err == nil {
			catKeyToID[nameLower+"|"+typeLower] = id
		}
	}
	catRows.Close()

	catIDMap := make(map[uuid.UUID]uuid.UUID)
	for _, c := range backup.Categories {
		nameTrim := strings.TrimSpace(c.Name)
		catType := strings.ToLower(strings.TrimSpace(c.Type))
		if nameTrim == "" {
			continue
		}
		if catType != "expense" && catType != "income" {
			catType = "expense"
		}
		key := strings.ToLower(nameTrim) + "|" + catType
		if existingID, ok := catKeyToID[key]; ok {
			catIDMap[c.ID] = existingID
			continue
		}

		icon := c.Icon
		if icon == "" {
			icon = "Tag"
		}
		color := c.Color
		if color == "" {
			color = "#6B7280"
		}

		var newCatID uuid.UUID
		err := tx.QueryRow(ctx, `
			INSERT INTO koin_finance.categories (profile_id, name, type, icon, color, is_default, sort_order, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
			RETURNING id
		`, profileID, nameTrim, catType, icon, color, c.IsDefault, c.SortOrder).Scan(&newCatID)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, fmt.Sprintf("Error al restaurar la categoría '%s'", nameTrim))
			return
		}

		catKeyToID[key] = newCatID
		catIDMap[c.ID] = newCatID
		summary.CategoriesImported++
	}

	// 3. Upsert Budgets
	for _, b := range backup.Budgets {
		mappedCatID, ok := catIDMap[b.CategoryID]
		if !ok || b.LimitAmount.LessThanOrEqual(decimal.Zero) {
			continue
		}
		period := b.Period
		if period == "" {
			period = "monthly"
		}
		threshold := b.AlertThresholdPercent
		if threshold <= 0 || threshold > 100 {
			threshold = 80
		}

		_, err := tx.Exec(ctx, `
			INSERT INTO koin_finance.budgets (profile_id, category_id, period, limit_amount, alert_threshold_percent, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
			ON CONFLICT (profile_id, category_id, period)
			DO UPDATE SET
				limit_amount = EXCLUDED.limit_amount,
				alert_threshold_percent = EXCLUDED.alert_threshold_percent,
				updated_at = NOW()
		`, profileID, mappedCatID, period, b.LimitAmount, threshold)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "Error al restaurar presupuestos")
			return
		}
		summary.BudgetsImported++
	}

	// 4. Recurring Rules (deduped by lower(name) + frequency + amount)
	existingRules := make(map[string]bool)
	rrRows, err := tx.Query(ctx, `SELECT LOWER(name), LOWER(frequency), amount::text FROM koin_finance.recurring_rules WHERE profile_id = $1`, profileID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Error al consultar reglas recurrentes existentes")
		return
	}
	for rrRows.Next() {
		var nameLower, freqLower, amtStr string
		if err := rrRows.Scan(&nameLower, &freqLower, &amtStr); err == nil {
			existingRules[nameLower+"|"+freqLower+"|"+amtStr] = true
		}
	}
	rrRows.Close()

	for _, rr := range backup.RecurringRules {
		mappedAccID, ok := accIDMap[rr.AccountID]
		if !ok {
			continue
		}
		nameTrim := strings.TrimSpace(rr.Name)
		freqLower := strings.ToLower(strings.TrimSpace(rr.Frequency))
		if nameTrim == "" {
			continue
		}
		if freqLower == "" {
			freqLower = "monthly"
		}

		ruleKey := strings.ToLower(nameTrim) + "|" + freqLower + "|" + rr.Amount.String()
		if existingRules[ruleKey] {
			continue
		}

		var mappedCatID *uuid.UUID
		if rr.CategoryID != nil {
			if cid, ok := catIDMap[*rr.CategoryID]; ok {
				cidCopy := cid
				mappedCatID = &cidCopy
			}
		}

		status := rr.Status
		if status == "" {
			status = "active"
		}
		curr := strings.ToUpper(strings.TrimSpace(rr.Currency))
		if len(curr) != 3 {
			curr = "USD"
		}
		dayOfMonth := rr.DayOfMonth
		if dayOfMonth < 1 || dayOfMonth > 31 {
			dayOfMonth = 1
		}
		nextRun := rr.NextRunDate
		if nextRun.IsZero() {
			nextRun = time.Now().UTC().Truncate(24 * time.Hour)
		}

		_, err := tx.Exec(ctx, `
			INSERT INTO koin_finance.recurring_rules (
				profile_id, account_id, category_id, name, type, amount, currency,
				frequency, day_of_month, is_installment, total_installments, current_installment,
				principal_amount, total_interest_amount, installment_principal, installment_interest,
				interest_rate, auto_apply, next_run_date, last_run_at, status, note, created_at, updated_at
			) VALUES (
				$1, $2, $3, $4, $5, $6, $7,
				$8, $9, $10, $11, $12,
				$13, $14, $15, $16,
				$17, $18, $19, $20, $21, $22, NOW(), NOW()
			)
		`,
			profileID, mappedAccID, mappedCatID, nameTrim, rr.Type, rr.Amount, curr,
			freqLower, dayOfMonth, rr.IsInstallment, rr.TotalInstallments, rr.CurrentInstallment,
			rr.PrincipalAmount, rr.TotalInterestAmount, rr.InstallmentPrincipal, rr.InstallmentInterest,
			rr.InterestRate, rr.AutoApply, nextRun, rr.LastRunAt, status, rr.Note,
		)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, fmt.Sprintf("Error al restaurar compromiso '%s'", nameTrim))
			return
		}
		existingRules[ruleKey] = true
		summary.RecurringImported++
	}

	// 5. Transactions (deduped deterministically)
	for _, t := range backup.Transactions {
		mappedAccID, ok := accIDMap[t.AccountID]
		if !ok {
			continue
		}

		var mappedToAccID *uuid.UUID
		if t.ToAccountID != nil {
			if tid, ok := accIDMap[*t.ToAccountID]; ok {
				tidCopy := tid
				mappedToAccID = &tidCopy
				touchedAccounts[tid] = true
			}
		}

		var mappedCatID *uuid.UUID
		if t.CategoryID != nil {
			if cid, ok := catIDMap[*t.CategoryID]; ok {
				cidCopy := cid
				mappedCatID = &cidCopy
			}
		}

		txType := strings.ToLower(strings.TrimSpace(t.Type))
		if txType != "expense" && txType != "income" && txType != "transfer" {
			continue
		}

		var exists bool
		err := tx.QueryRow(ctx, `
			SELECT EXISTS(
				SELECT 1 FROM koin_finance.transactions
				WHERE profile_id = $1
				  AND account_id = $2
				  AND type = $3
				  AND amount = $4
				  AND date::date = $5::date
				  AND COALESCE(note, '') = COALESCE($6, '')
			)
		`, profileID, mappedAccID, txType, t.Amount, t.Date, t.Note).Scan(&exists)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "Error al verificar duplicados de transacciones")
			return
		}
		if exists {
			summary.TransactionsSkipped++
			continue
		}

		tags := t.Tags
		if tags == nil {
			tags = []string{}
		}
		rate := t.ExchangeRateToBase
		if rate.LessThanOrEqual(decimal.Zero) {
			rate = decimal.NewFromInt(1)
		}
		baseAmt := t.BaseAmount
		if baseAmt.IsZero() && !t.Amount.IsZero() {
			baseAmt = t.Amount.Mul(rate).Round(2)
		}
		curr := strings.ToUpper(strings.TrimSpace(t.Currency))
		if len(curr) != 3 {
			curr = "USD"
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO koin_finance.transactions (
				profile_id, account_id, to_account_id, category_id, type,
				amount, to_amount, currency, exchange_rate_to_base, base_amount,
				date, note, tags, is_recurring, created_at, updated_at
			) VALUES (
				$1, $2, $3, $4, $5,
				$6, $7, $8, $9, $10,
				$11, $12, $13, $14, NOW(), NOW()
			)
		`,
			profileID, mappedAccID, mappedToAccID, mappedCatID, txType,
			t.Amount, t.ToAmount, curr, rate, baseAmt,
			t.Date, t.Note, tags, t.IsRecurring,
		)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "Error al restaurar transacción")
			return
		}

		touchedAccounts[mappedAccID] = true
		summary.TransactionsImported++
	}

	// 6. Recalculate current_balance on all touched accounts
	for accID := range touchedAccounts {
		if err := recalculateAccountBalanceTx(ctx, tx, accID); err != nil {
			response.Error(w, http.StatusInternalServerError, "Error al recalcular saldos de cuentas restauradas")
			return
		}
	}

	if err := tx.Commit(ctx); err != nil {
		response.Error(w, http.StatusInternalServerError, "Error al confirmar la restauración del respaldo")
		return
	}

	response.Success(w, http.StatusOK, "Copia de seguridad restaurada exitosamente", summary)
}

// ImportCSV imports bank statement rows into a chosen account with deduplication.
func (h *Handler) ImportCSV(w http.ResponseWriter, r *http.Request) {
	profileID, err := h.getAuthenticatedProfile(r)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, err.Error())
		return
	}

	var req models.CSVImportRequest
	limited := io.LimitReader(r.Body, 15<<20) // 15 MB limit
	if err := json.NewDecoder(limited).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Cuerpo de importación CSV inválido")
		return
	}

	if req.AccountID == uuid.Nil {
		response.Error(w, http.StatusBadRequest, "Debes seleccionar una cuenta destino válida")
		return
	}
	if len(req.Rows) == 0 {
		response.Error(w, http.StatusBadRequest, "No se recibieron movimientos para importar")
		return
	}
	if len(req.Rows) > 5000 {
		response.Error(w, http.StatusBadRequest, "El límite máximo por importación es de 5,000 movimientos")
		return
	}

	ctx := r.Context()
	accountCurrency, _, err := h.transactionRepo.CheckAccountAccess(ctx, req.AccountID, profileID)
	if err != nil {
		if errors.Is(err, transactions.ErrForbidden) {
			response.Error(w, http.StatusForbidden, err.Error())
			return
		}
		response.Error(w, http.StatusNotFound, "Cuenta destino no encontrada o sin acceso")
		return
	}

	baseCurrency, err := h.transactionRepo.GetProfileBaseCurrency(ctx, profileID)
	if err != nil || baseCurrency == "" {
		baseCurrency = "USD"
	}
	exchangeRate, err := h.transactionRepo.GetExchangeRate(ctx, accountCurrency, baseCurrency)
	if err != nil || exchangeRate.LessThanOrEqual(decimal.Zero) {
		exchangeRate = decimal.NewFromInt(1)
	}

	tx, err := h.pool.Begin(ctx)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Error al iniciar la importación CSV")
		return
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	// Load existing categories for matching and fallback
	catByName := make(map[string]uuid.UUID)
	var fallbackExpenseCatID, fallbackIncomeCatID *uuid.UUID
	catRows, err := tx.Query(ctx, `SELECT id, LOWER(name), LOWER(type) FROM koin_finance.categories WHERE profile_id = $1 ORDER BY sort_order ASC`, profileID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Error al consultar categorías del perfil")
		return
	}
	for catRows.Next() {
		var cid uuid.UUID
		var nameLower, typeLower string
		if err := catRows.Scan(&cid, &nameLower, &typeLower); err == nil {
			cidCopy := cid
			catByName[nameLower+"|"+typeLower] = cid
			if typeLower == "expense" {
				if strings.Contains(nameLower, "otros") || fallbackExpenseCatID == nil {
					fallbackExpenseCatID = &cidCopy
				}
			} else if typeLower == "income" {
				if strings.Contains(nameLower, "otros") || fallbackIncomeCatID == nil {
					fallbackIncomeCatID = &cidCopy
				}
			}
		}
	}
	catRows.Close()

	var summary models.CSVImportSummary

	for _, row := range req.Rows {
		parsedDate, err := parseFlexibleDate(row.Date)
		if err != nil {
			summary.ErrorCount++
			continue
		}

		amount, err := parseFlexibleAmount(row.Amount)
		if err != nil || amount.LessThanOrEqual(decimal.Zero) {
			summary.ErrorCount++
			continue
		}

		txType := strings.ToLower(strings.TrimSpace(row.Type))
		if txType != "income" && txType != "expense" {
			txType = "expense"
		}

		var notePtr *string
		if trimmed := strings.TrimSpace(row.Note); trimmed != "" {
			noteCopy := trimmed
			notePtr = &noteCopy
		}

		// Duplicate check
		var exists bool
		err = tx.QueryRow(ctx, `
			SELECT EXISTS(
				SELECT 1 FROM koin_finance.transactions
				WHERE account_id = $1
				  AND type = $2
				  AND amount = $3
				  AND date::date = $4::date
				  AND COALESCE(note, '') = COALESCE($5, '')
			)
		`, req.AccountID, txType, amount, parsedDate, notePtr).Scan(&exists)
		if err != nil {
			summary.ErrorCount++
			continue
		}
		if exists {
			summary.SkippedDuplicates++
			continue
		}

		// Resolve category
		var catID *uuid.UUID
		if row.CategoryID != "" {
			if parsedCatID, err := uuid.Parse(strings.TrimSpace(row.CategoryID)); err == nil {
				catID = &parsedCatID
			}
		}
		if catID == nil && row.CategoryName != "" {
			if matched, ok := catByName[strings.ToLower(strings.TrimSpace(row.CategoryName))+"|"+txType]; ok {
				mCopy := matched
				catID = &mCopy
			}
		}
		if catID == nil {
			if txType == "income" {
				catID = fallbackIncomeCatID
			} else {
				catID = fallbackExpenseCatID
			}
		}

		baseAmount := amount.Mul(exchangeRate).Round(2)

		_, err = tx.Exec(ctx, `
			INSERT INTO koin_finance.transactions (
				profile_id, account_id, category_id, type,
				amount, currency, exchange_rate_to_base, base_amount,
				date, note, tags, is_recurring, created_at, updated_at
			) VALUES (
				$1, $2, $3, $4,
				$5, $6, $7, $8,
				$9, $10, $11, false, NOW(), NOW()
			)
		`,
			profileID, req.AccountID, catID, txType,
			amount, accountCurrency, exchangeRate, baseAmount,
			parsedDate, notePtr, []string{"csv-import"},
		)
		if err != nil {
			summary.ErrorCount++
			continue
		}

		summary.ImportedCount++
	}

	if err := recalculateAccountBalanceTx(ctx, tx, req.AccountID); err != nil {
		response.Error(w, http.StatusInternalServerError, "Error al recalcular el saldo de la cuenta")
		return
	}

	if err := tx.Commit(ctx); err != nil {
		response.Error(w, http.StatusInternalServerError, "Error al confirmar la importación CSV")
		return
	}

	response.Success(w, http.StatusOK, "Importación CSV completada", summary)
}
