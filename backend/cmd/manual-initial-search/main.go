package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"keyword-rank-tracker/internal/repository"
	"keyword-rank-tracker/internal/scraper"
	"keyword-rank-tracker/internal/service"
	dataforseo "keyword-rank-tracker/pkg/dataforseo"
)

func main() {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgresql://krt_user:krt_password@postgres:5432/keywordtracker?sslmode=disable"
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

	googleScraper := scraper.NewGoogleScraper()
	bingScraper := scraper.NewBingScraper()
	yahooScraper := scraper.NewYahooScraper()

	targetRepo := repository.NewTargetKeywordRepository(db)
	groupRepo := repository.NewKeywordGroupRepository(db)

	targetService := service.NewTargetKeywordService(targetRepo, groupRepo, dataforseoClient)

	ctx := context.Background()

	// Get keywords needing initial search
	keywords, err := targetService.GetKeywordsNeedingInitialSearch(ctx)
	if err != nil {
		log.Fatalf("❌ Error getting keywords: %v", err)
	}

	log.Printf("🚀 Found %d keywords needing initial search\n", len(keywords))

	if len(keywords) == 0 {
		log.Println("No keywords to process")
		return
	}

	for _, keyword := range keywords {
		log.Printf("\n🎯 Processing: %s", keyword.CombinedKeyword)
		log.Printf("   Need %d searches, completed %d", keyword.InitialSearchCount, keyword.InitialSearchCompleted)

		// Start initial search if pending
		if keyword.InitialSearchStatus == "pending" {
			targetService.StartInitialSearch(ctx, keyword.ID)
			log.Printf("   🚀 Started initial search")
		}

		searchesToDo := keyword.InitialSearchCount - keyword.InitialSearchCompleted
		log.Printf("   🔍 Will perform %d searches\n", searchesToDo)

		// Perform searches
		for i := 0; i < searchesToDo; i++ {
			attemptNumber := keyword.InitialSearchCompleted + i + 1
			log.Printf("   Attempt %d/%d", attemptNumber, keyword.InitialSearchCount)

			// Google
			time.Sleep(2 * time.Second)
			results, err := googleScraper.Search(ctx, keyword.CombinedKeyword)
			if err != nil {
				log.Printf("     ❌ Google error: %v", err)
				targetService.RecordInitialSearchAttempt(ctx, keyword.ID, "google", attemptNumber, false, 0, err.Error())
			} else {
				position := findPosition(results, keyword.TargetPhrase)
				log.Printf("     ✅ Google: position %d", position)
				targetService.RecordInitialSearchAttempt(ctx, keyword.ID, "google", attemptNumber, true, position, "")
			}

			// Bing
			time.Sleep(2 * time.Second)
			results, err = bingScraper.Search(ctx, keyword.CombinedKeyword)
			if err != nil {
				log.Printf("     ❌ Bing error: %v", err)
				targetService.RecordInitialSearchAttempt(ctx, keyword.ID, "bing", attemptNumber, false, 0, err.Error())
			} else {
				position := findPosition(results, keyword.TargetPhrase)
				log.Printf("     ✅ Bing: position %d", position)
				targetService.RecordInitialSearchAttempt(ctx, keyword.ID, "bing", attemptNumber, true, position, "")
			}

			// Yahoo
			time.Sleep(2 * time.Second)
			results, err = yahooScraper.Search(ctx, keyword.CombinedKeyword)
			if err != nil {
				log.Printf("     ❌ Yahoo error: %v", err)
				targetService.RecordInitialSearchAttempt(ctx, keyword.ID, "yahoo", attemptNumber, false, 0, err.Error())
			} else {
				position := findPosition(results, keyword.TargetPhrase)
				log.Printf("     ✅ Yahoo: position %d", position)
				targetService.RecordInitialSearchAttempt(ctx, keyword.ID, "yahoo", attemptNumber, true, position, "")
			}

			fmt.Println()
		}

		// Check if completed
		completed, _ := targetService.CompleteInitialSearchIfDone(ctx, keyword.ID)
		if completed {
			log.Printf("   ✨ Initial search completed!")
		} else {
			log.Printf("   ⏳ Not completed yet (will continue next run)")
		}
	}

	fmt.Println("\n✅ Manual initial search completed!")
}

func findPosition(results []scraper.SearchResult, targetPhrase string) int {
	for i, result := range results {
		if i >= 10 { // Only check top 10
			break
		}
		if contains(result.Title, targetPhrase) || contains(result.URL, targetPhrase) {
			return i + 1
		}
	}
	return 0
}

func contains(s, substr string) bool {
	if len(substr) == 0 || len(s) == 0 {
		return false
	}
	// Simple string matching - check if target phrase appears anywhere
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
