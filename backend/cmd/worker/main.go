package main

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"time"

	"keyword-rank-tracker/internal/domain"
	"keyword-rank-tracker/internal/repository"
	"keyword-rank-tracker/internal/scraper"
	"keyword-rank-tracker/internal/service"
	dataforseo "keyword-rank-tracker/pkg/dataforseo"
	"keyword-rank-tracker/pkg/googleads"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/robfig/cron/v3"
)

func main() {
	// Load .env file from project root (parent of backend directory)
	envPath := filepath.Join("..", "..", ".env")
	if err := godotenv.Load(envPath); err != nil {
		// Try loading from current directory (for local development)
		if err := godotenv.Load(".env"); err != nil {
			log.Println("⚠️  No .env file found, using system environment variables")
		} else {
			log.Println("✅ Loaded .env file from current directory")
		}
	} else {
		log.Println("✅ Loaded .env file from project root")
	}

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

	// Initialize DataForSEO client
	var dataforseoClient *dataforseo.DataForSEOClient
	if os.Getenv("DATAFORSEO_LOGIN") != "" {
		var err error
		dataforseoClient, err = dataforseo.NewDataForSEOClient()
		if err != nil {
			log.Printf("⚠️  Failed to initialize DataForSEO client: %v", err)
		} else {
			log.Println("✅ DataForSEO client initialized")
		}
	}

	// Initialize Google Ads client
	var googleAdsClient *googleads.Client
	if os.Getenv("GOOGLE_ADS_DEVELOPER_TOKEN") != "" {
		var err error
		googleAdsClient, err = googleads.NewClient()
		if err != nil {
			log.Printf("⚠️  Google Ads client not available: %v", err)
		} else {
			log.Println("✅ Google Ads client initialized")
		}
	}

	// Initialize scrapers
	googleScraper := scraper.NewGoogleScraper()
	bingScraper := scraper.NewBingScraper()
	yahooScraper := scraper.NewYahooScraper()

	// Initialize Playwright scraper for keyword group searches
	playwrightScraper, err := scraper.NewPlaywrightScraper()
	if err != nil {
		log.Printf("⚠️  Playwright scraper not available: %v", err)
	} else {
		log.Println("✅ Playwright scraper initialized")
	}

	targetRepo := repository.NewTargetKeywordRepository(db)
	groupRepo := repository.NewKeywordGroupRepository(db)
	trackingRepo := repository.NewSearchTrackingRepository(db)
	volumeRepo := repository.NewSearchVolumeRepository(db)

	targetService := service.NewTargetKeywordService(targetRepo, groupRepo, dataforseoClient)

	c := cron.New(cron.WithLocation(loc))

	// Run every 2 hours (12 times/day) - target keyword rank + autocomplete check
	c.AddFunc("0 */2 * * *", func() {
		log.Println("🔄 Starting keyword ranking and autocomplete check...")
		checkRanksAndAutocomplete(targetService, googleScraper, bingScraper, yahooScraper)
	})

	// Run initial searches every 5 minutes
	c.AddFunc("*/5 * * * *", func() {
		log.Println("🔄 Starting initial search processing...")
		processInitialSearches(targetService, googleScraper, bingScraper, yahooScraper)
	})

	// Run keyword group Playwright search every 2 hours (12 times/day)
	if playwrightScraper != nil {
		c.AddFunc("30 */2 * * *", func() {
			log.Println("🔄 Starting keyword group Playwright search...")
			runKeywordGroupSearch(trackingRepo, groupRepo, volumeRepo, playwrightScraper, googleAdsClient, loc)
		})
	}

	c.Start()

	// Run both checks immediately on startup
	go func() {
		log.Println("🚀 Running immediate rank and autocomplete check on startup...")
		checkRanksAndAutocomplete(targetService, googleScraper, bingScraper, yahooScraper)
	}()

	if playwrightScraper != nil {
		go func() {
			// Stagger startup to avoid overlapping
			time.Sleep(30 * time.Second)
			log.Println("🚀 Running immediate keyword group Playwright search on startup...")
			runKeywordGroupSearch(trackingRepo, groupRepo, volumeRepo, playwrightScraper, googleAdsClient, loc)
		}()
	}

	log.Println("Worker started. Waiting for scheduled jobs...")
	log.Printf("Next run scheduled at: %v", time.Now().In(loc).Add(24*time.Hour))

	// Keep the worker running
	select {}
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

func runKeywordGroupSearch(
	trackingRepo *repository.SearchTrackingRepository,
	groupRepo *repository.KeywordGroupRepository,
	volumeRepo *repository.SearchVolumeRepository,
	scraperClient *scraper.PlaywrightScraper,
	googleAdsClient *googleads.Client,
	loc *time.Location,
) {
	ctx := context.Background()

	// Get all active groups
	groups, err := groupRepo.GetActiveGroups(ctx)
	if err != nil {
		log.Printf("❌ Failed to get groups: %v", err)
		return
	}

	if len(groups) == 0 {
		log.Println("⏭️  No active keyword groups to search")
		return
	}

	// Create a session
	session, err := trackingRepo.CreateSession(ctx, "scheduled", len(groups))
	if err != nil {
		log.Printf("❌ Failed to create session: %v", err)
		return
	}

	log.Printf("📋 Processing %d active keyword groups", len(groups))

	delayBetween := 5 * time.Second
	processed := 0

	for _, group := range groups {
		// Build list of keywords to search: base keyword + all variations
		keywordsToSearch := []struct {
			keyword     string
			variationID *uuid.UUID // nil for base keyword
		}{
			{keyword: group.BaseKeyword, variationID: nil},
		}
		for _, v := range group.Variations {
			vid := v.ID
			keywordsToSearch = append(keywordsToSearch, struct {
				keyword     string
				variationID *uuid.UUID
			}{keyword: v.CombinedKeyword, variationID: &vid})
		}

		for _, kw := range keywordsToSearch {
			log.Printf("🔍 Searching '%s' (group: %s)", kw.keyword, group.BaseKeyword)

			for _, engine := range group.SearchEngines {
				var results []scraper.SearchResult
				var searchErr error

				switch engine {
				case "google":
					results, searchErr = scraperClient.SearchGoogle(ctx, kw.keyword)
				case "bing":
					results, searchErr = scraperClient.SearchBing(ctx, kw.keyword)
				case "yahoo":
					results, searchErr = scraperClient.SearchYahoo(ctx, kw.keyword)
				}

				if searchErr != nil {
					log.Printf("  ❌ %s: %v", engine, searchErr)
					errMsg := searchErr.Error()
					if kw.variationID != nil {
						attempt := &domain.SearchAttempt{
							ID:           uuid.New(),
							SessionID:    session.ID,
							VariationID:  kw.variationID,
							SearchEngine: engine,
							AttemptedAt:  time.Now(),
							Success:      false,
							ResultsCount: 0,
							ErrorMessage: &errMsg,
						}
						trackingRepo.CreateAttempt(ctx, attempt)
					} else {
						trackingRepo.CreateGroupAttempt(ctx, session.ID, group.ID, kw.keyword, engine, false, 0, &errMsg)
					}
					continue
				}

				// Store results
				if kw.variationID != nil {
					// Variation: store in rankings table + record attempt
					searchDepth := getSearchDepth(group.SearchVolume)
					resultsToStore := searchDepth
					if len(results) < resultsToStore {
						resultsToStore = len(results)
					}

					for i := 0; i < resultsToStore; i++ {
						ranking := &domain.Ranking{
							ID:           uuid.New(),
							VariationID:  *kw.variationID,
							SearchEngine: engine,
							Position:     results[i].Position,
							PageTitle:    &results[i].Title,
							PageURL:      &results[i].URL,
							CheckedAt:    time.Now().In(loc),
						}
						groupRepo.CreateRanking(ctx, ranking)
					}

					attempt := &domain.SearchAttempt{
						ID:           uuid.New(),
						SessionID:    session.ID,
						VariationID:  kw.variationID,
						SearchEngine: engine,
						AttemptedAt:  time.Now(),
						Success:      true,
						ResultsCount: len(results),
					}
					trackingRepo.CreateAttempt(ctx, attempt)

					if resultsToStore > 0 {
						log.Printf("  ✅ %s: Stored top %d results (variation)", engine, resultsToStore)
					}
				} else {
					// Base keyword: record tracking + attempt in DB
					tracking, trackErr := trackingRepo.GetOrCreateGroupTracking(ctx, group.ID, kw.keyword)
					if trackErr != nil {
						log.Printf("  ❌ Failed to get/create group tracking: %v", trackErr)
					} else {
						now := time.Now()
						tracking.SearchCount++
						tracking.DailySearchCount++
						tracking.MonthlySearchCount++
						tracking.LastSearchedAt = &now
						tracking.NextSearchAt = now.Add(2 * time.Hour)
						trackingRepo.UpdateSearchTracking(ctx, tracking)
					}

					trackingRepo.CreateGroupAttempt(ctx, session.ID, group.ID, kw.keyword, engine, true, len(results), nil)

					if len(results) > 0 {
						log.Printf("  ✅ %s: Found %d results for base keyword '%s' (top: %s)",
							engine, len(results), kw.keyword, results[0].Title)
					} else {
						log.Printf("  ⚠️  %s: No results for '%s'", engine, kw.keyword)
					}
				}

				time.Sleep(delayBetween)
			}

			// Rate limiting between keywords
			time.Sleep(3 * time.Second)
		}

		processed++
		session.ProcessedKeywords = processed
		trackingRepo.UpdateSession(ctx, session)
	}

	// Complete session
	now := time.Now()
	session.CompletedAt = &now
	session.Status = "completed"
	trackingRepo.UpdateSession(ctx, session)

	log.Printf("✅ Keyword group Playwright search completed: %d groups processed", processed)
}

func checkRanksAndAutocomplete(
	targetService *service.TargetKeywordService,
	googleScraper *scraper.GoogleScraper,
	bingScraper *scraper.BingScraper,
	yahooScraper *scraper.YahooScraper,
) {
	ctx := context.Background()

	// Get keywords that need checking (active + subscribed + due for check)
	keywords, err := targetService.GetKeywordsNeedingCheck(ctx)
	if err != nil {
		log.Printf("❌ Error getting keywords to check: %v", err)
		return
	}

	log.Printf("🔍 Found %d keywords to check", len(keywords))

	for _, keyword := range keywords {
		log.Printf("🔎 Checking: %s", keyword.CombinedKeyword)

		for _, engine := range keyword.SearchEngines {
			// 1. Check autocomplete/suggestions (THIS IS THE TARGET RANK!)
			log.Printf("  🔍 Checking autocomplete for base keyword '%s' on %s...", keyword.BaseKeyword, engine)
			var autocompleteResult *scraper.AutocompleteResult

			switch engine {
			case "google":
				autocompleteResult, err = googleScraper.CheckAutocomplete(ctx, keyword.BaseKeyword, keyword.CombinedKeyword)
			case "bing":
				autocompleteResult, err = bingScraper.CheckAutocomplete(ctx, keyword.BaseKeyword, keyword.CombinedKeyword)
			case "yahoo":
				autocompleteResult, err = yahooScraper.CheckAutocomplete(ctx, keyword.BaseKeyword, keyword.CombinedKeyword)
			default:
				log.Printf("  ⚠️  Unknown search engine: %s", engine)
				continue
			}

			if err != nil {
				log.Printf("  ❌ Error checking autocomplete %s for '%s': %v", engine, keyword.CombinedKeyword, err)
			} else {
				// Record autocomplete result - THIS IS THE TARGET RANK (position in dropdown)
				err = targetService.CheckAutocomplete(ctx, keyword.ID, engine, autocompleteResult)
				if err != nil {
					log.Printf("  ❌ Error recording autocomplete: %v", err)
				} else if autocompleteResult.Appeared {
					log.Printf("  ✅ '%s' appeared in autocomplete at position #%d on %s", keyword.CombinedKeyword, autocompleteResult.Position, engine)
				} else {
					log.Printf("  ⚠️  '%s' did NOT appear in autocomplete on %s", keyword.CombinedKeyword, engine)
				}
			}

			// 2. Check search result rankings
			log.Printf("  🔍 Checking search results for '%s' on %s...", keyword.CombinedKeyword, engine)
			var results []scraper.SearchResult

			switch engine {
			case "google":
				results, err = googleScraper.Search(ctx, keyword.CombinedKeyword)
			case "bing":
				results, err = bingScraper.Search(ctx, keyword.CombinedKeyword)
			case "yahoo":
				results, err = yahooScraper.Search(ctx, keyword.CombinedKeyword)
			default:
				log.Printf("  ⚠️  Unknown search engine: %s", engine)
				continue
			}

			if err != nil {
				log.Printf("  ❌ Error scraping %s for '%s': %v", engine, keyword.CombinedKeyword, err)
				continue
			}

			// Check if we found the keyword in results
			if len(results) > 0 {
				position := results[0].Position
				pageTitle := results[0].Title
				pageURL := results[0].URL

				// Record the rank
				err := targetService.RecordRank(ctx, keyword.ID, engine, position, pageTitle, pageURL)
				if err != nil {
					log.Printf("  ❌ Error recording rank: %v", err)
				} else {
					log.Printf("  ✅ Recorded search rank #%d for '%s' on %s", position, keyword.CombinedKeyword, engine)
				}
			} else {
				log.Printf("  ⚠️  No results found for '%s' on %s", keyword.CombinedKeyword, engine)
			}

			// Rate limiting between engines
			time.Sleep(2 * time.Second)
		}

		// Rate limiting between keywords
		time.Sleep(5 * time.Second)
	}

	log.Printf("✅ Rank and autocomplete check completed. Checked %d keywords.", len(keywords))
}

func processInitialSearches(
	targetService *service.TargetKeywordService,
	googleScraper *scraper.GoogleScraper,
	bingScraper *scraper.BingScraper,
	yahooScraper *scraper.YahooScraper,
) {
	ctx := context.Background()

	// Get keywords that need initial search
	keywords, err := targetService.GetKeywordsNeedingInitialSearch(ctx)
	if err != nil {
		log.Printf("❌ Error getting keywords for initial search: %v", err)
		return
	}

	if len(keywords) == 0 {
		return
	}

	log.Printf("🚀 Found %d keywords needing initial search", len(keywords))

	for _, keyword := range keywords {
		// Check current state from database to avoid stale data race condition
		currentKeyword, err := targetService.GetTargetKeywordByID(ctx, keyword.ID)
		if err != nil {
			log.Printf("❌ Error fetching keyword state: %v", err)
			continue
		}
		if currentKeyword == nil {
			log.Printf("⚠️ Keyword not found: %s", keyword.ID)
			continue
		}

		// Skip if already completed (atomic check)
		if currentKeyword.InitialSearchStatus == "completed" {
			continue
		}

		// Start initial search if pending
		if currentKeyword.InitialSearchStatus == "pending" {
			targetService.StartInitialSearch(ctx, keyword.ID)
			log.Printf("🚀 Starting initial search for '%s' (target: %d searches)",
				currentKeyword.CombinedKeyword, currentKeyword.InitialSearchCount)
		}

		// Calculate how many searches to do in this batch (max 10 per run)
		searchesToDo := keyword.InitialSearchCount - keyword.InitialSearchCompleted
		if searchesToDo > 10 {
			searchesToDo = 10
		}

		log.Printf("🔍 Performing %d initial searches for '%s' (progress: %d/%d)",
			searchesToDo, keyword.CombinedKeyword, keyword.InitialSearchCompleted, keyword.InitialSearchCount)

		for i := 0; i < searchesToDo; i++ {
			attemptNumber := keyword.InitialSearchCompleted + i + 1

			for _, engine := range keyword.SearchEngines {
				log.Printf("  🔍 Initial search #%d for '%s' on %s...", attemptNumber, keyword.CombinedKeyword, engine)

				var results []scraper.SearchResult
				var searchErr error

				switch engine {
				case "google":
					results, searchErr = googleScraper.Search(ctx, keyword.CombinedKeyword)
				case "bing":
					results, searchErr = bingScraper.Search(ctx, keyword.CombinedKeyword)
				case "yahoo":
					results, searchErr = yahooScraper.Search(ctx, keyword.CombinedKeyword)
				default:
					log.Printf("  ⚠️  Unknown search engine: %s", engine)
					continue
				}

				if searchErr != nil {
					log.Printf("  ❌ Error during initial search %s for '%s': %v", engine, keyword.CombinedKeyword, searchErr)
					targetService.RecordInitialSearchAttempt(ctx, keyword.ID, engine, attemptNumber, false, 0, searchErr.Error())
					continue
				}

				// Check if we found the keyword in results
				var position int
				if len(results) > 0 {
					position = results[0].Position
					pageTitle := results[0].Title
					pageURL := results[0].URL

					// Record the rank
					rankErr := targetService.RecordRank(ctx, keyword.ID, engine, position, pageTitle, pageURL)
					if rankErr != nil {
						log.Printf("  ❌ Error recording rank: %v", rankErr)
					}
				} else {
					position = -1 // Not found
				}

				// Record the initial search attempt
				recordErr := targetService.RecordInitialSearchAttempt(ctx, keyword.ID, engine, attemptNumber, true, position, "")
				if recordErr != nil {
					log.Printf("  ❌ Error recording initial search attempt: %v", recordErr)
				} else {
					log.Printf("  ✅ Initial search #%d completed on %s (position: %d)", attemptNumber, engine, position)
				}

				// Rate limiting between engines
				time.Sleep(2 * time.Second)
			}

			// Rate limiting between searches
			time.Sleep(3 * time.Second)
		}

		// Atomically check and complete if done (prevents race conditions)
		completed, err := targetService.CompleteInitialSearchIfDone(ctx, keyword.ID)
		if err != nil {
			log.Printf("❌ Error completing initial search: %v", err)
		} else if completed {
			log.Printf("✅ Initial search completed for '%s'", currentKeyword.CombinedKeyword)
		}

		// Rate limiting between keywords
		time.Sleep(5 * time.Second)
	}

	log.Printf("✅ Initial search processing completed. Processed %d keywords.", len(keywords))
}
