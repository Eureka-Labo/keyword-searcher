package repository

import (
	"context"
	"database/sql"
	"time"

	"keyword-rank-tracker/internal/domain"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type SubscriptionRepository struct {
	db *sqlx.DB
}

func NewSubscriptionRepository(db *sqlx.DB) *SubscriptionRepository {
	return &SubscriptionRepository{db: db}
}

func (r *SubscriptionRepository) Create(ctx context.Context, subscription *domain.Subscription) error {
	query := `
		INSERT INTO subscriptions (id, user_id, stripe_customer_id, stripe_subscription_id, status, 
			is_fixed_contract, contract_start_date, contract_end_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	_, err := r.db.ExecContext(ctx, query,
		subscription.ID,
		subscription.UserID,
		subscription.StripeCustomerID,
		subscription.StripeSubscriptionID,
		subscription.Status,
		subscription.IsFixedContract,
		subscription.ContractStartDate,
		subscription.ContractEndDate,
		subscription.CreatedAt,
		subscription.UpdatedAt,
	)
	return err
}

func (r *SubscriptionRepository) GetByUserID(ctx context.Context, userID uuid.UUID) (*domain.Subscription, error) {
	var subscription domain.Subscription
	query := `SELECT * FROM subscriptions WHERE user_id = $1 ORDER BY created_at DESC LIMIT 1`
	err := r.db.GetContext(ctx, &subscription, query, userID)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &subscription, err
}

func (r *SubscriptionRepository) GetByStripeSubscriptionID(ctx context.Context, stripeSubscriptionID string) (*domain.Subscription, error) {
	var subscription domain.Subscription
	query := `SELECT * FROM subscriptions WHERE stripe_subscription_id = $1`
	err := r.db.GetContext(ctx, &subscription, query, stripeSubscriptionID)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &subscription, err
}

func (r *SubscriptionRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
	query := `UPDATE subscriptions SET status = $1, updated_at = $2 WHERE id = $3`
	_, err := r.db.ExecContext(ctx, query, status, time.Now(), id)
	return err
}

func (r *SubscriptionRepository) Update(ctx context.Context, subscription *domain.Subscription) error {
	query := `
		UPDATE subscriptions 
		SET stripe_customer_id = $1, stripe_subscription_id = $2, status = $3, 
		    is_fixed_contract = $4, contract_start_date = $5, contract_end_date = $6, updated_at = $7
		WHERE id = $8
	`
	_, err := r.db.ExecContext(ctx, query,
		subscription.StripeCustomerID,
		subscription.StripeSubscriptionID,
		subscription.Status,
		subscription.IsFixedContract,
		subscription.ContractStartDate,
		subscription.ContractEndDate,
		time.Now(),
		subscription.ID,
	)
	return err
}
