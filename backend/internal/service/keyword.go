package service

import (
	"context"
	"time"

	"keyword-rank-tracker/internal/domain"
	"keyword-rank-tracker/internal/repository"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

type KeywordService struct {
	keywordRepo *repository.KeywordRepository
}

func NewKeywordService(keywordRepo *repository.KeywordRepository) *KeywordService {
	return &KeywordService{keywordRepo: keywordRepo}
}

func (s *KeywordService) CreateKeyword(ctx context.Context, userID uuid.UUID, keyword string, searchEngines []string, targetPosition int) (*domain.Keyword, error) {
	kw := &domain.Keyword{
		UserID:         userID,
		Keyword:        keyword,
		SearchEngines:  pq.StringArray(searchEngines),
		TargetPosition: targetPosition,
		IsActive:       true,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if err := s.keywordRepo.Create(ctx, kw); err != nil {
		return nil, err
	}

	return kw, nil
}

func (s *KeywordService) GetUserKeywords(ctx context.Context, userID uuid.UUID) ([]domain.Keyword, error) {
	return s.keywordRepo.GetByUserID(ctx, userID)
}

func (s *KeywordService) GetKeyword(ctx context.Context, id uuid.UUID, userID uuid.UUID) (*domain.Keyword, error) {
	keyword, err := s.keywordRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if keyword == nil || keyword.UserID != userID {
		return nil, nil
	}
	return keyword, nil
}

func (s *KeywordService) UpdateKeyword(ctx context.Context, id uuid.UUID, userID uuid.UUID, keyword string, searchEngines []string, targetPosition int, isActive bool) error {
	existing, err := s.keywordRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if existing == nil || existing.UserID != userID {
		return nil
	}

	existing.Keyword = keyword
	existing.SearchEngines = pq.StringArray(searchEngines)
	existing.TargetPosition = targetPosition
	existing.IsActive = isActive
	existing.UpdatedAt = time.Now()

	return s.keywordRepo.Update(ctx, existing)
}

func (s *KeywordService) DeleteKeyword(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	existing, err := s.keywordRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if existing == nil || existing.UserID != userID {
		return nil
	}

	return s.keywordRepo.Delete(ctx, id)
}

func (s *KeywordService) GetRankings(ctx context.Context, keywordID uuid.UUID, userID uuid.UUID, limit int) ([]domain.Ranking, error) {
	keyword, err := s.keywordRepo.GetByID(ctx, keywordID)
	if err != nil {
		return nil, err
	}
	if keyword == nil || keyword.UserID != userID {
		return nil, nil
	}

	return s.keywordRepo.GetRankingsByKeywordID(ctx, keywordID, limit)
}
