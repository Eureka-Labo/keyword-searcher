package main

import (
	"context"
	"log"
	"os"
	"time"

	"keyword-rank-tracker/internal/job"
	"keyword-rank-tracker/internal/repository"
	"keyword-rank-tracker/internal/scraper"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func main() {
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

	keywordRepo := repository.NewKeywordRepository(db)

	// Show what will be processed
	ctx := context.Background()
	keywords, err := keywordRepo.GetActiveKeywords(ctx)
	if err != nil {
		log.Fatal("Failed to get keywords:", err)
	}

	if len(keywords) == 0 {
		log.Println("⚠️  No active keywords found. Add some keywords first!")
		return
	}

	log.Printf("📋 Found %d active keywords to process:\n", len(keywords))
	for i, k := range keywords {
		log.Printf("  %d. %s (engines: %v)\n", i+1, k.Keyword, k.SearchEngines)
	}

	log.Println("\n🚀 Starting manual check...")

	googleScraper := scraper.NewGoogleScraper()
	bingScraper := scraper.NewBingScraper()
	yahooScraper := scraper.NewYahooScraper()
	scheduler := job.NewScheduler(keywordRepo, googleScraper, bingScraper, yahooScraper, loc)

	if err := scheduler.RunDailyCheck(ctx); err != nil {
		log.Fatalf("Error during check: %v", err)
	}

	log.Println("\n✅ Manual check completed!")
}
