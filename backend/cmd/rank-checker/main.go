package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"keyword-rank-tracker/internal/repository"
	"keyword-rank-tracker/internal/scraper"
	"keyword-rank-tracker/internal/service"
	dataforseo "keyword-rank-tracker/pkg/dataforseo"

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

	// Initialize scrapers
	googleScraper := scraper.NewGoogleScraper()
	bingScraper := scraper.NewBingScraper()
	yahooScraper := scraper.NewYahooScraper()

	targetRepo := repository.NewTargetKeywordRepository(db)
	groupRepo := repository.NewKeywordGroupRepository(db)

	targetService := service.NewTargetKeywordService(targetRepo, groupRepo, dataforseoClient)

	// Initialize cron
	c := cron.New()

	// Schedule rank checking every hour
	_, err = c.AddFunc("0 * * * *", func() {
		log.Println("🔄 Starting scheduled rank check...")
		checkRanksAndAutocomplete(targetService, googleScraper, bingScraper, yahooScraper)
	})
	if err != nil {
		log.Fatal("Failed to schedule cron job:", err)
	}

	c.Start()
	log.Println("✅ Rank checking scheduler started (runs every hour)")

	// Run immediately on startup
	log.Println("🚀 Running initial rank check...")
	checkRanksAndAutocomplete(targetService, googleScraper, bingScraper, yahooScraper)

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	log.Println("👂 Waiting for shutdown signal...")
	<-sigChan

	log.Println("🛑 Shutting down...")
	c.Stop()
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
			// 1. Check autocomplete/suggestions
			log.Printf("  🔍 Checking autocomplete for '%s' on %s...", keyword.BaseKeyword, engine)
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
				// Record autocomplete result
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
