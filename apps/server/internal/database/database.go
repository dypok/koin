package database

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type DB struct {
	Pool *pgxpool.Pool
}

func Connect(databaseURL string) (*DB, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse database configuration: %w", err)
	}

	if config.ConnConfig.RuntimeParams == nil {
		config.ConnConfig.RuntimeParams = make(map[string]string)
	}
	config.ConnConfig.RuntimeParams["search_path"] = "koin_finance,koin_auth,koin_analytics,koin_system,public"

	// Support self-signed SSL certificates (standard on Heroku Postgres and managed cloud DBs)
	if config.ConnConfig.TLSConfig != nil {
		config.ConnConfig.TLSConfig.InsecureSkipVerify = true
	}

	config.MaxConns = 25
	config.MinConns = 2
	config.MaxConnLifetime = 1 * time.Hour
	config.MaxConnIdleTime = 30 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	dbInstance := &DB{Pool: pool}
	_ = dbInstance.EnsureInitialized(ctx)
	if err := dbInstance.EnsureMigrations(ctx); err != nil {
		log.Printf("[Koin Database] Warning: error running incremental migrations: %v", err)
	}

	log.Println("[Koin Database] Connected to PostgreSQL successfully")
	return dbInstance, nil
}

// EnsureMigrations applies idempotent DDL updates for newly added features (e.g. Epic 9).
func (db *DB) EnsureMigrations(ctx context.Context) error {
	ddl := `
		CREATE TABLE IF NOT EXISTS koin_finance.savings_goals (
			id uuid PRIMARY KEY DEFAULT gen_random_uuid() NOT NULL,
			profile_id uuid NOT NULL REFERENCES koin_auth.profiles(id) ON DELETE CASCADE,
			account_id uuid REFERENCES koin_finance.accounts(id) ON DELETE SET NULL,
			name varchar(120) NOT NULL,
			target_amount numeric(14, 2) NOT NULL,
			current_amount numeric(14, 2) DEFAULT '0.00' NOT NULL,
			currency varchar(3) DEFAULT 'USD' NOT NULL,
			target_date date,
			icon varchar(50) DEFAULT 'PiggyBank' NOT NULL,
			color varchar(20) DEFAULT '#10B981' NOT NULL,
			status varchar(20) DEFAULT 'active' NOT NULL,
			notes text,
			created_at timestamp with time zone DEFAULT now() NOT NULL,
			updated_at timestamp with time zone DEFAULT now() NOT NULL
		);
		CREATE INDEX IF NOT EXISTS idx_savings_goals_profile ON koin_finance.savings_goals (profile_id, status);

		CREATE TABLE IF NOT EXISTS koin_finance.savings_goal_contributions (
			id uuid PRIMARY KEY DEFAULT gen_random_uuid() NOT NULL,
			goal_id uuid NOT NULL REFERENCES koin_finance.savings_goals(id) ON DELETE CASCADE,
			profile_id uuid NOT NULL REFERENCES koin_auth.profiles(id) ON DELETE CASCADE,
			amount numeric(14, 2) NOT NULL,
			type varchar(20) DEFAULT 'deposit' NOT NULL,
			note text,
			created_at timestamp with time zone DEFAULT now() NOT NULL
		);
		CREATE INDEX IF NOT EXISTS idx_goal_contrib_goal ON koin_finance.savings_goal_contributions (goal_id, created_at DESC);

		CREATE TABLE IF NOT EXISTS koin_finance.transaction_splits (
			id uuid PRIMARY KEY DEFAULT gen_random_uuid() NOT NULL,
			transaction_id uuid NOT NULL REFERENCES koin_finance.transactions(id) ON DELETE CASCADE,
			account_id uuid NOT NULL REFERENCES koin_finance.accounts(id) ON DELETE CASCADE,
			paid_by_profile_id uuid NOT NULL REFERENCES koin_auth.profiles(id) ON DELETE CASCADE,
			owed_by_profile_id uuid NOT NULL REFERENCES koin_auth.profiles(id) ON DELETE CASCADE,
			amount numeric(14, 2) NOT NULL,
			percentage numeric(5, 2),
			is_settled boolean DEFAULT false NOT NULL,
			settled_at timestamp with time zone,
			created_at timestamp with time zone DEFAULT now() NOT NULL
		);
		CREATE INDEX IF NOT EXISTS idx_tx_splits_account ON koin_finance.transaction_splits (account_id, is_settled);
		CREATE INDEX IF NOT EXISTS idx_tx_splits_tx ON koin_finance.transaction_splits (transaction_id);

		-- Epic 12: Messaging Bot (Telegram & WhatsApp)
		CREATE TABLE IF NOT EXISTS koin_auth.bot_links (
			id uuid PRIMARY KEY DEFAULT gen_random_uuid() NOT NULL,
			user_id uuid NOT NULL REFERENCES koin_auth.users(id) ON DELETE CASCADE,
			active_profile_id uuid NOT NULL REFERENCES koin_auth.profiles(id) ON DELETE CASCADE,
			provider varchar(20) NOT NULL CHECK (provider IN ('telegram', 'whatsapp')),
			external_chat_id varchar(128),
			external_username varchar(128),
			otp_code varchar(16),
			status varchar(20) DEFAULT 'pending' NOT NULL,
			alerts_enabled boolean DEFAULT true NOT NULL,
			expires_at timestamp with time zone,
			verified_at timestamp with time zone,
			last_interaction_at timestamp with time zone,
			created_at timestamp with time zone DEFAULT now() NOT NULL,
			updated_at timestamp with time zone DEFAULT now() NOT NULL
		);
		CREATE UNIQUE INDEX IF NOT EXISTS idx_bot_links_otp ON koin_auth.bot_links (otp_code) WHERE otp_code IS NOT NULL;
		CREATE UNIQUE INDEX IF NOT EXISTS idx_bot_links_provider_chat ON koin_auth.bot_links (provider, external_chat_id) WHERE external_chat_id IS NOT NULL AND status = 'linked';
		CREATE INDEX IF NOT EXISTS idx_bot_links_user ON koin_auth.bot_links (user_id, status);

		CREATE TABLE IF NOT EXISTS koin_auth.bot_pending_actions (
			id uuid PRIMARY KEY DEFAULT gen_random_uuid() NOT NULL,
			bot_link_id uuid NOT NULL REFERENCES koin_auth.bot_links(id) ON DELETE CASCADE,
			action_type varchar(32) NOT NULL,
			payload jsonb DEFAULT '{}'::jsonb NOT NULL,
			created_transaction_id uuid,
			expires_at timestamp with time zone NOT NULL,
			resolved_at timestamp with time zone,
			created_at timestamp with time zone DEFAULT now() NOT NULL
		);
		CREATE INDEX IF NOT EXISTS idx_bot_pending_link ON koin_auth.bot_pending_actions (bot_link_id, expires_at);

		-- Epic 10: Offline-First Idempotency (MOB-05)
		ALTER TABLE koin_finance.transactions ADD COLUMN IF NOT EXISTS client_tx_id varchar(64);
		CREATE UNIQUE INDEX IF NOT EXISTS idx_transactions_profile_client_tx ON koin_finance.transactions (profile_id, client_tx_id) WHERE client_tx_id IS NOT NULL;

		-- Subscriptions & Plans metadata on recurring_rules
		ALTER TABLE koin_finance.recurring_rules ADD COLUMN IF NOT EXISTS is_subscription boolean DEFAULT false NOT NULL;
		ALTER TABLE koin_finance.recurring_rules ADD COLUMN IF NOT EXISTS reminder_days_before integer DEFAULT 2 NOT NULL;
	`
	if _, err := db.Pool.Exec(ctx, ddl); err != nil {
		return err
	}
	log.Println("[Koin Database] Incremental schema migrations verified (Epic 9 + Epic 12 + Epic 10 ready)")
	return nil
}

// EnsureInitialized checks if the core schema exists; if not, applies the initialization DDL script.
func (db *DB) EnsureInitialized(ctx context.Context) error {
	var exists bool
	query := `
		SELECT EXISTS (
			SELECT FROM information_schema.tables 
			WHERE table_schema = 'koin_auth' AND table_name = 'users'
		)
	`
	err := db.Pool.QueryRow(ctx, query).Scan(&exists)
	if err == nil && exists {
		return nil
	}

	initPaths := []string{
		"/app/docker/01-init.sql",
		"./docker/postgres/01-init.sql",
		"../../docker/postgres/01-init.sql",
		"../docker/postgres/01-init.sql",
		"docker/postgres/01-init.sql",
	}

	for _, p := range initPaths {
		content, err := os.ReadFile(p)
		if err == nil && len(content) > 0 {
			log.Printf("[Koin Database] Initializing schema and seed data from %s...", p)
			if _, execErr := db.Pool.Exec(ctx, string(content)); execErr != nil {
				log.Printf("[Koin Database] Warning: error executing init script %s: %v", p, execErr)
				return execErr
			}
			log.Println("[Koin Database] Schema and seed data successfully initialized.")
			return nil
		}
	}

	return nil
}

func (db *DB) Close() {
	if db.Pool != nil {
		db.Pool.Close()
	}
}
