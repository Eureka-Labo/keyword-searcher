package main

import (
	"context"
	"log"
	"os"

	"keyword-rank-tracker/internal/domain"
	"keyword-rank-tracker/internal/repository"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func main() {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgresql://krt_user:krt_password@localhost:5432/keywordtracker?sslmode=disable"
	}

	db, err := sqlx.Connect("postgres", databaseURL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	groupRepo := repository.NewKeywordGroupRepository(db)
	volumeHistoryRepo := repository.NewSearchVolumeHistoryRepository(db)

	ctx := context.Background()

	// Get all active groups
	groups, err := groupRepo.GetActiveGroups(ctx)
	if err != nil {
		log.Fatal("Failed to get groups:", err)
	}

	log.Printf("🔄 Setting mock search volumes for %d keywords\n", len(groups))

	// Mock search volumes based on keyword popularity (in real scenario, this comes from Google Ads)
	mockVolumes := map[string]int{
		"渋谷":    1500,
		"東京":    5000,
		"カフェ":   800,
		"レストラン": 600,
		"服":     1200,
	}

	for _, group := range groups {
		volume, exists := mockVolumes[group.BaseKeyword]
		if !exists {
			// Generate a realistic mock volume between 100-2000
			volume = 500 + len(group.BaseKeyword)*100
			if volume > 2000 {
				volume = 2000
			}
		}

		// Record in history
		history := &domain.SearchVolumeHistory{
			ID:           uuid.New(),
			BaseKeyword:  group.BaseKeyword,
			SearchVolume: volume,
			Source:       "mock",
		}

		if err := volumeHistoryRepo.RecordSearchVolume(ctx, history); err != nil {
			log.Printf("  ❌ Failed to record history for '%s': %v\n", group.BaseKeyword, err)
			continue
		}

		// Update group
		group.SearchVolume = &volume
		if err := groupRepo.Update(ctx, &group); err != nil {
			log.Printf("  ❌ Failed to update group '%s': %v\n", group.BaseKeyword, err)
			continue
		}

		log.Printf("  ✅ Set '%s' to %d searches/month (mock)\n", group.BaseKeyword, volume)
	}

	log.Println("✅ Mock search volumes set!")
	log.Println("")
	log.Println("⚠️  Note: These are estimated values for development.")
	log.Println("   To get real search volumes from Google Ads:")
	log.Println("   1. Run ./setup-google-ads.sh to get a refresh token")
	log.Println("   2. Then run: go run ./cmd/refresh-volumes/main.go")
}
