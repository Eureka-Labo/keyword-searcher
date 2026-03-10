package repository

import (
	"context"
	"database/sql"
	"time"

	"keyword-rank-tracker/internal/domain"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

type TargetKeywordRepository struct {
	db *sqlx.DB
}

func NewTargetKeywordRepository(db *sqlx.DB) *TargetKeywordRepository {
	return &TargetKeywordRepository{db: db}
}

// Create creates a new target keyword
func (r *TargetKeywordRepository) Create(ctx context.Context, tk *domain.TargetKeyword) error {
	query := `
		INSERT INTO target_keywords (
			id, group_id, user_id, base_keyword, target_phrase, combined_keyword,
			search_engines, target_position, search_volume, base_keyword_search_volume,
			is_subscribed, subscription_end, daily_check_count,
			initial_search_count, initial_search_completed, initial_search_status,
			is_active, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19)
	`
	_, err := r.db.ExecContext(ctx, query,
		tk.ID, tk.GroupID, tk.UserID, tk.BaseKeyword, tk.TargetPhrase, tk.CombinedKeyword,
		pq.Array(tk.SearchEngines), tk.TargetPosition, tk.SearchVolume, tk.BaseKeywordSearchVolume,
		tk.IsSubscribed, tk.SubscriptionEnd, tk.DailyCheckCount,
		tk.InitialSearchCount, tk.InitialSearchCompleted, tk.InitialSearchStatus,
		tk.IsActive, tk.CreatedAt, tk.UpdatedAt,
	)
	return err
}

// GetByID gets a target keyword by ID
func (r *TargetKeywordRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.TargetKeyword, error) {
	var tk domain.TargetKeyword
	query := `SELECT * FROM target_keywords WHERE id = $1`
	err := r.db.GetContext(ctx, &tk, query, id)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &tk, err
}

// GetByGroupID gets all target keywords for a group
func (r *TargetKeywordRepository) GetByGroupID(ctx context.Context, groupID uuid.UUID) ([]domain.TargetKeyword, error) {
	var keywords []domain.TargetKeyword
	query := `SELECT * FROM target_keywords WHERE group_id = $1 ORDER BY created_at DESC`
	err := r.db.SelectContext(ctx, &keywords, query, groupID)
	return keywords, err
}

// GetByUserID gets all target keywords for a user
func (r *TargetKeywordRepository) GetByUserID(ctx context.Context, userID uuid.UUID) ([]domain.TargetKeyword, error) {
	var keywords []domain.TargetKeyword
	query := `SELECT * FROM target_keywords WHERE user_id = $1 ORDER BY created_at DESC`
	err := r.db.SelectContext(ctx, &keywords, query, userID)
	return keywords, err
}

// GetActiveSubscribed gets all active subscribed target keywords
func (r *TargetKeywordRepository) GetActiveSubscribed(ctx context.Context) ([]domain.TargetKeyword, error) {
	var keywords []domain.TargetKeyword
	query := `
		SELECT * FROM target_keywords 
		WHERE is_active = true 
		AND is_subscribed = true 
		AND (subscription_end IS NULL OR subscription_end > NOW())
		ORDER BY created_at DESC
	`
	err := r.db.SelectContext(ctx, &keywords, query)
	return keywords, err
}

// GetKeywordsNeedingCheck gets target keywords that need to be checked
func (r *TargetKeywordRepository) GetKeywordsNeedingCheck(ctx context.Context) ([]domain.TargetKeyword, error) {
	var keywords []domain.TargetKeyword
	query := `
		SELECT * FROM target_keywords 
		WHERE is_active = true 
		AND is_subscribed = true 
		AND (subscription_end IS NULL OR subscription_end > NOW())
		AND (
			last_checked_at IS NULL 
			OR EXTRACT(EPOCH FROM (NOW() - last_checked_at)) / 3600 >= (24.0 / daily_check_count)
		)
		ORDER BY last_checked_at ASC NULLS FIRST
	`
	err := r.db.SelectContext(ctx, &keywords, query)
	return keywords, err
}

// Update updates a target keyword
func (r *TargetKeywordRepository) Update(ctx context.Context, tk *domain.TargetKeyword) error {
	query := `
		UPDATE target_keywords 
		SET target_phrase = $1, combined_keyword = $2, search_engines = $3, 
		    target_position = $4, search_volume = $5, base_keyword_search_volume = $6,
		    is_subscribed = $7, subscription_end = $8, daily_check_count = $9, 
		    last_checked_at = $10, current_rank = $11, is_active = $12, 
		    initial_search_count = $13, initial_search_completed = $14, initial_search_status = $15,
		    updated_at = $16
		WHERE id = $17
	`
	_, err := r.db.ExecContext(ctx, query,
		tk.TargetPhrase, tk.CombinedKeyword, pq.Array(tk.SearchEngines),
		tk.TargetPosition, tk.SearchVolume, tk.BaseKeywordSearchVolume,
		tk.IsSubscribed, tk.SubscriptionEnd, tk.DailyCheckCount,
		tk.LastCheckedAt, tk.CurrentRank, tk.IsActive,
		tk.InitialSearchCount, tk.InitialSearchCompleted, tk.InitialSearchStatus,
		time.Now(), tk.ID,
	)
	return err
}

// UpdateRank updates the current rank and last checked time
func (r *TargetKeywordRepository) UpdateRank(ctx context.Context, id uuid.UUID, rank *int) error {
	query := `
		UPDATE target_keywords 
		SET current_rank = $1, last_checked_at = $2, updated_at = $3
		WHERE id = $4
	`
	_, err := r.db.ExecContext(ctx, query, rank, time.Now(), time.Now(), id)
	return err
}

// Delete soft deletes a target keyword
func (r *TargetKeywordRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE target_keywords SET is_active = false, updated_at = $1 WHERE id = $2`
	_, err := r.db.ExecContext(ctx, query, time.Now(), id)
	return err
}

// CreateRank creates a rank record
func (r *TargetKeywordRepository) CreateRank(ctx context.Context, rank *domain.TargetKeywordRank) error {
	query := `
		INSERT INTO target_keyword_ranks (
			id, target_keyword_id, search_engine, position, page_title, page_url, checked_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.db.ExecContext(ctx, query,
		rank.ID, rank.TargetKeywordID, rank.SearchEngine, rank.Position,
		rank.PageTitle, rank.PageURL, rank.CheckedAt,
	)
	return err
}

// GetRankHistory gets rank history for a target keyword
func (r *TargetKeywordRepository) GetRankHistory(ctx context.Context, targetKeywordID uuid.UUID, limit int) ([]domain.TargetKeywordRank, error) {
	var ranks []domain.TargetKeywordRank
	query := `
		SELECT * FROM target_keyword_ranks 
		WHERE target_keyword_id = $1 
		ORDER BY checked_at DESC 
		LIMIT $2
	`
	err := r.db.SelectContext(ctx, &ranks, query, targetKeywordID, limit)
	return ranks, err
}

// CreateAutocomplete creates an autocomplete check record
func (r *TargetKeywordRepository) CreateAutocomplete(ctx context.Context, ac *domain.TargetKeywordAutocomplete) error {
	query := `
		INSERT INTO target_keyword_autocomplete (
			id, target_keyword_id, search_engine, base_keyword, combined_keyword,
			appeared_in_suggestions, suggestion_position, all_suggestions, screenshot_path, checked_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	_, err := r.db.ExecContext(ctx, query,
		ac.ID, ac.TargetKeywordID, ac.SearchEngine, ac.BaseKeyword, ac.CombinedKeyword,
		ac.AppearedInSuggestions, ac.SuggestionPosition, pq.Array(ac.AllSuggestions), ac.ScreenshotPath, ac.CheckedAt,
	)
	return err
}

// GetAutocompleteHistory gets autocomplete history for a target keyword
func (r *TargetKeywordRepository) GetAutocompleteHistory(ctx context.Context, targetKeywordID uuid.UUID, limit int) ([]domain.TargetKeywordAutocomplete, error) {
	var history []domain.TargetKeywordAutocomplete
	query := `
		SELECT * FROM target_keyword_autocomplete 
		WHERE target_keyword_id = $1 
		ORDER BY checked_at DESC 
		LIMIT $2
	`
	err := r.db.SelectContext(ctx, &history, query, targetKeywordID, limit)
	return history, err
}

// UpdateAutocompleteStatus updates the autocomplete status for a target keyword
func (r *TargetKeywordRepository) UpdateAutocompleteStatus(ctx context.Context, id uuid.UUID, appeared bool) error {
	query := `
		UPDATE target_keywords 
		SET appeared_in_autocomplete = $1, last_autocomplete_check = $2, updated_at = $3
		WHERE id = $4
	`
	_, err := r.db.ExecContext(ctx, query, appeared, time.Now(), time.Now(), id)
	return err
}

// GetKeywordsNeedingInitialSearch gets target keywords that need initial search
func (r *TargetKeywordRepository) GetKeywordsNeedingInitialSearch(ctx context.Context) ([]domain.TargetKeyword, error) {
	var keywords []domain.TargetKeyword
	query := `
		SELECT * FROM target_keywords 
		WHERE is_active = true 
		AND initial_search_status IN ('pending', 'in_progress')
		AND initial_search_completed < initial_search_count
		ORDER BY created_at ASC
		LIMIT 10
	`
	err := r.db.SelectContext(ctx, &keywords, query)
	return keywords, err
}

// UpdateInitialSearchStatus updates the initial search status
func (r *TargetKeywordRepository) UpdateInitialSearchStatus(ctx context.Context, id uuid.UUID, status string) error {
	query := `
		UPDATE target_keywords 
		SET initial_search_status = $1, updated_at = $2
		WHERE id = $3
	`
	_, err := r.db.ExecContext(ctx, query, status, time.Now(), id)
	return err
}

// IncrementInitialSearchCompleted increments the completed count
func (r *TargetKeywordRepository) IncrementInitialSearchCompleted(ctx context.Context, id uuid.UUID) error {
	query := `
		UPDATE target_keywords 
		SET initial_search_completed = initial_search_completed + 1, updated_at = $1
		WHERE id = $2
	`
	_, err := r.db.ExecContext(ctx, query, time.Now(), id)
	return err
}

// StartInitialSearch marks initial search as started
func (r *TargetKeywordRepository) StartInitialSearch(ctx context.Context, id uuid.UUID) error {
	query := `
		UPDATE target_keywords 
		SET initial_search_status = 'in_progress', initial_search_started_at = $1, updated_at = $1
		WHERE id = $2
	`
	_, err := r.db.ExecContext(ctx, query, time.Now(), id)
	return err
}

// CompleteInitialSearch marks initial search as completed
func (r *TargetKeywordRepository) CompleteInitialSearch(ctx context.Context, id uuid.UUID) error {
	query := `
		UPDATE target_keywords 
		SET initial_search_status = 'completed', initial_search_completed_at = $1, updated_at = $1
		WHERE id = $2
	`
	_, err := r.db.ExecContext(ctx, query, time.Now(), id)
	return err
}

// CompleteInitialSearchIfDone atomically completes initial search only if count matches target
// Returns true if completion was performed, false if not done yet or already completed
func (r *TargetKeywordRepository) CompleteInitialSearchIfDone(ctx context.Context, id uuid.UUID) (bool, error) {
	query := `
		UPDATE target_keywords 
		SET initial_search_status = 'completed', initial_search_completed_at = $1, updated_at = $1
		WHERE id = $2 
		AND initial_search_status != 'completed'
		AND initial_search_completed >= initial_search_count
	`
	result, err := r.db.ExecContext(ctx, query, time.Now(), id)
	if err != nil {
		return false, err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	return rowsAffected > 0, nil
}

// CreateInitialSearchAttempt creates a record of an initial search attempt
func (r *TargetKeywordRepository) CreateInitialSearchAttempt(ctx context.Context, attempt *domain.InitialSearchAttempt) error {
	query := `
		INSERT INTO initial_search_attempts (
			id, target_keyword_id, search_engine, attempt_number, success, position, error_message, searched_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.db.ExecContext(ctx, query,
		attempt.ID, attempt.TargetKeywordID, attempt.SearchEngine, attempt.AttemptNumber,
		attempt.Success, attempt.Position, attempt.ErrorMessage, attempt.SearchedAt,
	)
	return err
}
