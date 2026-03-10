package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

// TargetKeyword represents a target keyword to track (base_keyword + target_phrase)
type TargetKeyword struct {
	ID                      uuid.UUID      `json:"id" db:"id"`
	GroupID                 uuid.UUID      `json:"group_id" db:"group_id"`
	UserID                  uuid.UUID      `json:"user_id" db:"user_id"`
	BaseKeyword             string         `json:"base_keyword" db:"base_keyword"`
	TargetPhrase            string         `json:"target_phrase" db:"target_phrase"`
	CombinedKeyword         string         `json:"combined_keyword" db:"combined_keyword"`
	SearchEngines           pq.StringArray `json:"search_engines" db:"search_engines"`
	TargetPosition          int            `json:"target_position" db:"target_position"`
	SearchVolume            int            `json:"search_volume" db:"search_volume"`
	BaseKeywordSearchVolume int            `json:"base_keyword_search_volume" db:"base_keyword_search_volume"`
	IsSubscribed            bool           `json:"is_subscribed" db:"is_subscribed"`
	SubscriptionEnd         *time.Time     `json:"subscription_end,omitempty" db:"subscription_end"`
	DailyCheckCount         int            `json:"daily_check_count" db:"daily_check_count"`
	LastCheckedAt           *time.Time     `json:"last_checked_at,omitempty" db:"last_checked_at"`
	CurrentRank             *int           `json:"current_rank,omitempty" db:"current_rank"`
	AppearedInAutocomplete  bool           `json:"appeared_in_autocomplete" db:"appeared_in_autocomplete"`
	LastAutocompleteCheck   *time.Time     `json:"last_autocomplete_check,omitempty" db:"last_autocomplete_check"`
	// Initial search tracking fields
	InitialSearchCount       int        `json:"initial_search_count" db:"initial_search_count"`
	InitialSearchCompleted   int        `json:"initial_search_completed" db:"initial_search_completed"`
	InitialSearchStatus      string     `json:"initial_search_status" db:"initial_search_status"`
	InitialSearchStartedAt   *time.Time `json:"initial_search_started_at,omitempty" db:"initial_search_started_at"`
	InitialSearchCompletedAt *time.Time `json:"initial_search_completed_at,omitempty" db:"initial_search_completed_at"`
	IsActive                 bool       `json:"is_active" db:"is_active"`
	CreatedAt                time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt                time.Time  `json:"updated_at" db:"updated_at"`
}

// TargetKeywordRank represents a rank check result for a target keyword
type TargetKeywordRank struct {
	ID              uuid.UUID `json:"id" db:"id"`
	TargetKeywordID uuid.UUID `json:"target_keyword_id" db:"target_keyword_id"`
	SearchEngine    string    `json:"search_engine" db:"search_engine"`
	Position        int       `json:"position" db:"position"`
	PageTitle       string    `json:"page_title" db:"page_title"`
	PageURL         string    `json:"page_url" db:"page_url"`
	CheckedAt       time.Time `json:"checked_at" db:"checked_at"`
}

// TargetKeywordAutocomplete represents an autocomplete check result
type TargetKeywordAutocomplete struct {
	ID                    uuid.UUID      `json:"id" db:"id"`
	TargetKeywordID       uuid.UUID      `json:"target_keyword_id" db:"target_keyword_id"`
	SearchEngine          string         `json:"search_engine" db:"search_engine"`
	BaseKeyword           string         `json:"base_keyword" db:"base_keyword"`
	CombinedKeyword       string         `json:"combined_keyword" db:"combined_keyword"`
	AppearedInSuggestions bool           `json:"appeared_in_suggestions" db:"appeared_in_suggestions"`
	SuggestionPosition    *int           `json:"suggestion_position,omitempty" db:"suggestion_position"`
	AllSuggestions        pq.StringArray `json:"all_suggestions" db:"all_suggestions"`
	ScreenshotPath        string         `json:"screenshot_path,omitempty" db:"screenshot_path"`
	CheckedAt             time.Time      `json:"checked_at" db:"checked_at"`
}

// SearchFrequencyRule defines how often to check based on search volume
type SearchFrequencyRule struct {
	MinVolume   int
	MaxVolume   int
	DailyChecks int
	Description string
}

// GetSearchFrequencyRules returns the search frequency rules based on volume
func GetSearchFrequencyRules() []SearchFrequencyRule {
	return []SearchFrequencyRule{
		{MinVolume: 0, MaxVolume: 100, DailyChecks: 1, Description: "Low volume - check once daily"},
		{MinVolume: 101, MaxVolume: 1000, DailyChecks: 2, Description: "Medium volume - check twice daily"},
		{MinVolume: 1000, MaxVolume: 10000, DailyChecks: 3, Description: "High volume - check 3 times daily"},
		{MinVolume: 10000, MaxVolume: 100000, DailyChecks: 5, Description: "Very high volume - check 5 times daily"},
		{MinVolume: 100000, MaxVolume: 999999999, DailyChecks: 10, Description: "Extreme volume - check 10 times daily"},
	}
}

// GetDailyCheckCount returns the number of daily checks based on search volume
func GetDailyCheckCount(searchVolume int) int {
	rules := GetSearchFrequencyRules()
	for _, rule := range rules {
		if searchVolume >= rule.MinVolume && searchVolume < rule.MaxVolume {
			return rule.DailyChecks
		}
	}
	return 1 // default
}

// InitialSearchAttempt represents an individual search during the initial search phase
type InitialSearchAttempt struct {
	ID              uuid.UUID `json:"id" db:"id"`
	TargetKeywordID uuid.UUID `json:"target_keyword_id" db:"target_keyword_id"`
	SearchEngine    string    `json:"search_engine" db:"search_engine"`
	AttemptNumber   int       `json:"attempt_number" db:"attempt_number"`
	Success         bool      `json:"success" db:"success"`
	Position        *int      `json:"position,omitempty" db:"position"`
	ErrorMessage    *string   `json:"error_message,omitempty" db:"error_message"`
	SearchedAt      time.Time `json:"searched_at" db:"searched_at"`
}

// CalculateInitialSearchCount calculates how many searches to perform based on:
// - Base keyword search volume
// - Target position (higher target = more searches needed)
func CalculateInitialSearchCount(baseKeywordVolume, targetPosition int) int {
	// Base searches - proportional to search volume tier
	var baseSearches int
	switch {
	case baseKeywordVolume == 0:
		baseSearches = 10 // No search volume data - minimal searches
	case baseKeywordVolume < 100:
		baseSearches = 25 // Very low volume
	case baseKeywordVolume < 1000:
		baseSearches = 50 // Low volume
	case baseKeywordVolume < 10000:
		baseSearches = 100 // Medium volume
	case baseKeywordVolume < 100000:
		baseSearches = 200 // High volume
	default:
		baseSearches = 300 // Very high volume
	}

	// Position factor - higher positions need more searches
	// Position 1-3: factor 1.0, Position 4-10: factor 1.5, Position 11+: factor 2.0
	var positionFactor float64
	switch {
	case targetPosition <= 3:
		positionFactor = 1.0
	case targetPosition <= 10:
		positionFactor = 1.5
	default:
		positionFactor = 2.0
	}

	// Calculate: base searches * position factor
	count := int(float64(baseSearches) * positionFactor)

	// Ensure minimum and maximum
	if count < 10 {
		count = 10
	}
	if count > 1000 {
		count = 1000
	}

	return count
}
