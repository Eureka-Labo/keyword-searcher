package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

// Keyword represents a single keyword (legacy, kept for compatibility)
type Keyword struct {
	ID              uuid.UUID      `json:"id" db:"id"`
	UserID          uuid.UUID      `json:"user_id" db:"user_id"`
	Keyword         string         `json:"keyword" db:"keyword"`
	SearchEngines   pq.StringArray `json:"search_engines" db:"search_engines"`
	TargetURL       *string        `json:"target_url" db:"target_url"`
	TargetPosition  int            `json:"target_position" db:"target_position"`
	IsActive        bool           `json:"is_active" db:"is_active"`
	SearchVolume    *int           `json:"search_volume" db:"search_volume"`
	LastVolumeCheck *time.Time     `json:"last_volume_check" db:"last_volume_check"`
	CreatedAt       time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at" db:"updated_at"`
}

// Ranking represents a ranking check result
type Ranking struct {
	ID           uuid.UUID `json:"id" db:"id"`
	KeywordID    uuid.UUID `json:"keyword_id" db:"keyword_id"`
	VariationID  uuid.UUID `json:"variation_id" db:"variation_id"`
	SearchEngine string    `json:"search_engine" db:"search_engine"`
	Position     int       `json:"position" db:"position"`
	PageTitle    *string   `json:"page_title" db:"page_title"`
	PageURL      *string   `json:"page_url" db:"page_url"`
	CheckedAt    time.Time `json:"checked_at" db:"checked_at"`
}

// KeywordGroup represents a base keyword with multiple variations
type KeywordGroup struct {
	ID              uuid.UUID      `json:"id" db:"id"`
	UserID          uuid.UUID      `json:"user_id" db:"user_id"`
	BaseKeyword     string         `json:"base_keyword" db:"base_keyword"`
	SearchEngines   pq.StringArray `json:"search_engines" db:"search_engines"`
	SearchVolume    *int           `json:"search_volume" db:"search_volume"`
	LastVolumeCheck *time.Time     `json:"last_volume_check" db:"last_volume_check"`
	TargetPosition  int            `json:"target_position" db:"target_position"`
	IsActive        bool           `json:"is_active" db:"is_active"`
	CreatedAt       time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at" db:"updated_at"`
	// Not stored in DB
	Variations []KeywordVariation `json:"variations,omitempty" db:"-"`
}

// KeywordVariation represents an additional keyword that combines with base
type KeywordVariation struct {
	ID                uuid.UUID `json:"id" db:"id"`
	GroupID           uuid.UUID `json:"group_id" db:"group_id"`
	AdditionalKeyword string    `json:"additional_keyword" db:"additional_keyword"`
	CombinedKeyword   string    `json:"combined_keyword" db:"combined_keyword"`
	IsActive          bool      `json:"is_active" db:"is_active"`
	CreatedAt         time.Time `json:"created_at" db:"created_at"`
}

// GetFullKeyword returns the combined keyword (base + additional)
func (kv *KeywordVariation) GetFullKeyword() string {
	return kv.CombinedKeyword
}
