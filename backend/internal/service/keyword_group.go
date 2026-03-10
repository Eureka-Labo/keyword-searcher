package service

import (
	"context"
	"fmt"
	"log"
	"time"

	"keyword-rank-tracker/internal/domain"
	"keyword-rank-tracker/internal/repository"
	dataforseo "keyword-rank-tracker/pkg/dataforseo"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

type KeywordGroupService struct {
	groupRepo         *repository.KeywordGroupRepository
	volumeHistoryRepo *repository.SearchVolumeHistoryRepository
	dataforseoClient  *dataforseo.DataForSEOClient
}

func NewKeywordGroupService(
	groupRepo *repository.KeywordGroupRepository,
	volumeHistoryRepo *repository.SearchVolumeHistoryRepository,
	dataforseoClient *dataforseo.DataForSEOClient,
) *KeywordGroupService {
	return &KeywordGroupService{
		groupRepo:         groupRepo,
		volumeHistoryRepo: volumeHistoryRepo,
		dataforseoClient:  dataforseoClient,
	}
}

// fetchSearchVolume fetches search volume from DataForSEO API
func (s *KeywordGroupService) fetchSearchVolume(ctx context.Context, baseKeyword string) (*domain.SearchVolumeHistory, error) {
	if s.dataforseoClient == nil {
		return nil, fmt.Errorf("DataForSEO client not available")
	}

	volume, err := s.dataforseoClient.GetSearchVolumeForKeyword(ctx, baseKeyword)
	if err != nil {
		return nil, err
	}

	volumeInt := int(volume.MonthlySearches)
	history := &domain.SearchVolumeHistory{
		ID:           uuid.New(),
		BaseKeyword:  baseKeyword,
		SearchVolume: volumeInt,
		RecordedAt:   time.Now(),
		Source:       "dataforseo",
	}

	return history, nil
}

// CreateGroup creates a new keyword group with base keyword and fetches search volume
func (s *KeywordGroupService) CreateGroup(ctx context.Context, userID uuid.UUID, baseKeyword string, searchEngines []string, targetPosition int) (*domain.KeywordGroup, error) {
	group := &domain.KeywordGroup{
		ID:             uuid.New(),
		UserID:         userID,
		BaseKeyword:    baseKeyword,
		SearchEngines:  pq.StringArray(searchEngines),
		TargetPosition: targetPosition,
		IsActive:       true,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	// Fetch search volume if DataForSEO is available
	if s.dataforseoClient != nil {
		history, err := s.fetchSearchVolume(ctx, baseKeyword)
		if err != nil {
			log.Printf("⚠️  Failed to fetch search volume for '%s': %v", baseKeyword, err)
		} else {
			group.SearchVolume = &history.SearchVolume
			now := time.Now()
			group.LastVolumeCheck = &now

			// Record in history
			if err := s.volumeHistoryRepo.RecordSearchVolume(ctx, history); err != nil {
				log.Printf("⚠️  Failed to record search volume history: %v", err)
			}
		}
	}

	if err := s.groupRepo.Create(ctx, group); err != nil {
		return nil, err
	}

	return group, nil
}

// UpdateSearchVolume updates search volume for a group
func (s *KeywordGroupService) UpdateSearchVolume(ctx context.Context, groupID uuid.UUID, userID uuid.UUID) error {
	group, err := s.groupRepo.GetByID(ctx, groupID)
	if err != nil {
		return err
	}
	if group == nil || group.UserID != userID {
		return fmt.Errorf("group not found")
	}

	if s.dataforseoClient == nil {
		return fmt.Errorf("DataForSEO client not available")
	}

	history, err := s.fetchSearchVolume(ctx, group.BaseKeyword)
	if err != nil {
		return fmt.Errorf("failed to fetch search volume: %v", err)
	}

	// Update group
	group.SearchVolume = &history.SearchVolume
	now := time.Now()
	group.LastVolumeCheck = &now

	if err := s.groupRepo.Update(ctx, group); err != nil {
		return err
	}

	// Record in history
	if err := s.volumeHistoryRepo.RecordSearchVolume(ctx, history); err != nil {
		log.Printf("⚠️  Failed to record search volume history: %v", err)
	}

	return nil
}

// RefreshAllSearchVolumes updates search volumes for all groups (called by scheduled job)
func (s *KeywordGroupService) RefreshAllSearchVolumes(ctx context.Context) error {
	if s.dataforseoClient == nil {
		return fmt.Errorf("DataForSEO client not available")
	}

	// Get all base keywords
	keywords, err := s.volumeHistoryRepo.GetAllBaseKeywords(ctx)
	if err != nil {
		return err
	}

	log.Printf("🔄 Refreshing search volumes for %d keywords\n", len(keywords))

	for _, keyword := range keywords {
		history, err := s.fetchSearchVolume(ctx, keyword)
		if err != nil {
			log.Printf("  ❌ Failed to fetch volume for '%s': %v\n", keyword, err)
			continue
		}

		// Record in history
		if err := s.volumeHistoryRepo.RecordSearchVolume(ctx, history); err != nil {
			log.Printf("  ⚠️  Failed to record history for '%s': %v\n", keyword, err)
		}

		// Update the group
		groups, err := s.groupRepo.GetActiveGroups(ctx)
		if err != nil {
			continue
		}

		for _, group := range groups {
			if group.BaseKeyword == keyword {
				group.SearchVolume = &history.SearchVolume
				now := time.Now()
				group.LastVolumeCheck = &now
				s.groupRepo.Update(ctx, &group)
				break
			}
		}

		log.Printf("  ✅ Updated '%s': %d searches/month\n", keyword, history.SearchVolume)
		time.Sleep(1 * time.Second) // Rate limiting
	}

	return nil
}

// GetSearchVolumeHistory returns search volume history for a keyword
func (s *KeywordGroupService) GetSearchVolumeHistory(ctx context.Context, baseKeyword string, limit int) ([]domain.SearchVolumeHistory, error) {
	return s.volumeHistoryRepo.GetVolumeHistory(ctx, baseKeyword, limit)
}

// GetSearchVolumeTrend returns trend analysis for a keyword
func (s *KeywordGroupService) GetSearchVolumeTrend(ctx context.Context, baseKeyword string) (map[string]interface{}, error) {
	return s.volumeHistoryRepo.GetVolumeTrend(ctx, baseKeyword)
}

// GetUserGroups gets all keyword groups for a user
func (s *KeywordGroupService) GetUserGroups(ctx context.Context, userID uuid.UUID) ([]domain.KeywordGroup, error) {
	return s.groupRepo.GetByUserID(ctx, userID)
}

// GetGroup gets a single keyword group by ID
func (s *KeywordGroupService) GetGroup(ctx context.Context, id uuid.UUID, userID uuid.UUID) (*domain.KeywordGroup, error) {
	group, err := s.groupRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if group == nil || group.UserID != userID {
		return nil, nil
	}
	return group, nil
}

// UpdateGroup updates a keyword group
func (s *KeywordGroupService) UpdateGroup(ctx context.Context, id uuid.UUID, userID uuid.UUID, baseKeyword string, searchEngines []string, targetPosition int, isActive bool) error {
	group, err := s.groupRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if group == nil || group.UserID != userID {
		return fmt.Errorf("group not found")
	}

	// If base keyword changed, fetch new search volume
	if group.BaseKeyword != baseKeyword && s.dataforseoClient != nil {
		history, err := s.fetchSearchVolume(ctx, baseKeyword)
		if err != nil {
			log.Printf("⚠️  Failed to fetch search volume for '%s': %v", baseKeyword, err)
		} else {
			group.SearchVolume = &history.SearchVolume
			now := time.Now()
			group.LastVolumeCheck = &now

			if err := s.volumeHistoryRepo.RecordSearchVolume(ctx, history); err != nil {
				log.Printf("⚠️  Failed to record search volume history: %v", err)
			}
		}
	}

	group.BaseKeyword = baseKeyword
	group.SearchEngines = pq.StringArray(searchEngines)
	group.TargetPosition = targetPosition
	group.IsActive = isActive
	group.UpdatedAt = time.Now()

	return s.groupRepo.Update(ctx, group)
}

// DeleteGroup soft deletes a keyword group
func (s *KeywordGroupService) DeleteGroup(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	group, err := s.groupRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if group == nil || group.UserID != userID {
		return fmt.Errorf("group not found")
	}

	return s.groupRepo.Delete(ctx, id)
}

// AddVariation adds a new variation to a group
func (s *KeywordGroupService) AddVariation(ctx context.Context, groupID uuid.UUID, userID uuid.UUID, additionalKeyword string) (*domain.KeywordVariation, error) {
	group, err := s.groupRepo.GetByID(ctx, groupID)
	if err != nil {
		return nil, err
	}
	if group == nil || group.UserID != userID {
		return nil, fmt.Errorf("group not found")
	}

	combinedKeyword := fmt.Sprintf("%s %s", group.BaseKeyword, additionalKeyword)

	variation := &domain.KeywordVariation{
		ID:                uuid.New(),
		GroupID:           groupID,
		AdditionalKeyword: additionalKeyword,
		CombinedKeyword:   combinedKeyword,
		IsActive:          true,
		CreatedAt:         time.Now(),
	}

	if err := s.groupRepo.CreateVariation(ctx, variation); err != nil {
		return nil, err
	}

	return variation, nil
}

// UpdateVariation updates a variation
func (s *KeywordGroupService) UpdateVariation(ctx context.Context, variationID uuid.UUID, userID uuid.UUID, additionalKeyword string) error {
	groups, err := s.groupRepo.GetByUserID(ctx, userID)
	if err != nil {
		return err
	}

	var variation *domain.KeywordVariation
	var group *domain.KeywordGroup
	for _, g := range groups {
		for _, v := range g.Variations {
			if v.ID == variationID {
				variation = &v
				group = &g
				break
			}
		}
		if variation != nil {
			break
		}
	}

	if variation == nil {
		return fmt.Errorf("variation not found")
	}

	variation.AdditionalKeyword = additionalKeyword
	variation.CombinedKeyword = fmt.Sprintf("%s %s", group.BaseKeyword, additionalKeyword)

	return s.groupRepo.UpdateVariation(ctx, variation)
}

// DeleteVariation soft deletes a variation
func (s *KeywordGroupService) DeleteVariation(ctx context.Context, variationID uuid.UUID, userID uuid.UUID) error {
	groups, err := s.groupRepo.GetByUserID(ctx, userID)
	if err != nil {
		return err
	}

	found := false
	for _, g := range groups {
		for _, v := range g.Variations {
			if v.ID == variationID {
				found = true
				break
			}
		}
		if found {
			break
		}
	}

	if !found {
		return fmt.Errorf("variation not found")
	}

	return s.groupRepo.DeleteVariation(ctx, variationID)
}

// GetRankings gets rankings for a variation
func (s *KeywordGroupService) GetRankings(ctx context.Context, variationID uuid.UUID, userID uuid.UUID, limit int) ([]domain.Ranking, error) {
	groups, err := s.groupRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	found := false
	for _, g := range groups {
		for _, v := range g.Variations {
			if v.ID == variationID {
				found = true
				break
			}
		}
		if found {
			break
		}
	}

	if !found {
		return nil, fmt.Errorf("variation not found")
	}

	return s.groupRepo.GetRankingsByVariationID(ctx, variationID, limit)
}
