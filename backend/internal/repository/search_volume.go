package repository

import (
	"context"
	"database/sql"
	"time"

	"keyword-rank-tracker/internal/domain"

	"github.com/jmoiron/sqlx"
)

// SearchVolumeRepository handles search volume cache operations
type SearchVolumeRepository struct {
	db *sqlx.DB
}

func NewSearchVolumeRepository(db *sqlx.DB) *SearchVolumeRepository {
	return &SearchVolumeRepository{db: db}
}

func (r *SearchVolumeRepository) GetCachedVolume(ctx context.Context, keyword string) (*domain.SearchVolumeCache, error) {
	var cache domain.SearchVolumeCache
	query := `SELECT * FROM search_volume_cache WHERE keyword = $1`
	err := r.db.GetContext(ctx, &cache, query, keyword)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &cache, err
}

func (r *SearchVolumeRepository) CacheVolume(ctx context.Context, cache *domain.SearchVolumeCache) error {
	query := `
		INSERT INTO search_volume_cache (id, keyword, monthly_searches, competition, cpc, cached_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (keyword) DO UPDATE SET
			monthly_searches = EXCLUDED.monthly_searches,
			competition = EXCLUDED.competition,
			cpc = EXCLUDED.cpc,
			cached_at = EXCLUDED.cached_at
	`
	_, err := r.db.ExecContext(ctx, query,
		cache.ID,
		cache.Keyword,
		cache.MonthlySearches,
		cache.Competition,
		cache.CPC,
		time.Now(),
	)
	return err
}

func (r *SearchVolumeRepository) GetExpiredCache(ctx context.Context, olderThan time.Duration) ([]domain.SearchVolumeCache, error) {
	var caches []domain.SearchVolumeCache
	query := `SELECT * FROM search_volume_cache WHERE cached_at < $1`
	err := r.db.SelectContext(ctx, &caches, query, time.Now().Add(-olderThan))
	return caches, err
}
