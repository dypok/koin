package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type ThemeConfig struct {
	Preset     string `json:"preset"`
	PrimaryHex string `json:"primaryHex"`
	AccentHex  string `json:"accentHex"`
	BaseMode   string `json:"baseMode"`
}

func (t ThemeConfig) Value() (driver.Value, error) {
	return json.Marshal(t)
}

func (t *ThemeConfig) Scan(value interface{}) error {
	if value == nil {
		*t = ThemeConfig{
			Preset:     "gold",
			PrimaryHex: "#F59E0B",
			AccentHex:  "#FCD34D",
			BaseMode:   "dark",
		}
		return nil
	}
	b, ok := value.([]byte)
	if !ok {
		return errors.New("failed to scan ThemeConfig: expected []byte")
	}
	return json.Unmarshal(b, t)
}

type User struct {
	ID           uuid.UUID `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	FullName     string    `json:"fullName"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

type Profile struct {
	ID            uuid.UUID   `json:"id"`
	UserID        uuid.UUID   `json:"userId"`
	Name          string      `json:"name"`
	AvatarIcon    string      `json:"avatarIcon"`
	ThemeConfig   ThemeConfig `json:"themeConfig"`
	BaseCurrency  string      `json:"baseCurrency"`
	HasPin        bool        `json:"hasPin"`
	PinHash       *string     `json:"-"`
	PinDigits     int         `json:"pinDigits"`
	FailedAttempts int         `json:"failedAttempts"`
	LockedUntil   *time.Time  `json:"lockedUntil,omitempty"`
	UseBiometrics bool        `json:"useBiometrics"`
	CreatedAt     time.Time   `json:"createdAt"`
	UpdatedAt     time.Time   `json:"updatedAt"`
}

type Account struct {
	ID                 uuid.UUID       `json:"id"`
	CreatedByProfileID uuid.UUID       `json:"createdByProfileId"`
	Name               string          `json:"name"`
	InstitutionName    *string         `json:"institutionName,omitempty"`
	Type               string          `json:"type"`
	Currency           string          `json:"currency"`
	InitialBalance     decimal.Decimal `json:"initialBalance"`
	CurrentBalance     decimal.Decimal `json:"currentBalance"`
	IsShared           bool            `json:"isShared"`
	Color              string          `json:"color"`
	Icon               string          `json:"icon"`
	IsArchived         bool            `json:"isArchived"`
	CreatedAt          time.Time       `json:"createdAt"`
	UpdatedAt          time.Time       `json:"updatedAt"`
}

type Category struct {
	ID        uuid.UUID `json:"id"`
	ProfileID uuid.UUID `json:"profileId"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	Icon      string    `json:"icon"`
	Color     string    `json:"color"`
	IsDefault bool      `json:"isDefault"`
	SortOrder int       `json:"sortOrder"`
	CreatedAt time.Time `json:"createdAt"`
}

// DTOs
type RegisterRequest struct {
	Email        string `json:"email"`
	Password     string `json:"password"`
	FullName     string `json:"fullName"`
	BaseCurrency string `json:"baseCurrency"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RegisterResponseData struct {
	User            User      `json:"user"`
	Profile         Profile   `json:"profile"`
	AccountsCount   int       `json:"accountsCount"`
	CategoriesCount int       `json:"categoriesCount"`
	Token           string    `json:"token"`
}

type LoginResponseData struct {
	User          User      `json:"user"`
	Profiles      []Profile `json:"profiles"`
	ActiveProfile *Profile  `json:"activeProfile"`
	Token         string    `json:"token"`
}

type MeResponseData struct {
	User     User      `json:"user"`
	Profiles []Profile `json:"profiles"`
}

type CreateProfileRequest struct {
	Name          string       `json:"name"`
	AvatarIcon    string       `json:"avatarIcon"`
	ThemeConfig   *ThemeConfig `json:"themeConfig,omitempty"`
	BaseCurrency  string       `json:"baseCurrency"`
	PIN           *string      `json:"pin,omitempty"`
	UseBiometrics bool         `json:"useBiometrics"`
}

type UpdateProfileRequest struct {
	Name               *string      `json:"name,omitempty"`
	AvatarIcon         *string      `json:"avatarIcon,omitempty"`
	ThemeConfig        *ThemeConfig `json:"themeConfig,omitempty"`
	BaseCurrency       *string      `json:"baseCurrency,omitempty"`
	RecalculateHistory *bool        `json:"recalculateHistory,omitempty"`
	PIN                *string      `json:"pin,omitempty"`
	UseBiometrics      *bool        `json:"useBiometrics,omitempty"`
}

type VerifyPINRequest struct {
	PIN string `json:"pin"`
}

type SetPINRequest struct {
	PIN string `json:"pin"`
}

type AccountMember struct {
	ID                uuid.UUID  `json:"id"`
	AccountID         uuid.UUID  `json:"accountId"`
	ProfileID         *uuid.UUID `json:"profileId"`
	Role              string     `json:"role"`
	InvitedEmail      *string    `json:"invitedEmail,omitempty"`
	Status            string     `json:"status"`
	ProfileName       *string    `json:"profileName,omitempty"`
	ProfileAvatarIcon *string    `json:"profileAvatarIcon,omitempty"`
	CreatedAt         time.Time  `json:"createdAt"`
}

type AccountWithRole struct {
	Account
	Role string `json:"role"`
}

type AccountInvitation struct {
	ID                 uuid.UUID  `json:"id"`
	AccountID          uuid.UUID  `json:"accountId"`
	AccountName        string     `json:"accountName"`
	AccountType        string     `json:"accountType"`
	AccountCurrency    string     `json:"accountCurrency"`
	InviterProfileID   uuid.UUID  `json:"inviterProfileId"`
	InviterProfileName string     `json:"inviterProfileName"`
	Role               string     `json:"role"`
	Token              string     `json:"token"`
	InviteLink         string     `json:"inviteLink"`
	ExpiresAt          time.Time  `json:"expiresAt"`
	AcceptedByProfileID *uuid.UUID `json:"acceptedByProfileId,omitempty"`
	AcceptedAt         *time.Time `json:"acceptedAt,omitempty"`
	IsExpired          bool       `json:"isExpired"`
	IsAccepted         bool       `json:"isAccepted"`
	CreatedAt          time.Time  `json:"createdAt"`
}

type CreateAccountRequest struct {
	Name            string          `json:"name"`
	InstitutionName *string         `json:"institutionName,omitempty"`
	Type            string          `json:"type"`
	Currency        string          `json:"currency"`
	InitialBalance  decimal.Decimal `json:"initialBalance"`
	Color           string          `json:"color"`
	Icon            string          `json:"icon"`
	IsShared        bool            `json:"isShared"`
}

type UpdateAccountRequest struct {
	Name            *string          `json:"name,omitempty"`
	InstitutionName *string          `json:"institutionName,omitempty"`
	Type            *string          `json:"type,omitempty"`
	Currency        *string          `json:"currency,omitempty"`
	InitialBalance  *decimal.Decimal `json:"initialBalance,omitempty"`
	Color           *string          `json:"color,omitempty"`
	Icon            *string          `json:"icon,omitempty"`
	IsArchived      *bool            `json:"isArchived,omitempty"`
}

type CreateInvitationRequest struct {
	Role string `json:"role"`
}

type AcceptInvitationRequest struct {
	Token     string    `json:"token"`
	ProfileID uuid.UUID `json:"profileId"`
}

type UpdateMemberRoleRequest struct {
	Role string `json:"role"`
}

// ------------------------------------------------------
// Transaction Models & DTOs (TXN-02 to TXN-05)
// ------------------------------------------------------

type Transaction struct {
	ID                 uuid.UUID        `json:"id"`
	ProfileID          uuid.UUID        `json:"profileId"`
	AccountID          uuid.UUID        `json:"accountId"`
	ToAccountID        *uuid.UUID       `json:"toAccountId,omitempty"`
	CategoryID         *uuid.UUID       `json:"categoryId,omitempty"`
	Type               string           `json:"type"` // expense, income, transfer
	Amount             decimal.Decimal  `json:"amount"`
	ToAmount           *decimal.Decimal `json:"toAmount,omitempty"`
	Currency           string           `json:"currency"`
	ExchangeRateToBase decimal.Decimal  `json:"exchangeRateToBase"`
	BaseAmount         decimal.Decimal  `json:"baseAmount"`
	Date               time.Time        `json:"date"`
	Note               *string          `json:"note,omitempty"`
	Tags               []string         `json:"tags"`
	IsRecurring        bool             `json:"isRecurring"`
	ClientTxID         *string          `json:"clientTxId,omitempty"`
	RecurringRuleID    *uuid.UUID       `json:"recurringRuleId,omitempty"`
	InstallmentNumber  *int             `json:"installmentNumber,omitempty"`
	PrincipalPortion   *decimal.Decimal `json:"principalPortion,omitempty"`
	InterestPortion    *decimal.Decimal `json:"interestPortion,omitempty"`
	CreatedAt          time.Time        `json:"createdAt"`
	UpdatedAt          time.Time        `json:"updatedAt"`

	// Relational fields for UX & history
	AccountName       *string `json:"accountName,omitempty"`
	AccountColor      *string `json:"accountColor,omitempty"`
	AccountIcon       *string `json:"accountIcon,omitempty"`
	AccountCurrency   *string `json:"accountCurrency,omitempty"`
	ToAccountName     *string `json:"toAccountName,omitempty"`
	ToAccountColor    *string `json:"toAccountColor,omitempty"`
	ToAccountIcon     *string `json:"toAccountIcon,omitempty"`
	ToAccountCurrency *string `json:"toAccountCurrency,omitempty"`
	CategoryName      *string `json:"categoryName,omitempty"`
	CategoryIcon      *string `json:"categoryIcon,omitempty"`
	CategoryColor     *string `json:"categoryColor,omitempty"`
}

type ExchangeRate struct {
	Pair         string          `json:"pair"`
	FromCurrency string          `json:"fromCurrency"`
	ToCurrency   string          `json:"toCurrency"`
	Rate         decimal.Decimal `json:"rate"`
	UpdatedAt    time.Time       `json:"updatedAt"`
}

type UpsertExchangeRateRequest struct {
	FromCurrency string          `json:"fromCurrency"`
	ToCurrency   string          `json:"toCurrency"`
	Rate         decimal.Decimal `json:"rate"`
}

type CategoryWithUsage struct {
	Category
	UsageCount int `json:"usageCount"`
}

type CreateTransactionRequest struct {
	AccountID          uuid.UUID        `json:"accountId"`
	ToAccountID        *uuid.UUID       `json:"toAccountId,omitempty"`
	CategoryID         *uuid.UUID       `json:"categoryId,omitempty"`
	Type               string           `json:"type"` // expense, income, transfer
	Amount             decimal.Decimal  `json:"amount"`
	ToAmount           *decimal.Decimal `json:"toAmount,omitempty"`
	Currency           *string          `json:"currency,omitempty"`
	ExchangeRateToBase *decimal.Decimal `json:"exchangeRateToBase,omitempty"`
	Date               *time.Time       `json:"date,omitempty"`
	Note               *string          `json:"note,omitempty"`
	Tags               []string         `json:"tags,omitempty"`
	IsRecurring        bool             `json:"isRecurring"`
	ClientTxID         *string          `json:"clientTxId,omitempty"`
}

type UpdateTransactionRequest struct {
	AccountID          *uuid.UUID       `json:"accountId,omitempty"`
	ToAccountID        *uuid.UUID       `json:"toAccountId,omitempty"`
	CategoryID         *uuid.UUID       `json:"categoryId,omitempty"`
	Amount             *decimal.Decimal `json:"amount,omitempty"`
	ToAmount           *decimal.Decimal `json:"toAmount,omitempty"`
	ExchangeRateToBase *decimal.Decimal `json:"exchangeRateToBase,omitempty"`
	Date               *time.Time       `json:"date,omitempty"`
	Note               *string          `json:"note,omitempty"`
	Tags               *[]string        `json:"tags,omitempty"`
}

type CreateTransferRequest struct {
	FromAccountID uuid.UUID        `json:"fromAccountId"`
	ToAccountID   uuid.UUID        `json:"toAccountId"`
	Amount        decimal.Decimal  `json:"amount"`
	ToAmount      *decimal.Decimal `json:"toAmount,omitempty"`
	ExchangeRate  *decimal.Decimal `json:"exchangeRate,omitempty"`
	Date          *time.Time       `json:"date,omitempty"`
	Note          *string          `json:"note,omitempty"`
	Tags          []string         `json:"tags,omitempty"`
}

type TransactionFilter struct {
	ProfileID  uuid.UUID
	AccountID  *uuid.UUID
	CategoryID *uuid.UUID
	Type       *string
	StartDate  *time.Time
	EndDate    *time.Time
	Search     *string
	Limit      int
	Offset     int
}

type PaginatedTransactions struct {
	Items      []Transaction `json:"items"`
	TotalCount int           `json:"totalCount"`
	Limit      int           `json:"limit"`
	Offset     int           `json:"offset"`
	HasMore    bool          `json:"hasMore"`
}

type CreateCategoryRequest struct {
	Name      string `json:"name"`
	Type      string `json:"type"`
	Icon      string `json:"icon"`
	Color     string `json:"color"`
	SortOrder int    `json:"sortOrder"`
}

type UpdateCategoryRequest struct {
	Name      *string `json:"name,omitempty"`
	Icon      *string `json:"icon,omitempty"`
	Color     *string `json:"color,omitempty"`
	SortOrder *int    `json:"sortOrder,omitempty"`
}

// ------------------------------------------------------
// Recurring Rules & Debt Installments Models & DTOs
// ------------------------------------------------------

type RecurringRule struct {
	ID                   uuid.UUID        `json:"id"`
	ProfileID            uuid.UUID        `json:"profileId"`
	AccountID            uuid.UUID        `json:"accountId"`
	CategoryID           *uuid.UUID       `json:"categoryId,omitempty"`
	Name                 string           `json:"name"`
	Type                 string           `json:"type"` // expense, income, transfer
	Amount               decimal.Decimal  `json:"amount"`
	Currency             string           `json:"currency"`
	Frequency            string           `json:"frequency"` // monthly, biweekly, weekly, yearly
	DayOfMonth           int              `json:"dayOfMonth"`
	IsInstallment        bool             `json:"isInstallment"`
	IsSubscription       bool             `json:"isSubscription"`
	ReminderDaysBefore   int              `json:"reminderDaysBefore"`
	TotalInstallments    *int             `json:"totalInstallments,omitempty"`
	CurrentInstallment   int              `json:"currentInstallment"`
	PrincipalAmount      *decimal.Decimal `json:"principalAmount,omitempty"`
	TotalInterestAmount  *decimal.Decimal `json:"totalInterestAmount,omitempty"`
	InstallmentPrincipal *decimal.Decimal `json:"installmentPrincipal,omitempty"`
	InstallmentInterest  *decimal.Decimal `json:"installmentInterest,omitempty"`
	InterestRate         *decimal.Decimal `json:"interestRate,omitempty"`
	AutoApply            bool             `json:"autoApply"`
	NextRunDate          time.Time        `json:"nextRunDate"`
	LastRunAt            *time.Time       `json:"lastRunAt,omitempty"`
	Status               string           `json:"status"` // active, paused, completed
	Note                 *string          `json:"note,omitempty"`
	CreatedAt            time.Time        `json:"createdAt"`
	UpdatedAt            time.Time        `json:"updatedAt"`

	// Relational details
	AccountName            *string `json:"accountName,omitempty"`
	AccountColor           *string `json:"accountColor,omitempty"`
	AccountIcon            *string `json:"accountIcon,omitempty"`
	AccountInstitutionName *string `json:"accountInstitutionName,omitempty"`
	CategoryName           *string `json:"categoryName,omitempty"`
	CategoryIcon           *string `json:"categoryIcon,omitempty"`
	CategoryColor          *string `json:"categoryColor,omitempty"`
}

type CreateRecurringRuleRequest struct {
	AccountID            uuid.UUID        `json:"accountId"`
	CategoryID           *uuid.UUID       `json:"categoryId,omitempty"`
	Name                 string           `json:"name"`
	Type                 string           `json:"type"`
	Amount               decimal.Decimal  `json:"amount"`
	Currency             string           `json:"currency"`
	Frequency            string           `json:"frequency"`
	DayOfMonth           int              `json:"dayOfMonth"`
	IsInstallment        bool             `json:"isInstallment"`
	IsSubscription       bool             `json:"isSubscription"`
	ReminderDaysBefore   *int             `json:"reminderDaysBefore,omitempty"`
	TotalInstallments    *int             `json:"totalInstallments,omitempty"`
	PrincipalAmount      *decimal.Decimal `json:"principalAmount,omitempty"`
	TotalInterestAmount  *decimal.Decimal `json:"totalInterestAmount,omitempty"`
	InstallmentPrincipal *decimal.Decimal `json:"installmentPrincipal,omitempty"`
	InstallmentInterest  *decimal.Decimal `json:"installmentInterest,omitempty"`
	InterestRate         *decimal.Decimal `json:"interestRate,omitempty"`
	AutoApply            bool             `json:"autoApply"`
	NextRunDate          string           `json:"nextRunDate"` // YYYY-MM-DD
	Note                 *string          `json:"note,omitempty"`
}

type UpdateRecurringRuleRequest struct {
	Name                *string          `json:"name,omitempty"`
	AccountID           *uuid.UUID       `json:"accountId,omitempty"`
	CategoryID          *uuid.UUID       `json:"categoryId,omitempty"`
	Amount              *decimal.Decimal `json:"amount,omitempty"`
	DayOfMonth          *int             `json:"dayOfMonth,omitempty"`
	IsSubscription      *bool            `json:"isSubscription,omitempty"`
	ReminderDaysBefore  *int             `json:"reminderDaysBefore,omitempty"`
	AutoApply           *bool            `json:"autoApply,omitempty"`
	NextRunDate         *string          `json:"nextRunDate,omitempty"`
	Status              *string          `json:"status,omitempty"`
	CurrentInstallment  *int             `json:"currentInstallment,omitempty"`
	Note                *string          `json:"note,omitempty"`
}

// ------------------------------------------------------
// Budget Models & DTOs (BUD-02)
// ------------------------------------------------------

type Budget struct {
	ID                    uuid.UUID       `json:"id"`
	ProfileID             uuid.UUID       `json:"profileId"`
	CategoryID            uuid.UUID       `json:"categoryId"`
	Period                string          `json:"period"` // "monthly"
	LimitAmount           decimal.Decimal `json:"limitAmount"`
	AlertThresholdPercent int             `json:"alertThresholdPercent"`
	CreatedAt             time.Time       `json:"createdAt"`
	UpdatedAt             time.Time       `json:"updatedAt"`

	// Relational details & health metrics
	CategoryName    *string         `json:"categoryName,omitempty"`
	CategoryIcon    *string         `json:"categoryIcon,omitempty"`
	CategoryColor   *string         `json:"categoryColor,omitempty"`
	SpentAmount     decimal.Decimal `json:"spentAmount"`
	RemainingAmount decimal.Decimal `json:"remainingAmount"`
	PercentageUsed  decimal.Decimal `json:"percentageUsed"`
	Status          string          `json:"status"` // on_track, warning, exceeded
}

type CreateOrUpdateBudgetRequest struct {
	CategoryID            uuid.UUID       `json:"categoryId"`
	LimitAmount           decimal.Decimal `json:"limitAmount"`
	Period                *string         `json:"period,omitempty"`
	AlertThresholdPercent *int            `json:"alertThresholdPercent,omitempty"`
}

type UpdateBudgetRequest struct {
	LimitAmount           *decimal.Decimal `json:"limitAmount,omitempty"`
	AlertThresholdPercent *int             `json:"alertThresholdPercent,omitempty"`
}

// ------------------------------------------------------
// Analytics Models & DTOs (ANL-01, ANL-02)
// ------------------------------------------------------

type AnalyticsSummary struct {
	NetWorth           decimal.Decimal `json:"netWorth"`
	MonthIncome        decimal.Decimal `json:"monthIncome"`
	MonthExpense       decimal.Decimal `json:"monthExpense"`
	NetSavings         decimal.Decimal `json:"netSavings"`
	SavingsRatePercent decimal.Decimal `json:"savingsRatePercent"`
	Currency           string          `json:"currency"`
}

type CategoryExpenseItem struct {
	CategoryID       uuid.UUID       `json:"categoryId"`
	CategoryName     string          `json:"categoryName"`
	CategoryIcon     string          `json:"categoryIcon"`
	CategoryColor    string          `json:"categoryColor"`
	MonthPeriod      string          `json:"monthPeriod"`
	TransactionCount int             `json:"transactionCount"`
	TotalSpent       decimal.Decimal `json:"totalSpent"`
	Percentage       decimal.Decimal `json:"percentage"`
	AverageTicket    decimal.Decimal `json:"averageTicket"`
}

type MonthlyCashflowItem struct {
	MonthPeriod        string          `json:"monthPeriod"`
	TotalIncome        decimal.Decimal `json:"totalIncome"`
	TotalExpense       decimal.Decimal `json:"totalExpense"`
	NetSavings         decimal.Decimal `json:"netSavings"`
	SavingsRatePercent decimal.Decimal `json:"savingsRatePercent"`
}

// ------------------------------------------------------
// Export & Backup Models (ANL-03)
// ------------------------------------------------------

type ExportBackupData struct {
	ExportedAt     time.Time       `json:"exportedAt"`
	Version        string          `json:"version"`
	Profile        Profile         `json:"profile"`
	Accounts       []Account       `json:"accounts"`
	Categories     []Category      `json:"categories"`
	Budgets        []Budget        `json:"budgets"`
	RecurringRules []RecurringRule `json:"recurringRules"`
	Transactions   []Transaction   `json:"transactions"`
}

// ------------------------------------------------------
// Epic 8 Models (DATA-01, REC-02, ANL-04)
// ------------------------------------------------------

type JSONImportSummary struct {
	AccountsImported     int `json:"accountsImported"`
	CategoriesImported   int `json:"categoriesImported"`
	BudgetsImported      int `json:"budgetsImported"`
	RecurringImported    int `json:"recurringImported"`
	TransactionsImported int `json:"transactionsImported"`
	TransactionsSkipped  int `json:"transactionsSkipped"`
}

type CSVImportRow struct {
	Date         string `json:"date"`
	Amount       string `json:"amount"`
	Type         string `json:"type"` // expense, income
	Note         string `json:"note,omitempty"`
	CategoryID   string `json:"categoryId,omitempty"`
	CategoryName string `json:"categoryName,omitempty"`
}

type CSVImportRequest struct {
	AccountID uuid.UUID      `json:"accountId"`
	Rows      []CSVImportRow `json:"rows"`
}

type CSVImportSummary struct {
	ImportedCount     int `json:"importedCount"`
	SkippedDuplicates int `json:"skippedDuplicates"`
	ErrorCount        int `json:"errorCount"`
}

type ProjectedOccurrence struct {
	RuleID            uuid.UUID       `json:"ruleId"`
	Name              string          `json:"name"`
	Type              string          `json:"type"`
	Amount            decimal.Decimal `json:"amount"`
	Currency          string          `json:"currency"`
	BaseAmount        decimal.Decimal `json:"baseAmount"`
	DueDate           string          `json:"dueDate"`
	AccountName       *string         `json:"accountName,omitempty"`
	CategoryName      *string         `json:"categoryName,omitempty"`
	IsInstallment     bool            `json:"isInstallment"`
	NextInstallment   *int            `json:"nextInstallment,omitempty"`
	TotalInstallments *int            `json:"totalInstallments,omitempty"`
}

type RecurringProjection struct {
	Days                 int                   `json:"days"`
	Currency             string                `json:"currency"`
	CurrentBalance       decimal.Decimal       `json:"currentBalance"`
	ProjectedIncome      decimal.Decimal       `json:"projectedIncome"`
	ProjectedExpense     decimal.Decimal       `json:"projectedExpense"`
	ProjectedNet         decimal.Decimal       `json:"projectedNet"`
	ProjectedFreeBalance decimal.Decimal       `json:"projectedFreeBalance"`
	Items                []ProjectedOccurrence `json:"items"`
}

type NetWorthHistoryPoint struct {
	MonthPeriod  string          `json:"monthPeriod"`
	NetWorth     decimal.Decimal `json:"netWorth"`
	Assets       decimal.Decimal `json:"assets"`
	Liabilities  decimal.Decimal `json:"liabilities"`
	MonthlyDelta decimal.Decimal `json:"monthlyDelta"`
}

// ------------------------------------------------------
// Epic 9 Models (GOAL-01 & COLLAB-01)
// ------------------------------------------------------

type SavingsGoal struct {
	ID                           uuid.UUID        `json:"id"`
	ProfileID                    uuid.UUID        `json:"profileId"`
	AccountID                    *uuid.UUID       `json:"accountId,omitempty"`
	AccountName                  *string          `json:"accountName,omitempty"`
	Name                         string           `json:"name"`
	TargetAmount                 decimal.Decimal  `json:"targetAmount"`
	CurrentAmount                decimal.Decimal  `json:"currentAmount"`
	RemainingAmount              decimal.Decimal  `json:"remainingAmount"`
	Percentage                   float64          `json:"percentage"`
	Currency                     string           `json:"currency"`
	TargetDate                   *string          `json:"targetDate,omitempty"`
	MonthsRemaining              *int             `json:"monthsRemaining,omitempty"`
	SuggestedMonthlyContribution *decimal.Decimal `json:"suggestedMonthlyContribution,omitempty"`
	Icon                         string           `json:"icon"`
	Color                        string           `json:"color"`
	Status                       string           `json:"status"`
	Notes                        *string          `json:"notes,omitempty"`
	CreatedAt                    time.Time        `json:"createdAt"`
	UpdatedAt                    time.Time        `json:"updatedAt"`
}

type GoalContribution struct {
	ID        uuid.UUID       `json:"id"`
	GoalID    uuid.UUID       `json:"goalId"`
	ProfileID uuid.UUID       `json:"profileId"`
	Amount    decimal.Decimal `json:"amount"`
	Type      string          `json:"type"` // deposit, withdraw
	Note      *string         `json:"note,omitempty"`
	CreatedAt time.Time       `json:"createdAt"`
}

type CreateSavingsGoalRequest struct {
	Name          string           `json:"name"`
	AccountID     *uuid.UUID       `json:"accountId,omitempty"`
	TargetAmount  decimal.Decimal  `json:"targetAmount"`
	InitialAmount *decimal.Decimal `json:"initialAmount,omitempty"`
	Currency      string           `json:"currency"`
	TargetDate    *string          `json:"targetDate,omitempty"`
	Icon          string           `json:"icon"`
	Color         string           `json:"color"`
	Notes         *string          `json:"notes,omitempty"`
}

type UpdateSavingsGoalRequest struct {
	Name         *string          `json:"name,omitempty"`
	AccountID    *uuid.UUID       `json:"accountId,omitempty"`
	TargetAmount *decimal.Decimal `json:"targetAmount,omitempty"`
	Currency     *string          `json:"currency,omitempty"`
	TargetDate   *string          `json:"targetDate,omitempty"`
	Icon         *string          `json:"icon,omitempty"`
	Color        *string          `json:"color,omitempty"`
	Status       *string          `json:"status,omitempty"`
	Notes        *string          `json:"notes,omitempty"`
}

type GoalContributionRequest struct {
	Amount decimal.Decimal `json:"amount"`
	Type   string          `json:"type"` // deposit, withdraw
	Note   *string         `json:"note,omitempty"`
}

type TransactionSplit struct {
	ID                uuid.UUID        `json:"id"`
	TransactionID     uuid.UUID        `json:"transactionId"`
	AccountID         uuid.UUID        `json:"accountId"`
	PaidByProfileID   uuid.UUID        `json:"paidByProfileId"`
	PaidByProfileName *string          `json:"paidByProfileName,omitempty"`
	OwedByProfileID   uuid.UUID        `json:"owedByProfileId"`
	OwedByProfileName *string          `json:"owedByProfileName,omitempty"`
	Amount            decimal.Decimal  `json:"amount"`
	Percentage        *decimal.Decimal `json:"percentage,omitempty"`
	IsSettled         bool             `json:"isSettled"`
	SettledAt         *time.Time       `json:"settledAt,omitempty"`
	TransactionNote   *string          `json:"transactionNote,omitempty"`
	TransactionDate   *string          `json:"transactionDate,omitempty"`
	CreatedAt         time.Time        `json:"createdAt"`
}

type SettlementBalance struct {
	FromProfileID   uuid.UUID       `json:"fromProfileId"`
	FromProfileName string          `json:"fromProfileName"`
	ToProfileID     uuid.UUID       `json:"toProfileId"`
	ToProfileName   string          `json:"toProfileName"`
	Amount          decimal.Decimal `json:"amount"`
	Currency        string          `json:"currency"`
}

type AccountSplitsOverview struct {
	AccountID uuid.UUID           `json:"accountId"`
	Currency  string              `json:"currency"`
	Balances  []SettlementBalance `json:"balances"`
	Splits    []TransactionSplit  `json:"splits"`
}

type SplitParticipantInput struct {
	ProfileID  uuid.UUID        `json:"profileId"`
	Amount     *decimal.Decimal `json:"amount,omitempty"`
	Percentage *float64         `json:"percentage,omitempty"`
}

type CreateTransactionSplitRequest struct {
	TransactionID uuid.UUID               `json:"transactionId"`
	Mode          string                  `json:"mode"` // equal, percentage, exact
	Participants  []SplitParticipantInput `json:"participants"`
}

type SettleSplitRequest struct {
	AccountID         uuid.UUID `json:"accountId"`
	FromProfileID     uuid.UUID `json:"fromProfileId"`
	ToProfileID       uuid.UUID `json:"toProfileId"`
	RecordTransaction bool      `json:"recordTransaction"`
}
