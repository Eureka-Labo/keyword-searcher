package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"keyword-rank-tracker/internal/domain"
	"keyword-rank-tracker/internal/repository"
	"keyword-rank-tracker/internal/scraper"
	"keyword-rank-tracker/pkg/googleads"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

// Config holds search configuration
type Config struct {
	BatchSize          int           // How many keywords to search per run
	DelayBetween       time.Duration // Delay between individual searches
	DelayBetweenRuns   time.Duration // Delay between batch runs
	SearchInterval     time.Duration // How often to search the same keyword
	MaxDailyPerKeyword int           // Max searches per keyword per day
}

func getDefaultConfig() Config {
	return Config{
		BatchSize:          10,               // Search 10 keywords per run
		DelayBetween:       5 * time.Second,  // 5 seconds between searches
		DelayBetweenRuns:   30 * time.Second, // 30 seconds between runs
		SearchInterval:     24 * time.Hour,   // Search each keyword once per day
		MaxDailyPerKeyword: 3,                // Max 3 searches per keyword per day
	}
}

// getSearchDepth determines how many results to check based on search volume
func getSearchDepth(searchVolume *int) int {
	if searchVolume == nil {
		return 5
	}

	volume := *searchVolume
	switch {
	case volume >= 10000:
		return 10
	case volume >= 1000:
		return 7
	case volume >= 100:
		return 5
	case volume >= 10:
		return 3
	default:
		return 2
	}
}

func main() {
	// Parse command line flags
	var (
		batchSize   = flag.Int("batch-size", 10, "Number of keywords to search per batch")
		continuous  = flag.Bool("continuous", false, "Run continuously in batches")
		showStats   = flag.Bool("stats", false, "Show search statistics and exit")
		resetCounts = flag.Bool("reset-daily", false, "Reset daily search counts")
	)
	flag.Parse()

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgresql://krt_user:krt_password@localhost:5432/keywordtracker?sslmode=disable"
	}

	loc, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		log.Fatal("Failed to load JST timezone:", err)
	}

	db, err := sqlx.Connect("postgres", databaseURL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	trackingRepo := repository.NewSearchTrackingRepository(db)
	groupRepo := repository.NewKeywordGroupRepository(db)
	volumeRepo := repository.NewSearchVolumeRepository(db)

	ctx := context.Background()

	// Handle reset daily counts
	if *resetCounts {
		if err := trackingRepo.ResetDailyCounts(ctx); err != nil {
			log.Fatal("Failed to reset daily counts:", err)
		}
		log.Println("✅ Daily search counts reset")
		return
	}

	// Handle show stats
	if *showStats {
		stats, err := trackingRepo.GetSearchStats(ctx)
		if err != nil {
			log.Fatal("Failed to get stats:", err)
		}

		fmt.Println("\n📊 Search Statistics")
		fmt.Println("====================")
		fmt.Printf("Total searches (all time): %d\n", stats["total_searches"])
		fmt.Printf("Searches today:            %d\n", stats["today_searches"])
		fmt.Printf("Searches this month:       %d\n", stats["month_searches"])
		fmt.Printf("Keywords pending search:   %d\n", stats["pending_searches"])
		fmt.Println()
		return
	}

	// Initialize Google Ads client
	var googleAdsClient *googleads.Client
	if os.Getenv("GOOGLE_ADS_DEVELOPER_TOKEN") != "" {
		var err error
		googleAdsClient, err = googleads.NewClient()
		if err != nil {
			log.Printf("⚠️  Google Ads client not available: %v", err)
		}
	}

	// Create scraper
	scraperClient, err := scraper.NewPlaywrightScraper()
	if err != nil {
		log.Printf("⚠️  Playwright not available: %v", err)
		log.Println("   Install with: npx playwright install")
		return
	}
	defer scraperClient.Close()

	config := getDefaultConfig()
	config.BatchSize = *batchSize

	// Run once or continuously
	if *continuous {
		log.Printf("🔄 Starting continuous search (batch size: %d)\n", config.BatchSize)
		runContinuous(ctx, trackingRepo, groupRepo, volumeRepo, scraperClient, googleAdsClient, config, loc)
	} else {
		log.Printf("▶️  Running single batch (size: %d)\n", config.BatchSize)
		runBatch(ctx, trackingRepo, groupRepo, volumeRepo, scraperClient, googleAdsClient, config, loc)
	}
}

func runContinuous(ctx context.Context, trackingRepo *repository.SearchTrackingRepository,
	groupRepo *repository.KeywordGroupRepository, volumeRepo *repository.SearchVolumeRepository,
	scraperClient *scraper.PlaywrightScraper, googleAdsClient *googleads.Client,
	config Config, loc *time.Location) {

	for {
		runBatch(ctx, trackingRepo, groupRepo, volumeRepo, scraperClient, googleAdsClient, config, loc)

		log.Printf("⏳ Waiting %v before next batch...\n", config.DelayBetweenRuns)
		time.Sleep(config.DelayBetweenRuns)
	}
}

func runBatch(ctx context.Context, trackingRepo *repository.SearchTrackingRepository,
	groupRepo *repository.KeywordGroupRepository, volumeRepo *repository.SearchVolumeRepository,
	scraperClient *scraper.PlaywrightScraper, googleAdsClient *googleads.Client,
	config Config, loc *time.Location) {

	// Create a session for this batch
	session, err := trackingRepo.CreateSession(ctx, "scheduled", config.BatchSize)
	if err != nil {
		log.Printf("❌ Failed to create session: %v", err)
		return
	}

	// Get pending variations (limited by batch size)
	pendingIDs, err := trackingRepo.GetPendingVariations(ctx, config.BatchSize)
	if err != nil {
		log.Printf("❌ Failed to get pending variations: %v", err)
		trackingRepo.UpdateSession(ctx, &domain.SearchSession{
			ID:           session.ID,
			Status:       "failed",
			CompletedAt:  &[]time.Time{time.Now()}[0],
			ErrorMessage: &[]string{err.Error()}[0],
		})
		return
	}

	if len(pendingIDs) == 0 {
		log.Println("✅ No pending keywords to search")
		now := time.Now()
		trackingRepo.UpdateSession(ctx, &domain.SearchSession{
			ID:            session.ID,
			Status:        "completed",
			CompletedAt:   &now,
			TotalKeywords: 0,
		})
		return
	}

	log.Printf("📋 Processing batch of %d keywords\n", len(pendingIDs))

	// Get all groups with their variations
	groups, err := groupRepo.GetActiveGroups(ctx)
	if err != nil {
		log.Printf("❌ Failed to get groups: %v", err)
		return
	}

	// Build variation lookup
	variationMap := make(map[uuid.UUID]*domain.KeywordVariation)
	groupMap := make(map[uuid.UUID]*domain.KeywordGroup)
	for _, g := range groups {
		groupMap[g.ID] = &g
		for _, v := range g.Variations {
			variationMap[v.ID] = &v
		}
	}

	// Fetch search volumes
	searchVolumes := make(map[string]*int)
	if googleAdsClient != nil {
		baseKeywords := make(map[string]bool)
		for _, g := range groups {
			baseKeywords[g.BaseKeyword] = true
		}

		keywords := make([]string, 0, len(baseKeywords))
		for k := range baseKeywords {
			keywords = append(keywords, k)
		}

		volumes, _ := googleAdsClient.GetSearchVolumes(ctx, keywords)
		for _, v := range volumes {
			volumeInt := int(v.MonthlySearches)
			searchVolumes[v.Keyword] = &volumeInt
		}
	}

	processed := 0
	for _, variationID := range pendingIDs {
		variation, ok := variationMap[variationID]
		if !ok {
			log.Printf("⚠️  Variation %s not found, skipping\n", variationID)
			continue
		}

		// Find the group for this variation
		var group *domain.KeywordGroup
		for _, g := range groups {
			if g.ID == variation.GroupID {
				group = &g
				break
			}
		}

		if group == nil {
			log.Printf("⚠️  Group not found for variation %s, skipping\n", variationID)
			continue
		}

		// Get or create tracking record
		tracking, err := trackingRepo.GetOrCreateTracking(ctx, variationID)
		if err != nil {
			log.Printf("❌ Failed to get tracking for %s: %v\n", variation.CombinedKeyword, err)
			continue
		}

		// Check if we've hit daily limit
		if tracking.DailySearchCount >= 3 {
			log.Printf("⏭️  Skipping %s (daily limit reached)\n", variation.CombinedKeyword)
			continue
		}

		searchVolume := searchVolumes[group.BaseKeyword]
		searchDepth := getSearchDepth(searchVolume)

		log.Printf("🔍 [%d/%d] %s (depth: %d, count: %d)\n",
			processed+1, len(pendingIDs), variation.CombinedKeyword,
			searchDepth, tracking.SearchCount+1)

		// Search each engine
		successCount := 0
		for _, engine := range group.SearchEngines {
			var results []scraper.SearchResult
			var searchErr error

			switch engine {
			case "google":
				results, searchErr = scraperClient.SearchGoogle(ctx, variation.CombinedKeyword)
			case "bing":
				results, searchErr = scraperClient.SearchBing(ctx, variation.CombinedKeyword)
			case "yahoo":
				results, searchErr = scraperClient.SearchYahoo(ctx, variation.CombinedKeyword)
			}

			// Record attempt
			attempt := &domain.SearchAttempt{
				ID:           uuid.New(),
				SessionID:    session.ID,
				VariationID:  &variationID,
				SearchEngine: engine,
				AttemptedAt:  time.Now(),
				Success:      searchErr == nil,
				ResultsCount: len(results),
			}
			if searchErr != nil {
				errMsg := searchErr.Error()
				attempt.ErrorMessage = &errMsg
			}
			trackingRepo.CreateAttempt(ctx, attempt)

			if searchErr != nil {
				log.Printf("  ❌ %s: %v\n", engine, searchErr)
				continue
			}

			// Store top N results
			resultsToStore := searchDepth
			if len(results) < resultsToStore {
				resultsToStore = len(results)
			}

			for i := 0; i < resultsToStore; i++ {
				ranking := &domain.Ranking{
					ID:           uuid.New(),
					VariationID:  variationID,
					SearchEngine: engine,
					Position:     results[i].Position,
					PageTitle:    &results[i].Title,
					PageURL:      &results[i].URL,
					CheckedAt:    time.Now().In(loc),
				}
				groupRepo.CreateRanking(ctx, ranking)
			}

			if resultsToStore > 0 {
				log.Printf("  ✅ %s: Stored top %d results\n", engine, resultsToStore)
				successCount++
			}

			time.Sleep(config.DelayBetween)
		}

		// Update tracking
		now := time.Now()
		tracking.SearchCount++
		tracking.LastSearchedAt = &now
		tracking.NextSearchAt = now.Add(24 * time.Hour) // Search again in 24 hours
		tracking.DailySearchCount++
		tracking.MonthlySearchCount++
		trackingRepo.UpdateSearchTracking(ctx, tracking)

		processed++
		session.ProcessedKeywords = processed
		trackingRepo.UpdateSession(ctx, session)
	}

	// Complete session
	now := time.Now()
	session.CompletedAt = &now
	session.Status = "completed"
	trackingRepo.UpdateSession(ctx, session)

	log.Printf("✅ Batch completed: %d/%d keywords processed\n", processed, len(pendingIDs))
}
