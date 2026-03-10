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

type KeywordGroupRepository struct {
	db *sqlx.DB
}

func NewKeywordGroupRepository(db *sqlx.DB) *KeywordGroupRepository {
	return &KeywordGroupRepository{db: db}
}

// Create creates a new keyword group
func (r *KeywordGroupRepository) Create(ctx context.Context, group *domain.KeywordGroup) error {
	query := `
		INSERT INTO keyword_groups (id, user_id, base_keyword, search_engines, search_volume, last_volume_check, target_position, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	_, err := r.db.ExecContext(ctx, query,
		group.ID,
		group.UserID,
		group.BaseKeyword,
		pq.Array(group.SearchEngines),
		group.SearchVolume,
		group.LastVolumeCheck,
		group.TargetPosition,
		group.IsActive,
		group.CreatedAt,
		group.UpdatedAt,
	)
	return err
}

// GetByID gets a keyword group by ID with variations
func (r *KeywordGroupRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.KeywordGroup, error) {
	var group domain.KeywordGroup
	query := `SELECT * FROM keyword_groups WHERE id = $1`
	err := r.db.GetContext(ctx, &group, query, id)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	// Load variations
	variations, err := r.GetVariationsByGroupID(ctx, id)
	if err != nil {
		return nil, err
	}
	group.Variations = variations

	return &group, nil
}

// GetByUserID gets all keyword groups for a user
func (r *KeywordGroupRepository) GetByUserID(ctx context.Context, userID uuid.UUID) ([]domain.KeywordGroup, error) {
	var groups []domain.KeywordGroup
	query := `SELECT * FROM keyword_groups WHERE user_id = $1 ORDER BY created_at DESC`
	err := r.db.SelectContext(ctx, &groups, query, userID)
	if err != nil {
		return nil, err
	}

	// Load variations for each group
	for i := range groups {
		variations, err := r.GetVariationsByGroupID(ctx, groups[i].ID)
		if err != nil {
			return nil, err
		}
		groups[i].Variations = variations
	}

	return groups, nil
}

// GetActiveGroups gets all active keyword groups
func (r *KeywordGroupRepository) GetActiveGroups(ctx context.Context) ([]domain.KeywordGroup, error) {
	var groups []domain.KeywordGroup
	query := `SELECT * FROM keyword_groups WHERE is_active = true`
	err := r.db.SelectContext(ctx, &groups, query)
	if err != nil {
		return nil, err
	}

	// Load variations for each group
	for i := range groups {
		variations, err := r.GetActiveVariationsByGroupID(ctx, groups[i].ID)
		if err != nil {
			return nil, err
		}
		groups[i].Variations = variations
	}

	return groups, nil
}

// Update updates a keyword group
func (r *KeywordGroupRepository) Update(ctx context.Context, group *domain.KeywordGroup) error {
	query := `
		UPDATE keyword_groups 
		SET base_keyword = $1, search_engines = $2, search_volume = $3, last_volume_check = $4,
		    target_position = $5, is_active = $6, updated_at = $7
		WHERE id = $8
	`
	_, err := r.db.ExecContext(ctx, query,
		group.BaseKeyword,
		pq.Array(group.SearchEngines),
		group.SearchVolume,
		group.LastVolumeCheck,
		group.TargetPosition,
		group.IsActive,
		time.Now(),
		group.ID,
	)
	return err
}

// Delete soft deletes a keyword group
func (r *KeywordGroupRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE keyword_groups SET is_active = false, updated_at = $1 WHERE id = $2`
	_, err := r.db.ExecContext(ctx, query, time.Now(), id)
	return err
}

// CreateVariation creates a new keyword variation
func (r *KeywordGroupRepository) CreateVariation(ctx context.Context, variation *domain.KeywordVariation) error {
	query := `
		INSERT INTO keyword_variations (id, group_id, additional_keyword, combined_keyword, is_active, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := r.db.ExecContext(ctx, query,
		variation.ID,
		variation.GroupID,
		variation.AdditionalKeyword,
		variation.CombinedKeyword,
		variation.IsActive,
		variation.CreatedAt,
	)
	return err
}

// GetVariationsByGroupID gets all variations for a group
func (r *KeywordGroupRepository) GetVariationsByGroupID(ctx context.Context, groupID uuid.UUID) ([]domain.KeywordVariation, error) {
	var variations []domain.KeywordVariation
	query := `SELECT * FROM keyword_variations WHERE group_id = $1 ORDER BY created_at DESC`
	err := r.db.SelectContext(ctx, &variations, query, groupID)
	return variations, err
}

// GetActiveVariationsByGroupID gets active variations for a group
func (r *KeywordGroupRepository) GetActiveVariationsByGroupID(ctx context.Context, groupID uuid.UUID) ([]domain.KeywordVariation, error) {
	var variations []domain.KeywordVariation
	query := `SELECT * FROM keyword_variations WHERE group_id = $1 AND is_active = true ORDER BY created_at DESC`
	err := r.db.SelectContext(ctx, &variations, query, groupID)
	return variations, err
}

// UpdateVariation updates a variation
func (r *KeywordGroupRepository) UpdateVariation(ctx context.Context, variation *domain.KeywordVariation) error {
	query := `
		UPDATE keyword_variations 
		SET additional_keyword = $1, combined_keyword = $2, is_active = $3
		WHERE id = $4
	`
	_, err := r.db.ExecContext(ctx, query,
		variation.AdditionalKeyword,
		variation.CombinedKeyword,
		variation.IsActive,
		variation.ID,
	)
	return err
}

// DeleteVariation soft deletes a variation
func (r *KeywordGroupRepository) DeleteVariation(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE keyword_variations SET is_active = false WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

// CreateRanking creates a new ranking record
func (r *KeywordGroupRepository) CreateRanking(ctx context.Context, ranking *domain.Ranking) error {
	query := `
		INSERT INTO rankings (id, variation_id, search_engine, position, page_title, page_url, checked_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.db.ExecContext(ctx, query,
		ranking.ID,
		ranking.VariationID,
		ranking.SearchEngine,
		ranking.Position,
		ranking.PageTitle,
		ranking.PageURL,
		ranking.CheckedAt,
	)
	return err
}

// GetRankingsByVariationID gets rankings for a variation
func (r *KeywordGroupRepository) GetRankingsByVariationID(ctx context.Context, variationID uuid.UUID, limit int) ([]domain.Ranking, error) {
	var rankings []domain.Ranking
	query := `SELECT * FROM rankings WHERE variation_id = $1 ORDER BY checked_at DESC LIMIT $2`
	err := r.db.SelectContext(ctx, &rankings, query, variationID, limit)
	return rankings, err
}
