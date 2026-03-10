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

type KeywordRepository struct {
	db *sqlx.DB
}

func NewKeywordRepository(db *sqlx.DB) *KeywordRepository {
	return &KeywordRepository{db: db}
}

func (r *KeywordRepository) Create(ctx context.Context, keyword *domain.Keyword) error {
	query := `
		INSERT INTO keywords (id, user_id, keyword, search_engines, target_url, target_position, is_active, search_volume, last_volume_check, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`
	_, err := r.db.ExecContext(ctx, query,
		keyword.ID,
		keyword.UserID,
		keyword.Keyword,
		pq.Array(keyword.SearchEngines),
		keyword.TargetURL,
		keyword.TargetPosition,
		keyword.IsActive,
		keyword.SearchVolume,
		keyword.LastVolumeCheck,
		keyword.CreatedAt,
		keyword.UpdatedAt,
	)
	return err
}

func (r *KeywordRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Keyword, error) {
	var keyword domain.Keyword
	query := `SELECT * FROM keywords WHERE id = $1`
	err := r.db.GetContext(ctx, &keyword, query, id)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &keyword, nil
}

func (r *KeywordRepository) GetByUserID(ctx context.Context, userID uuid.UUID) ([]domain.Keyword, error) {
	var keywords []domain.Keyword
	query := `SELECT * FROM keywords WHERE user_id = $1 ORDER BY created_at DESC`
	err := r.db.SelectContext(ctx, &keywords, query, userID)
	return keywords, err
}

func (r *KeywordRepository) GetActiveKeywords(ctx context.Context) ([]domain.Keyword, error) {
	var keywords []domain.Keyword
	query := `SELECT * FROM keywords WHERE is_active = true`
	err := r.db.SelectContext(ctx, &keywords, query)
	return keywords, err
}

func (r *KeywordRepository) Update(ctx context.Context, keyword *domain.Keyword) error {
	query := `
		UPDATE keywords 
		SET keyword = $1, search_engines = $2, target_position = $3, is_active = $4, 
		    search_volume = $5, last_volume_check = $6, updated_at = $7
		WHERE id = $8
	`
	_, err := r.db.ExecContext(ctx, query,
		keyword.Keyword,
		pq.Array(keyword.SearchEngines),
		keyword.TargetPosition,
		keyword.IsActive,
		keyword.SearchVolume,
		keyword.LastVolumeCheck,
		time.Now(),
		keyword.ID,
	)
	return err
}

func (r *KeywordRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE keywords SET is_active = false, updated_at = $1 WHERE id = $2`
	_, err := r.db.ExecContext(ctx, query, time.Now(), id)
	return err
}

func (r *KeywordRepository) CreateRanking(ctx context.Context, ranking *domain.Ranking) error {
	query := `
		INSERT INTO rankings (id, keyword_id, search_engine, position, page_title, page_url, checked_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.db.ExecContext(ctx, query,
		ranking.ID,
		ranking.KeywordID,
		ranking.SearchEngine,
		ranking.Position,
		ranking.PageTitle,
		ranking.PageURL,
		ranking.CheckedAt,
	)
	return err
}

func (r *KeywordRepository) GetRankingsByKeywordID(ctx context.Context, keywordID uuid.UUID, limit int) ([]domain.Ranking, error) {
	var rankings []domain.Ranking
	query := `SELECT * FROM rankings WHERE keyword_id = $1 ORDER BY checked_at DESC LIMIT $2`
	err := r.db.SelectContext(ctx, &rankings, query, keywordID, limit)
	return rankings, err
}
