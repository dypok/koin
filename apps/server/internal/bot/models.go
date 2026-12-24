package bot

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type BotLink struct {
	ID                uuid.UUID  `json:"id"`
	UserID            uuid.UUID  `json:"userId"`
	ActiveProfileID   uuid.UUID  `json:"activeProfileId"`
	ActiveProfileName string     `json:"activeProfileName,omitempty"`
	Provider          string     `json:"provider"` // telegram | whatsapp
	ExternalChatID    *string    `json:"externalChatId,omitempty"`
	ExternalUsername  *string    `json:"externalUsername,omitempty"`
	OTPCode           *string    `json:"otpCode,omitempty"`
	Status            string     `json:"status"` // pending | linked | revoked
	AlertsEnabled     bool       `json:"alertsEnabled"`
	ExpiresAt         *time.Time `json:"expiresAt,omitempty"`
	VerifiedAt        *time.Time `json:"verifiedAt,omitempty"`
	LastInteractionAt *time.Time `json:"lastInteractionAt,omitempty"`
	CreatedAt         time.Time  `json:"createdAt"`
	UpdatedAt         time.Time  `json:"updatedAt"`
	DeepLink          string     `json:"deepLink,omitempty"`
}

type BotPendingAction struct {
	ID                   uuid.UUID       `json:"id"`
	BotLinkID            uuid.UUID       `json:"botLinkId"`
	ActionType           string          `json:"actionType"` // confirm_tx | undo_tx
	Payload              TransactionDraft `json:"payload"`
	CreatedTransactionID *uuid.UUID      `json:"createdTransactionId,omitempty"`
	ExpiresAt            time.Time       `json:"expiresAt"`
	ResolvedAt           *time.Time      `json:"resolvedAt,omitempty"`
	CreatedAt            time.Time       `json:"createdAt"`
}

type TransactionDraft struct {
	Type           string          `json:"type"` // expense | income | transfer
	Amount         decimal.Decimal `json:"amount"`
	Currency       string          `json:"currency"`
	AccountID      *uuid.UUID      `json:"accountId,omitempty"`
	AccountName    string          `json:"accountName,omitempty"`
	ToAccountID    *uuid.UUID      `json:"toAccountId,omitempty"`
	ToAccountName  string          `json:"toAccountName,omitempty"`
	CategoryID     *uuid.UUID      `json:"categoryId,omitempty"`
	CategoryName   string          `json:"categoryName,omitempty"`
	Note           string          `json:"note"`
	Date           string          `json:"date"` // YYYY-MM-DD
	RawText        string          `json:"rawText"`
	Source         string          `json:"source"` // text | audio
	ConfidenceHint string          `json:"confidenceHint,omitempty"`
}

type BotButton struct {
	Label string `json:"label"`
	Data  string `json:"data"`
}

type BotReply struct {
	Text    string        `json:"text"`
	Buttons [][]BotButton `json:"buttons,omitempty"`
	Draft   *TransactionDraft `json:"draft,omitempty"`
}

type BotStatusResponse struct {
	TelegramConfigured  bool      `json:"telegramConfigured"`
	TelegramBotUsername string    `json:"telegramBotUsername,omitempty"`
	WhatsAppConfigured  bool      `json:"whatsAppConfigured"`
	STTConfigured       bool      `json:"sttConfigured"`
	Links               []BotLink `json:"links"`
}

type CreateLinkCodeRequest struct {
	Provider string `json:"provider"`
}

type UpdateLinkRequest struct {
	AlertsEnabled   *bool      `json:"alertsEnabled,omitempty"`
	ActiveProfileID *uuid.UUID `json:"activeProfileId,omitempty"`
}

type SimulateMessageRequest struct {
	Text         string `json:"text"`
	CallbackData string `json:"callbackData"`
}

type ParsedIntent struct {
	Kind          string          `json:"kind"` // command | transaction | unknown
	Command       string          `json:"command,omitempty"`
	CommandArg    string          `json:"commandArg,omitempty"`
	Type          string          `json:"type,omitempty"` // expense | income | transfer
	Amount        decimal.Decimal `json:"amount,omitempty"`
	Currency      string          `json:"currency,omitempty"`
	AccountHint   string          `json:"accountHint,omitempty"`
	ToAccountHint string          `json:"toAccountHint,omitempty"`
	CategoryHint  string          `json:"categoryHint,omitempty"`
	Note          string          `json:"note,omitempty"`
	Date          time.Time       `json:"date"`
}
