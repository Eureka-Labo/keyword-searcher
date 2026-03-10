package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"keyword-rank-tracker/internal/domain"
	"keyword-rank-tracker/internal/repository"
	dataforseo "keyword-rank-tracker/pkg/dataforseo"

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

	// Initialize DataForSEO client
	dataforseoClient, err := dataforseo.NewDataForSEOClient()
	if err != nil {
		log.Fatal("Failed to initialize DataForSEO client:", err)
	}

	groupRepo := repository.NewKeywordGroupRepository(db)
	volumeHistoryRepo := repository.NewSearchVolumeHistoryRepository(db)

	ctx := context.Background()

	// Get all groups
	var groups []domain.KeywordGroup
	query := `SELECT * FROM keyword_groups WHERE is_active = true ORDER BY base_keyword`
	if err := db.SelectContext(ctx, &groups, query); err != nil {
		log.Fatal("Failed to get groups:", err)
	}

	log.Printf("🔄 Updating search volumes for %d keyword groups\n\n", len(groups))

	for _, group := range groups {
		log.Printf("🔍 Fetching volume for '%s'...\n", group.BaseKeyword)

		volume, err := dataforseoClient.GetSearchVolumeForKeyword(ctx, group.BaseKeyword)
		if err != nil {
			log.Printf("  ❌ Error: %v\n", err)
			continue
		}

		volumeInt := int(volume.MonthlySearches)
		now := time.Now()
		group.SearchVolume = &volumeInt
		group.LastVolumeCheck = &now

		// Record in history
		history := &domain.SearchVolumeHistory{
			ID:           uuid.New(),
			BaseKeyword:  group.BaseKeyword,
			SearchVolume: volumeInt,
			RecordedAt:   time.Now(),
			Source:       "dataforseo",
		}
		if err := volumeHistoryRepo.RecordSearchVolume(ctx, history); err != nil {
			log.Printf("  ⚠️  Failed to record history: %v\n", err)
		}

		// Update group
		if err := groupRepo.Update(ctx, &group); err != nil {
			log.Printf("  ❌ Failed to update group: %v\n", err)
			continue
		}

		log.Printf("  ✅ Updated '%s': %d searches/month\n", group.BaseKeyword, volumeInt)
	}

	fmt.Println("\n✅ Done!")
}
