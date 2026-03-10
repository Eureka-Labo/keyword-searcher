package repository

import (
	"context"
	"database/sql"
	"time"

	"keyword-rank-tracker/internal/domain"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type SearchTrackingRepository struct {
	db *sqlx.DB
}

func NewSearchTrackingRepository(db *sqlx.DB) *SearchTrackingRepository {
	return &SearchTrackingRepository{db: db}
}

// GetOrCreateTracking gets existing tracking or creates new one
func (r *SearchTrackingRepository) GetOrCreateTracking(ctx context.Context, variationID uuid.UUID) (*domain.SearchTracking, error) {
	var tracking domain.SearchTracking
	query := `SELECT * FROM search_tracking WHERE variation_id = $1`
	err := r.db.GetContext(ctx, &tracking, query, variationID)

	if err == sql.ErrNoRows {
		// Create new tracking record
		tracking = domain.SearchTracking{
			ID:           uuid.New(),
			VariationID:  &variationID,
			SearchCount:  0,
			NextSearchAt: time.Now(),
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}

		insertQuery := `
			INSERT INTO search_tracking (id, variation_id, search_count, next_search_at, daily_search_count, monthly_search_count, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		`
		_, err = r.db.ExecContext(ctx, insertQuery,
			tracking.ID, tracking.VariationID, tracking.SearchCount,
			tracking.NextSearchAt, tracking.DailySearchCount, tracking.MonthlySearchCount,
			tracking.CreatedAt, tracking.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		return &tracking, nil
	}

	if err != nil {
		return nil, err
	}

	return &tracking, nil
}

// UpdateSearchTracking updates tracking after a search
func (r *SearchTrackingRepository) UpdateSearchTracking(ctx context.Context, tracking *domain.SearchTracking) error {
	query := `
		UPDATE search_tracking 
		SET search_count = $1, last_searched_at = $2, next_search_at = $3,
		    daily_search_count = $4, monthly_search_count = $5, updated_at = $6
		WHERE id = $7
	`
	_, err := r.db.ExecContext(ctx, query,
		tracking.SearchCount, tracking.LastSearchedAt, tracking.NextSearchAt,
		tracking.DailySearchCount, tracking.MonthlySearchCount, time.Now(),
		tracking.ID,
	)
	return err
}

// GetOrCreateGroupTracking gets existing tracking or creates new one for a keyword group base keyword
func (r *SearchTrackingRepository) GetOrCreateGroupTracking(ctx context.Context, groupID uuid.UUID, keyword string) (*domain.SearchTracking, error) {
	var tracking domain.SearchTracking
	query := `SELECT * FROM search_tracking WHERE group_id = $1 AND keyword = $2`
	err := r.db.GetContext(ctx, &tracking, query, groupID, keyword)

	if err == sql.ErrNoRows {
		tracking = domain.SearchTracking{
			ID:           uuid.New(),
			GroupID:      &groupID,
			Keyword:      &keyword,
			SearchCount:  0,
			NextSearchAt: time.Now(),
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}

		insertQuery := `
			INSERT INTO search_tracking (id, group_id, keyword, search_count, next_search_at, daily_search_count, monthly_search_count, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		`
		_, err = r.db.ExecContext(ctx, insertQuery,
			tracking.ID, tracking.GroupID, tracking.Keyword, tracking.SearchCount,
			tracking.NextSearchAt, tracking.DailySearchCount, tracking.MonthlySearchCount,
			tracking.CreatedAt, tracking.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		return &tracking, nil
	}

	if err != nil {
		return nil, err
	}

	return &tracking, nil
}

// CreateGroupAttempt records a search attempt for a group base keyword
func (r *SearchTrackingRepository) CreateGroupAttempt(ctx context.Context, sessionID uuid.UUID, groupID uuid.UUID, keyword string, engine string, success bool, resultsCount int, errMsg *string) error {
	query := `
		INSERT INTO search_attempts (id, session_id, group_id, keyword, search_engine, attempted_at, success, error_message, results_count)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err := r.db.ExecContext(ctx, query,
		uuid.New(), sessionID, groupID, keyword, engine,
		time.Now(), success, errMsg, resultsCount,
	)
	return err
}

// GetPendingVariations gets variations that need to be searched (next_search_at <= now)
func (r *SearchTrackingRepository) GetPendingVariations(ctx context.Context, limit int) ([]uuid.UUID, error) {
	var variationIDs []uuid.UUID
	query := `
		SELECT variation_id FROM search_tracking 
		WHERE next_search_at <= NOW()
		ORDER BY next_search_at ASC
		LIMIT $1
	`
	err := r.db.SelectContext(ctx, &variationIDs, query, limit)
	return variationIDs, err
}

// GetPendingVariationsForGroup gets pending variations for a specific group
func (r *SearchTrackingRepository) GetPendingVariationsForGroup(ctx context.Context, groupID uuid.UUID, limit int) ([]uuid.UUID, error) {
	var variationIDs []uuid.UUID
	query := `
		SELECT st.variation_id 
		FROM search_tracking st
		JOIN keyword_variations kv ON st.variation_id = kv.id
		WHERE kv.group_id = $1 
		  AND kv.is_active = true
		  AND st.next_search_at <= NOW()
		ORDER BY st.next_search_at ASC
		LIMIT $2
	`
	err := r.db.SelectContext(ctx, &variationIDs, query, groupID, limit)
	return variationIDs, err
}

// ResetDailyCounts resets daily search counts (should be run daily)
func (r *SearchTrackingRepository) ResetDailyCounts(ctx context.Context) error {
	query := `UPDATE search_tracking SET daily_search_count = 0, updated_at = NOW()`
	_, err := r.db.ExecContext(ctx, query)
	return err
}

// ResetMonthlyCounts resets monthly search counts (should be run monthly)
func (r *SearchTrackingRepository) ResetMonthlyCounts(ctx context.Context) error {
	query := `UPDATE search_tracking SET monthly_search_count = 0, updated_at = NOW()`
	_, err := r.db.ExecContext(ctx, query)
	return err
}

// CreateSession creates a new search session
func (r *SearchTrackingRepository) CreateSession(ctx context.Context, sessionType string, totalKeywords int) (*domain.SearchSession, error) {
	session := &domain.SearchSession{
		ID:            uuid.New(),
		SessionType:   sessionType,
		StartedAt:     time.Now(),
		TotalKeywords: totalKeywords,
		Status:        "running",
		CreatedAt:     time.Now(),
	}

	query := `
		INSERT INTO search_sessions (id, session_type, started_at, total_keywords, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := r.db.ExecContext(ctx, query,
		session.ID, session.SessionType, session.StartedAt,
		session.TotalKeywords, session.Status, session.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return session, nil
}

// UpdateSession updates session progress
func (r *SearchTrackingRepository) UpdateSession(ctx context.Context, session *domain.SearchSession) error {
	query := `
		UPDATE search_sessions 
		SET processed_keywords = $1, status = $2, completed_at = $3, error_message = $4
		WHERE id = $5
	`
	_, err := r.db.ExecContext(ctx, query,
		session.ProcessedKeywords, session.Status, session.CompletedAt,
		session.ErrorMessage, session.ID,
	)
	return err
}

// GetSession gets a session by ID
func (r *SearchTrackingRepository) GetSession(ctx context.Context, id uuid.UUID) (*domain.SearchSession, error) {
	var session domain.SearchSession
	query := `SELECT * FROM search_sessions WHERE id = $1`
	err := r.db.GetContext(ctx, &session, query, id)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &session, err
}

// GetRunningSessions gets all running sessions
func (r *SearchTrackingRepository) GetRunningSessions(ctx context.Context) ([]domain.SearchSession, error) {
	var sessions []domain.SearchSession
	query := `SELECT * FROM search_sessions WHERE status = 'running' ORDER BY started_at DESC`
	err := r.db.SelectContext(ctx, &sessions, query)
	return sessions, err
}

// GetRecentSessions gets recent sessions
func (r *SearchTrackingRepository) GetRecentSessions(ctx context.Context, limit int) ([]domain.SearchSession, error) {
	var sessions []domain.SearchSession
	query := `SELECT * FROM search_sessions ORDER BY created_at DESC LIMIT $1`
	err := r.db.SelectContext(ctx, &sessions, query, limit)
	return sessions, err
}

// CreateAttempt records a search attempt
func (r *SearchTrackingRepository) CreateAttempt(ctx context.Context, attempt *domain.SearchAttempt) error {
	query := `
		INSERT INTO search_attempts (id, session_id, variation_id, search_engine, attempted_at, success, error_message, results_count)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.db.ExecContext(ctx, query,
		attempt.ID, attempt.SessionID, attempt.VariationID, attempt.SearchEngine,
		attempt.AttemptedAt, attempt.Success, attempt.ErrorMessage, attempt.ResultsCount,
	)
	return err
}

// GetAttemptsBySession gets all attempts for a session
func (r *SearchTrackingRepository) GetAttemptsBySession(ctx context.Context, sessionID uuid.UUID) ([]domain.SearchAttempt, error) {
	var attempts []domain.SearchAttempt
	query := `SELECT * FROM search_attempts WHERE session_id = $1 ORDER BY attempted_at DESC`
	err := r.db.SelectContext(ctx, &attempts, query, sessionID)
	return attempts, err
}

// GetAttemptsByGroup gets recent search attempts for a keyword group
func (r *SearchTrackingRepository) GetAttemptsByGroup(ctx context.Context, groupID uuid.UUID, limit int) ([]domain.SearchAttempt, error) {
	var attempts []domain.SearchAttempt
	query := `SELECT * FROM search_attempts WHERE group_id = $1 ORDER BY attempted_at DESC LIMIT $2`
	err := r.db.SelectContext(ctx, &attempts, query, groupID, limit)
	return attempts, err
}

// GetGroupTracking gets tracking info for a keyword group
func (r *SearchTrackingRepository) GetGroupTracking(ctx context.Context, groupID uuid.UUID) ([]domain.SearchTracking, error) {
	var tracking []domain.SearchTracking
	query := `SELECT * FROM search_tracking WHERE group_id = $1 ORDER BY last_searched_at DESC NULLS LAST`
	err := r.db.SelectContext(ctx, &tracking, query, groupID)
	return tracking, err
}

// GetSearchStats gets search statistics
func (r *SearchTrackingRepository) GetSearchStats(ctx context.Context) (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Total searches
	var totalSearches int
	if err := r.db.GetContext(ctx, &totalSearches, `SELECT COALESCE(SUM(search_count), 0) FROM search_tracking`); err != nil {
		return nil, err
	}
	stats["total_searches"] = totalSearches

	// Today's searches
	var todaySearches int
	if err := r.db.GetContext(ctx, &todaySearches, `SELECT COALESCE(SUM(daily_search_count), 0) FROM search_tracking`); err != nil {
		return nil, err
	}
	stats["today_searches"] = todaySearches

	// This month's searches
	var monthSearches int
	if err := r.db.GetContext(ctx, &monthSearches, `SELECT COALESCE(SUM(monthly_search_count), 0) FROM search_tracking`); err != nil {
		return nil, err
	}
	stats["month_searches"] = monthSearches

	// Pending searches
	var pendingCount int
	if err := r.db.GetContext(ctx, &pendingCount, `SELECT COUNT(*) FROM search_tracking WHERE next_search_at <= NOW()`); err != nil {
		return nil, err
	}
	stats["pending_searches"] = pendingCount

	return stats, nil
}
