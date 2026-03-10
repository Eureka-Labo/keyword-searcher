package repository

import (
	"context"
	"time"

	"keyword-rank-tracker/internal/domain"

	"github.com/jmoiron/sqlx"
)

type SearchVolumeHistoryRepository struct {
	db *sqlx.DB
}

func NewSearchVolumeHistoryRepository(db *sqlx.DB) *SearchVolumeHistoryRepository {
	return &SearchVolumeHistoryRepository{db: db}
}

// RecordSearchVolume records a new search volume data point
func (r *SearchVolumeHistoryRepository) RecordSearchVolume(ctx context.Context, history *domain.SearchVolumeHistory) error {
	query := `
		INSERT INTO search_volume_history (id, base_keyword, search_volume, monthly_searches, competition, cpc, recorded_at, source)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.db.ExecContext(ctx, query,
		history.ID, history.BaseKeyword, history.SearchVolume,
		history.MonthlySearches, history.Competition, history.CPC,
		history.RecordedAt, history.Source,
	)
	return err
}

// GetVolumeHistory gets search volume history for a keyword
func (r *SearchVolumeHistoryRepository) GetVolumeHistory(ctx context.Context, baseKeyword string, limit int) ([]domain.SearchVolumeHistory, error) {
	var history []domain.SearchVolumeHistory
	query := `
		SELECT * FROM search_volume_history 
		WHERE base_keyword = $1 
		ORDER BY recorded_at DESC 
		LIMIT $2
	`
	err := r.db.SelectContext(ctx, &history, query, baseKeyword, limit)
	return history, err
}

// GetLatestVolume gets the most recent search volume for a keyword
func (r *SearchVolumeHistoryRepository) GetLatestVolume(ctx context.Context, baseKeyword string) (*domain.SearchVolumeHistory, error) {
	var history domain.SearchVolumeHistory
	query := `
		SELECT * FROM search_volume_history 
		WHERE base_keyword = $1 
		ORDER BY recorded_at DESC 
		LIMIT 1
	`
	err := r.db.GetContext(ctx, &history, query, baseKeyword)
	if err != nil {
		return nil, err
	}
	return &history, nil
}

// GetVolumeTrend calculates trend (increasing/decreasing/stable) for a keyword
func (r *SearchVolumeHistoryRepository) GetVolumeTrend(ctx context.Context, baseKeyword string) (map[string]interface{}, error) {
	// Get first and last records from last 30 days
	query := `
		SELECT 
			(SELECT search_volume FROM search_volume_history 
			 WHERE base_keyword = $1 AND recorded_at > NOW() - INTERVAL '30 days'
			 ORDER BY recorded_at ASC LIMIT 1) as oldest_volume,
			(SELECT search_volume FROM search_volume_history 
			 WHERE base_keyword = $1
			 ORDER BY recorded_at DESC LIMIT 1) as latest_volume,
			(SELECT COUNT(*) FROM search_volume_history 
			 WHERE base_keyword = $1 AND recorded_at > NOW() - INTERVAL '30 days') as data_points
	`

	var result struct {
		OldestVolume *int `db:"oldest_volume"`
		LatestVolume *int `db:"latest_volume"`
		DataPoints   int  `db:"data_points"`
	}

	err := r.db.GetContext(ctx, &result, query, baseKeyword)
	if err != nil {
		return nil, err
	}

	if result.OldestVolume == nil || result.LatestVolume == nil {
		return map[string]interface{}{
			"trend":       "unknown",
			"change":      0,
			"change_pct":  0,
			"data_points": result.DataPoints,
		}, nil
	}

	change := *result.LatestVolume - *result.OldestVolume
	changePct := 0.0
	if *result.OldestVolume > 0 {
		changePct = float64(change) / float64(*result.OldestVolume) * 100
	}

	trend := "stable"
	if changePct > 10 {
		trend = "increasing"
	} else if changePct < -10 {
		trend = "decreasing"
	}

	return map[string]interface{}{
		"trend":       trend,
		"change":      change,
		"change_pct":  changePct,
		"data_points": result.DataPoints,
		"oldest":      *result.OldestVolume,
		"latest":      *result.LatestVolume,
	}, nil
}

// GetKeywordsNeedingUpdate returns keywords that haven't been updated recently
func (r *SearchVolumeHistoryRepository) GetKeywordsNeedingUpdate(ctx context.Context, olderThan time.Duration) ([]string, error) {
	var keywords []string
	query := `
		SELECT DISTINCT base_keyword 
		FROM keyword_groups 
		WHERE last_volume_check IS NULL 
		   OR last_volume_check < NOW() - $1::INTERVAL
		ORDER BY base_keyword
	`
	err := r.db.SelectContext(ctx, &keywords, query, olderThan.Hours()/24)
	return keywords, err
}

// GetAllBaseKeywords returns all unique base keywords
func (r *SearchVolumeHistoryRepository) GetAllBaseKeywords(ctx context.Context) ([]string, error) {
	var keywords []string
	query := `SELECT DISTINCT base_keyword FROM keyword_groups WHERE is_active = true ORDER BY base_keyword`
	err := r.db.SelectContext(ctx, &keywords, query)
	return keywords, err
}
