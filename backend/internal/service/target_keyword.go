package service

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"keyword-rank-tracker/internal/domain"
	"keyword-rank-tracker/internal/repository"
	"keyword-rank-tracker/internal/scraper"
	dataforseo "keyword-rank-tracker/pkg/dataforseo"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

type TargetKeywordService struct {
	targetRepo       *repository.TargetKeywordRepository
	groupRepo        *repository.KeywordGroupRepository
	dataforseoClient *dataforseo.DataForSEOClient
}

func NewTargetKeywordService(
	targetRepo *repository.TargetKeywordRepository,
	groupRepo *repository.KeywordGroupRepository,
	dataforseoClient *dataforseo.DataForSEOClient,
) *TargetKeywordService {
	return &TargetKeywordService{
		targetRepo:       targetRepo,
		groupRepo:        groupRepo,
		dataforseoClient: dataforseoClient,
	}
}

// CreateTargetKeyword creates a new target keyword
func (s *TargetKeywordService) CreateTargetKeyword(
	ctx context.Context,
	userID uuid.UUID,
	groupID uuid.UUID,
	targetPhrase string,
	searchEngines []string,
	targetPosition int,
	customDailyCheckCount *int,
) (*domain.TargetKeyword, error) {
	// Get the keyword group to get base keyword and search volume
	group, err := s.groupRepo.GetByID(ctx, groupID)
	if err != nil {
		return nil, fmt.Errorf("failed to get keyword group: %w", err)
	}
	if group == nil {
		return nil, fmt.Errorf("keyword group not found")
	}
	if group.UserID != userID {
		return nil, fmt.Errorf("unauthorized")
	}

	// Combine keywords
	combinedKeyword := strings.TrimSpace(group.BaseKeyword + " " + targetPhrase)

	// Fetch search volume for combined keyword
	var searchVolume int
	if s.dataforseoClient != nil {
		volume, err := s.dataforseoClient.GetSearchVolumeForKeyword(ctx, combinedKeyword)
		if err != nil {
			log.Printf("⚠️ Failed to fetch search volume for '%s': %v", combinedKeyword, err)
			// Use base keyword volume as fallback
			if group.SearchVolume != nil {
				searchVolume = *group.SearchVolume
			}
		} else {
			searchVolume = int(volume.MonthlySearches)
		}
	} else if group.SearchVolume != nil {
		searchVolume = *group.SearchVolume
	}

	// Calculate daily check count based on search volume, or use custom value if provided
	var dailyCheckCount int
	if customDailyCheckCount != nil && *customDailyCheckCount > 0 {
		dailyCheckCount = *customDailyCheckCount
	} else {
		dailyCheckCount = domain.GetDailyCheckCount(searchVolume)
	}

	// Get base keyword search volume
	baseKeywordVolume := 0
	if group.SearchVolume != nil {
		baseKeywordVolume = *group.SearchVolume
	}

	// Calculate initial search count based on base keyword volume and target position
	initialSearchCount := domain.CalculateInitialSearchCount(baseKeywordVolume, targetPosition)

	tk := &domain.TargetKeyword{
		ID:                      uuid.New(),
		GroupID:                 groupID,
		UserID:                  userID,
		BaseKeyword:             group.BaseKeyword,
		TargetPhrase:            targetPhrase,
		CombinedKeyword:         combinedKeyword,
		SearchEngines:           pq.StringArray(searchEngines),
		TargetPosition:          targetPosition,
		SearchVolume:            searchVolume,
		BaseKeywordSearchVolume: baseKeywordVolume,
		IsSubscribed:            false, // User needs to subscribe after creation
		DailyCheckCount:         dailyCheckCount,
		InitialSearchCount:      initialSearchCount,
		InitialSearchCompleted:  0,
		InitialSearchStatus:     "pending",
		IsActive:                true,
		CreatedAt:               time.Now(),
		UpdatedAt:               time.Now(),
	}

	if err := s.targetRepo.Create(ctx, tk); err != nil {
		return nil, fmt.Errorf("failed to create target keyword: %w", err)
	}

	return tk, nil
}

// GetTargetKeyword gets a target keyword by ID
func (s *TargetKeywordService) GetTargetKeyword(ctx context.Context, id uuid.UUID, userID uuid.UUID) (*domain.TargetKeyword, error) {
	tk, err := s.targetRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if tk == nil || tk.UserID != userID {
		return nil, nil
	}
	return tk, nil
}

// GetTargetKeywordByID gets a target keyword by ID without user validation (for internal/worker use)
func (s *TargetKeywordService) GetTargetKeywordByID(ctx context.Context, id uuid.UUID) (*domain.TargetKeyword, error) {
	return s.targetRepo.GetByID(ctx, id)
}

// GetTargetKeywordsByGroup gets all target keywords for a group
func (s *TargetKeywordService) GetTargetKeywordsByGroup(ctx context.Context, groupID uuid.UUID, userID uuid.UUID) ([]domain.TargetKeyword, error) {
	// Verify user owns the group
	group, err := s.groupRepo.GetByID(ctx, groupID)
	if err != nil {
		return nil, err
	}
	if group == nil || group.UserID != userID {
		return nil, fmt.Errorf("unauthorized")
	}

	return s.targetRepo.GetByGroupID(ctx, groupID)
}

// GetUserTargetKeywords gets all target keywords for a user
func (s *TargetKeywordService) GetUserTargetKeywords(ctx context.Context, userID uuid.UUID) ([]domain.TargetKeyword, error) {
	return s.targetRepo.GetByUserID(ctx, userID)
}

// UpdateTargetKeyword updates a target keyword
func (s *TargetKeywordService) UpdateTargetKeyword(
	ctx context.Context,
	id uuid.UUID,
	userID uuid.UUID,
	targetPhrase string,
	searchEngines []string,
	targetPosition int,
	isActive bool,
	customDailyCheckCount *int,
) error {
	tk, err := s.targetRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if tk == nil || tk.UserID != userID {
		return fmt.Errorf("target keyword not found")
	}

	// Recalculate combined keyword
	combinedKeyword := strings.TrimSpace(tk.BaseKeyword + " " + targetPhrase)

	// Refetch search volume if phrase changed
	if targetPhrase != tk.TargetPhrase {
		if s.dataforseoClient != nil {
			volume, err := s.dataforseoClient.GetSearchVolumeForKeyword(ctx, combinedKeyword)
			if err == nil {
				tk.SearchVolume = int(volume.MonthlySearches)
				// Only auto-calculate daily check count if no custom value provided
				if customDailyCheckCount == nil || *customDailyCheckCount <= 0 {
					tk.DailyCheckCount = domain.GetDailyCheckCount(tk.SearchVolume)
				}
			}
		}
	}

	// Apply custom daily check count if provided
	if customDailyCheckCount != nil && *customDailyCheckCount > 0 {
		tk.DailyCheckCount = *customDailyCheckCount
	}

	tk.TargetPhrase = targetPhrase
	tk.CombinedKeyword = combinedKeyword
	tk.SearchEngines = pq.StringArray(searchEngines)
	tk.TargetPosition = targetPosition
	tk.IsActive = isActive
	tk.UpdatedAt = time.Now()

	return s.targetRepo.Update(ctx, tk)
}

// DeleteTargetKeyword soft deletes a target keyword
func (s *TargetKeywordService) DeleteTargetKeyword(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	tk, err := s.targetRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if tk == nil || tk.UserID != userID {
		return fmt.Errorf("target keyword not found")
	}

	return s.targetRepo.Delete(ctx, id)
}

// SubscribeTargetKeyword subscribes to a target keyword
func (s *TargetKeywordService) SubscribeTargetKeyword(ctx context.Context, id uuid.UUID, userID uuid.UUID, months int) error {
	tk, err := s.targetRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if tk == nil || tk.UserID != userID {
		return fmt.Errorf("target keyword not found")
	}

	// Calculate subscription end date
	endDate := time.Now().AddDate(0, months, 0)

	tk.IsSubscribed = true
	tk.SubscriptionEnd = &endDate
	tk.UpdatedAt = time.Now()

	return s.targetRepo.Update(ctx, tk)
}

// UnsubscribeTargetKeyword unsubscribes from a target keyword
func (s *TargetKeywordService) UnsubscribeTargetKeyword(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	tk, err := s.targetRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if tk == nil || tk.UserID != userID {
		return fmt.Errorf("target keyword not found")
	}

	tk.IsSubscribed = false
	tk.SubscriptionEnd = nil
	tk.UpdatedAt = time.Now()

	return s.targetRepo.Update(ctx, tk)
}

// GetRankHistory gets rank history for a target keyword
func (s *TargetKeywordService) GetRankHistory(ctx context.Context, targetKeywordID uuid.UUID, userID uuid.UUID, limit int) ([]domain.TargetKeywordRank, error) {
	// Verify ownership
	tk, err := s.targetRepo.GetByID(ctx, targetKeywordID)
	if err != nil {
		return nil, err
	}
	if tk == nil || tk.UserID != userID {
		return nil, fmt.Errorf("unauthorized")
	}

	return s.targetRepo.GetRankHistory(ctx, targetKeywordID, limit)
}

// GetKeywordsNeedingCheck gets all target keywords that need to be checked
func (s *TargetKeywordService) GetKeywordsNeedingCheck(ctx context.Context) ([]domain.TargetKeyword, error) {
	return s.targetRepo.GetKeywordsNeedingCheck(ctx)
}

// CheckAutocomplete checks if a target keyword appears in autocomplete suggestions
func (s *TargetKeywordService) CheckAutocomplete(ctx context.Context, targetKeywordID uuid.UUID, searchEngine string, result *scraper.AutocompleteResult) error {
	tk, err := s.targetRepo.GetByID(ctx, targetKeywordID)
	if err != nil {
		return err
	}
	if tk == nil {
		return fmt.Errorf("target keyword not found")
	}

	// Record autocomplete result
	position := -1
	if result.Appeared {
		position = result.Position
	}

	ac := &domain.TargetKeywordAutocomplete{
		ID:                    uuid.New(),
		TargetKeywordID:       targetKeywordID,
		SearchEngine:          searchEngine,
		BaseKeyword:           tk.BaseKeyword,
		CombinedKeyword:       tk.CombinedKeyword,
		AppearedInSuggestions: result.Appeared,
		SuggestionPosition:    &position,
		AllSuggestions:        pq.StringArray(result.AllSuggestions),
		ScreenshotPath:        result.ScreenshotPath,
		CheckedAt:             time.Now(),
	}

	if err := s.targetRepo.CreateAutocomplete(ctx, ac); err != nil {
		return err
	}

	// Update the target keyword status
	return s.targetRepo.UpdateAutocompleteStatus(ctx, targetKeywordID, result.Appeared)
}

// GetAutocompleteHistory gets autocomplete history for a target keyword
func (s *TargetKeywordService) GetAutocompleteHistory(ctx context.Context, targetKeywordID uuid.UUID, userID uuid.UUID, limit int) ([]domain.TargetKeywordAutocomplete, error) {
	// Verify ownership
	tk, err := s.targetRepo.GetByID(ctx, targetKeywordID)
	if err != nil {
		return nil, err
	}
	if tk == nil || tk.UserID != userID {
		return nil, fmt.Errorf("unauthorized")
	}

	return s.targetRepo.GetAutocompleteHistory(ctx, targetKeywordID, limit)
}

// RecordRank records a rank check result
func (s *TargetKeywordService) RecordRank(ctx context.Context, targetKeywordID uuid.UUID, searchEngine string, position int, pageTitle, pageURL string) error {
	rank := &domain.TargetKeywordRank{
		ID:              uuid.New(),
		TargetKeywordID: targetKeywordID,
		SearchEngine:    searchEngine,
		Position:        position,
		PageTitle:       pageTitle,
		PageURL:         pageURL,
		CheckedAt:       time.Now(),
	}

	if err := s.targetRepo.CreateRank(ctx, rank); err != nil {
		return err
	}

	// Update current rank
	return s.targetRepo.UpdateRank(ctx, targetKeywordID, &position)
}

// GetKeywordsNeedingInitialSearch gets target keywords that need initial search
func (s *TargetKeywordService) GetKeywordsNeedingInitialSearch(ctx context.Context) ([]domain.TargetKeyword, error) {
	return s.targetRepo.GetKeywordsNeedingInitialSearch(ctx)
}

// StartInitialSearch marks initial search as started
func (s *TargetKeywordService) StartInitialSearch(ctx context.Context, targetKeywordID uuid.UUID) error {
	return s.targetRepo.StartInitialSearch(ctx, targetKeywordID)
}

// CompleteInitialSearch marks initial search as completed
func (s *TargetKeywordService) CompleteInitialSearch(ctx context.Context, targetKeywordID uuid.UUID) error {
	return s.targetRepo.CompleteInitialSearch(ctx, targetKeywordID)
}

// CompleteInitialSearchIfDone atomically completes initial search only if count matches target
// Returns true if completion was performed, false if not done yet or already completed
func (s *TargetKeywordService) CompleteInitialSearchIfDone(ctx context.Context, targetKeywordID uuid.UUID) (bool, error) {
	return s.targetRepo.CompleteInitialSearchIfDone(ctx, targetKeywordID)
}

// RecordInitialSearchAttempt records a single search attempt during initial search phase
func (s *TargetKeywordService) RecordInitialSearchAttempt(
	ctx context.Context,
	targetKeywordID uuid.UUID,
	searchEngine string,
	attemptNumber int,
	success bool,
	position int,
	errMsg string,
) error {
	// Create the attempt record
	attempt := &domain.InitialSearchAttempt{
		ID:              uuid.New(),
		TargetKeywordID: targetKeywordID,
		SearchEngine:    searchEngine,
		AttemptNumber:   attemptNumber,
		Success:         success,
		SearchedAt:      time.Now(),
	}

	if success {
		attempt.Position = &position
	} else if errMsg != "" {
		attempt.ErrorMessage = &errMsg
	}

	if err := s.targetRepo.CreateInitialSearchAttempt(ctx, attempt); err != nil {
		return fmt.Errorf("failed to create initial search attempt: %w", err)
	}

	// Increment the completed count
	if err := s.targetRepo.IncrementInitialSearchCompleted(ctx, targetKeywordID); err != nil {
		return fmt.Errorf("failed to increment initial search completed: %w", err)
	}

	return nil
}
