package domain

import (
	"time"

	"github.com/google/uuid"
)

type Subscription struct {
	ID                   uuid.UUID  `json:"id" db:"id"`
	UserID               uuid.UUID  `json:"user_id" db:"user_id"`
	StripeCustomerID     string     `json:"stripe_customer_id" db:"stripe_customer_id"`
	StripeSubscriptionID string     `json:"stripe_subscription_id" db:"stripe_subscription_id"`
	Status               string     `json:"status" db:"status"`
	IsFixedContract      bool       `json:"is_fixed_contract" db:"is_fixed_contract"`
	ContractStartDate    *time.Time `json:"contract_start_date" db:"contract_start_date"`
	ContractEndDate      *time.Time `json:"contract_end_date" db:"contract_end_date"`
	CreatedAt            time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at" db:"updated_at"`
}

type SearchVolumeCache struct {
	ID              uuid.UUID `json:"id" db:"id"`
	Keyword         string    `json:"keyword" db:"keyword"`
	MonthlySearches int       `json:"monthly_searches" db:"monthly_searches"`
	Competition     float64   `json:"competition" db:"competition"`
	CPC             float64   `json:"cpc" db:"cpc"`
	CachedAt        time.Time `json:"cached_at" db:"cached_at"`
}

// SearchVolumeHistory tracks search volume over time for trend analysis
type SearchVolumeHistory struct {
	ID              uuid.UUID `json:"id" db:"id"`
	BaseKeyword     string    `json:"base_keyword" db:"base_keyword"`
	SearchVolume    int       `json:"search_volume" db:"search_volume"`
	MonthlySearches *int      `json:"monthly_searches" db:"monthly_searches"`
	Competition     float64   `json:"competition" db:"competition"`
	CPC             float64   `json:"cpc" db:"cpc"`
	RecordedAt      time.Time `json:"recorded_at" db:"recorded_at"`
	Source          string    `json:"source" db:"source"`
}
