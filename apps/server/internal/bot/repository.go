package bot

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrLinkNotFound   = errors.New("vinculación de bot no encontrada")
	ErrInvalidOTP     = errors.New("código de vinculación inválido o expirado")
	ErrActionNotFound = errors.New("acción pendiente no encontrada o expirada")
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) CreatePendingLink(ctx context.Context, userID, profileID uuid.UUID, provider, otp string, expiresAt time.Time) (*BotLink, error) {
	// Revoke previous unused pending codes for same user & provider
	_, _ = r.pool.Exec(ctx, `
		UPDATE koin_auth.bot_links
		SET status = 'revoked', otp_code = NULL, updated_at = now()
		WHERE user_id = $1 AND provider = $2 AND status = 'pending'
	`, userID, provider)

	var l BotLink
	err := r.pool.QueryRow(ctx, `
		INSERT INTO koin_auth.bot_links (user_id, active_profile_id, provider, otp_code, status, expires_at)
		VALUES ($1, $2, $3, $4, 'pending', $5)
		RETURNING id, user_id, active_profile_id, provider, external_chat_id, external_username, otp_code, status, alerts_enabled, expires_at, verified_at, last_interaction_at, created_at, updated_at
	`, userID, profileID, provider, otp, expiresAt).Scan(
		&l.ID, &l.UserID, &l.ActiveProfileID, &l.Provider,
		&l.ExternalChatID, &l.ExternalUsername, &l.OTPCode,
		&l.Status, &l.AlertsEnabled, &l.ExpiresAt,
		&l.VerifiedAt, &l.LastInteractionAt, &l.CreatedAt, &l.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &l, nil
}

func (r *Repository) BindByOTP(ctx context.Context, provider, otp, chatID, username string) (*BotLink, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var linkID uuid.UUID
	err = tx.QueryRow(ctx, `
		SELECT id FROM koin_auth.bot_links
		WHERE otp_code = $1 AND provider = $2 AND status = 'pending' AND (expires_at IS NULL OR expires_at > now())
		FOR UPDATE
	`, otp, provider).Scan(&linkID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrInvalidOTP
		}
		return nil, err
	}

	// Revoke any previous link holding the same chatID on this provider
	_, _ = tx.Exec(ctx, `
		UPDATE koin_auth.bot_links
		SET status = 'revoked', updated_at = now()
		WHERE provider = $1 AND external_chat_id = $2 AND status = 'linked' AND id <> $3
	`, provider, chatID, linkID)

	var userPtr *string
	if username != "" {
		userPtr = &username
	}

	var l BotLink
	err = tx.QueryRow(ctx, `
		UPDATE koin_auth.bot_links
		SET external_chat_id = $1,
		    external_username = $2,
		    otp_code = NULL,
		    status = 'linked',
		    verified_at = now(),
		    last_interaction_at = now(),
		    updated_at = now()
		WHERE id = $3
		RETURNING id, user_id, active_profile_id, provider, external_chat_id, external_username, otp_code, status, alerts_enabled, expires_at, verified_at, last_interaction_at, created_at, updated_at
	`, chatID, userPtr, linkID).Scan(
		&l.ID, &l.UserID, &l.ActiveProfileID, &l.Provider,
		&l.ExternalChatID, &l.ExternalUsername, &l.OTPCode,
		&l.Status, &l.AlertsEnabled, &l.ExpiresAt,
		&l.VerifiedAt, &l.LastInteractionAt, &l.CreatedAt, &l.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &l, nil
}

func (r *Repository) FindLinkedByChat(ctx context.Context, provider, chatID string) (*BotLink, error) {
	var l BotLink
	err := r.pool.QueryRow(ctx, `
		SELECT bl.id, bl.user_id, bl.active_profile_id, COALESCE(p.name, ''), bl.provider,
		       bl.external_chat_id, bl.external_username, bl.otp_code, bl.status, bl.alerts_enabled,
		       bl.expires_at, bl.verified_at, bl.last_interaction_at, bl.created_at, bl.updated_at
		FROM koin_auth.bot_links bl
		LEFT JOIN koin_auth.profiles p ON p.id = bl.active_profile_id
		WHERE bl.provider = $1 AND bl.external_chat_id = $2 AND bl.status = 'linked'
		LIMIT 1
	`, provider, chatID).Scan(
		&l.ID, &l.UserID, &l.ActiveProfileID, &l.ActiveProfileName, &l.Provider,
		&l.ExternalChatID, &l.ExternalUsername, &l.OTPCode, &l.Status, &l.AlertsEnabled,
		&l.ExpiresAt, &l.VerifiedAt, &l.LastInteractionAt, &l.CreatedAt, &l.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrLinkNotFound
		}
		return nil, err
	}
	return &l, nil
}

func (r *Repository) ListByUser(ctx context.Context, userID uuid.UUID) ([]BotLink, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT bl.id, bl.user_id, bl.active_profile_id, COALESCE(p.name, ''), bl.provider,
		       bl.external_chat_id, bl.external_username, bl.otp_code, bl.status, bl.alerts_enabled,
		       bl.expires_at, bl.verified_at, bl.last_interaction_at, bl.created_at, bl.updated_at
		FROM koin_auth.bot_links bl
		LEFT JOIN koin_auth.profiles p ON p.id = bl.active_profile_id
		WHERE bl.user_id = $1 AND bl.status IN ('pending', 'linked')
		  AND NOT (bl.status = 'pending' AND bl.expires_at < now())
		ORDER BY bl.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]BotLink, 0)
	for rows.Next() {
		var l BotLink
		if err := rows.Scan(
			&l.ID, &l.UserID, &l.ActiveProfileID, &l.ActiveProfileName, &l.Provider,
			&l.ExternalChatID, &l.ExternalUsername, &l.OTPCode, &l.Status, &l.AlertsEnabled,
			&l.ExpiresAt, &l.VerifiedAt, &l.LastInteractionAt, &l.CreatedAt, &l.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, l)
	}
	return items, nil
}

func (r *Repository) ListAlertTargetsByProfile(ctx context.Context, profileID uuid.UUID) ([]BotLink, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, active_profile_id, provider, external_chat_id, external_username,
		       status, alerts_enabled, created_at, updated_at
		FROM koin_auth.bot_links
		WHERE active_profile_id = $1 AND status = 'linked' AND alerts_enabled = true AND external_chat_id IS NOT NULL
	`, profileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]BotLink, 0)
	for rows.Next() {
		var l BotLink
		if err := rows.Scan(
			&l.ID, &l.UserID, &l.ActiveProfileID, &l.Provider, &l.ExternalChatID, &l.ExternalUsername,
			&l.Status, &l.AlertsEnabled, &l.CreatedAt, &l.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, l)
	}
	return items, nil
}

func (r *Repository) ListAllLinkedWithAlerts(ctx context.Context) ([]BotLink, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, active_profile_id, provider, external_chat_id, external_username,
		       status, alerts_enabled, created_at, updated_at
		FROM koin_auth.bot_links
		WHERE status = 'linked' AND alerts_enabled = true AND external_chat_id IS NOT NULL
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]BotLink, 0)
	for rows.Next() {
		var l BotLink
		if err := rows.Scan(
			&l.ID, &l.UserID, &l.ActiveProfileID, &l.Provider, &l.ExternalChatID, &l.ExternalUsername,
			&l.Status, &l.AlertsEnabled, &l.CreatedAt, &l.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, l)
	}
	return items, nil
}

func (r *Repository) TouchInteraction(ctx context.Context, linkID uuid.UUID) {
	_, _ = r.pool.Exec(ctx, `UPDATE koin_auth.bot_links SET last_interaction_at = now(), updated_at = now() WHERE id = $1`, linkID)
}

func (r *Repository) UpdateLink(ctx context.Context, linkID, userID uuid.UUID, req UpdateLinkRequest) (*BotLink, error) {
	if req.ActiveProfileID != nil {
		var owns bool
		_ = r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM koin_auth.profiles WHERE id = $1 AND user_id = $2)`, *req.ActiveProfileID, userID).Scan(&owns)
		if !owns {
			return nil, errors.New("perfil no autorizado")
		}
	}

	var l BotLink
	err := r.pool.QueryRow(ctx, `
		UPDATE koin_auth.bot_links
		SET alerts_enabled = COALESCE($1, alerts_enabled),
		    active_profile_id = COALESCE($2, active_profile_id),
		    updated_at = now()
		WHERE id = $3 AND user_id = $4 AND status <> 'revoked'
		RETURNING id, user_id, active_profile_id, provider, external_chat_id, external_username, otp_code, status, alerts_enabled, expires_at, verified_at, last_interaction_at, created_at, updated_at
	`, req.AlertsEnabled, req.ActiveProfileID, linkID, userID).Scan(
		&l.ID, &l.UserID, &l.ActiveProfileID, &l.Provider,
		&l.ExternalChatID, &l.ExternalUsername, &l.OTPCode,
		&l.Status, &l.AlertsEnabled, &l.ExpiresAt,
		&l.VerifiedAt, &l.LastInteractionAt, &l.CreatedAt, &l.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrLinkNotFound
		}
		return nil, err
	}
	return &l, nil
}

func (r *Repository) SwitchActiveProfile(ctx context.Context, linkID, profileID uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE koin_auth.bot_links SET active_profile_id = $1, updated_at = now() WHERE id = $2
	`, profileID, linkID)
	return err
}

func (r *Repository) RevokeLink(ctx context.Context, linkID, userID uuid.UUID) error {
	cmd, err := r.pool.Exec(ctx, `
		UPDATE koin_auth.bot_links
		SET status = 'revoked', otp_code = NULL, updated_at = now()
		WHERE id = $1 AND user_id = $2
	`, linkID, userID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrLinkNotFound
	}
	return nil
}

func (r *Repository) EnsureSimulatorLink(ctx context.Context, userID, profileID uuid.UUID) (*BotLink, error) {
	chatID := "sim:" + userID.String()
	// Check if a simulator link exists (we keep it out of linked external channels by using external_chat_id prefix)
	existing, err := r.FindLinkedByChat(ctx, "telegram", chatID)
	if err == nil {
		if existing.ActiveProfileID != profileID {
			_ = r.SwitchActiveProfile(ctx, existing.ID, profileID)
			existing.ActiveProfileID = profileID
		}
		return existing, nil
	}
	username := "simulador-web"
	var l BotLink
	err = r.pool.QueryRow(ctx, `
		INSERT INTO koin_auth.bot_links (user_id, active_profile_id, provider, external_chat_id, external_username, status, alerts_enabled, verified_at, last_interaction_at)
		VALUES ($1, $2, 'telegram', $3, $4, 'linked', false, now(), now())
		RETURNING id, user_id, active_profile_id, provider, external_chat_id, external_username, otp_code, status, alerts_enabled, expires_at, verified_at, last_interaction_at, created_at, updated_at
	`, userID, profileID, chatID, username).Scan(
		&l.ID, &l.UserID, &l.ActiveProfileID, &l.Provider,
		&l.ExternalChatID, &l.ExternalUsername, &l.OTPCode,
		&l.Status, &l.AlertsEnabled, &l.ExpiresAt,
		&l.VerifiedAt, &l.LastInteractionAt, &l.CreatedAt, &l.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &l, nil
}

func (r *Repository) CreatePendingAction(ctx context.Context, linkID uuid.UUID, actionType string, draft TransactionDraft, ttl time.Duration) (*BotPendingAction, error) {
	raw, err := json.Marshal(draft)
	if err != nil {
		return nil, err
	}
	expiresAt := time.Now().UTC().Add(ttl)
	var a BotPendingAction
	var payloadBytes []byte
	err = r.pool.QueryRow(ctx, `
		INSERT INTO koin_auth.bot_pending_actions (bot_link_id, action_type, payload, expires_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id, bot_link_id, action_type, payload, created_transaction_id, expires_at, resolved_at, created_at
	`, linkID, actionType, raw, expiresAt).Scan(
		&a.ID, &a.BotLinkID, &a.ActionType, &payloadBytes,
		&a.CreatedTransactionID, &a.ExpiresAt, &a.ResolvedAt, &a.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(payloadBytes, &a.Payload)
	return &a, nil
}

func (r *Repository) GetPendingAction(ctx context.Context, actionID, linkID uuid.UUID) (*BotPendingAction, error) {
	var a BotPendingAction
	var payloadBytes []byte
	err := r.pool.QueryRow(ctx, `
		SELECT id, bot_link_id, action_type, payload, created_transaction_id, expires_at, resolved_at, created_at
		FROM koin_auth.bot_pending_actions
		WHERE id = $1 AND bot_link_id = $2
	`, actionID, linkID).Scan(
		&a.ID, &a.BotLinkID, &a.ActionType, &payloadBytes,
		&a.CreatedTransactionID, &a.ExpiresAt, &a.ResolvedAt, &a.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrActionNotFound
		}
		return nil, err
	}
	_ = json.Unmarshal(payloadBytes, &a.Payload)
	return &a, nil
}

func (r *Repository) UpdatePendingDraft(ctx context.Context, actionID uuid.UUID, draft TransactionDraft) error {
	raw, err := json.Marshal(draft)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `
		UPDATE koin_auth.bot_pending_actions SET payload = $1 WHERE id = $2
	`, raw, actionID)
	return err
}

func (r *Repository) MarkPendingResolved(ctx context.Context, actionID uuid.UUID, actionType string, txID *uuid.UUID, newTTL *time.Duration) error {
	if newTTL != nil {
		_, err := r.pool.Exec(ctx, `
			UPDATE koin_auth.bot_pending_actions
			SET action_type = $1, created_transaction_id = $2, resolved_at = now(), expires_at = $3
			WHERE id = $4
		`, actionType, txID, time.Now().UTC().Add(*newTTL), actionID)
		return err
	}
	_, err := r.pool.Exec(ctx, `
		UPDATE koin_auth.bot_pending_actions
		SET action_type = $1, created_transaction_id = $2, resolved_at = now()
		WHERE id = $3
	`, actionType, txID, actionID)
	return err
}
