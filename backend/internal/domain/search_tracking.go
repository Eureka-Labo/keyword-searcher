package domain

import (
	"time"

	"github.com/google/uuid"
)

// SearchTracking tracks search counts and scheduling for each keyword variation or group base keyword
type SearchTracking struct {
	ID                 uuid.UUID  `json:"id" db:"id"`
	VariationID        *uuid.UUID `json:"variation_id" db:"variation_id"`
	GroupID            *uuid.UUID `json:"group_id" db:"group_id"`
	Keyword            *string    `json:"keyword" db:"keyword"`
	SearchCount        int        `json:"search_count" db:"search_count"`
	LastSearchedAt     *time.Time `json:"last_searched_at" db:"last_searched_at"`
	NextSearchAt       time.Time  `json:"next_search_at" db:"next_search_at"`
	DailySearchCount   int        `json:"daily_search_count" db:"daily_search_count"`
	MonthlySearchCount int        `json:"monthly_search_count" db:"monthly_search_count"`
	CreatedAt          time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at" db:"updated_at"`
}

// SearchSession represents a batch search session
type SearchSession struct {
	ID                uuid.UUID  `json:"id" db:"id"`
	SessionType       string     `json:"session_type" db:"session_type"`
	StartedAt         time.Time  `json:"started_at" db:"started_at"`
	CompletedAt       *time.Time `json:"completed_at" db:"completed_at"`
	TotalKeywords     int        `json:"total_keywords" db:"total_keywords"`
	ProcessedKeywords int        `json:"processed_keywords" db:"processed_keywords"`
	Status            string     `json:"status" db:"status"`
	ErrorMessage      *string    `json:"error_message" db:"error_message"`
	CreatedAt         time.Time  `json:"created_at" db:"created_at"`
}

// SearchAttempt tracks individual search attempts
type SearchAttempt struct {
	ID           uuid.UUID  `json:"id" db:"id"`
	SessionID    uuid.UUID  `json:"session_id" db:"session_id"`
	VariationID  *uuid.UUID `json:"variation_id" db:"variation_id"`
	GroupID      *uuid.UUID `json:"group_id" db:"group_id"`
	Keyword      *string    `json:"keyword" db:"keyword"`
	SearchEngine string     `json:"search_engine" db:"search_engine"`
	AttemptedAt  time.Time  `json:"attempted_at" db:"attempted_at"`
	Success      bool       `json:"success" db:"success"`
	ErrorMessage *string    `json:"error_message" db:"error_message"`
	ResultsCount int        `json:"results_count" db:"results_count"`
}
