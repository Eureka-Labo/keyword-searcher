package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"keyword-rank-tracker/internal/domain"
	"keyword-rank-tracker/internal/repository"
	"keyword-rank-tracker/pkg/googleads"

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
		fmt.Printf("❌ Failed to connect to database: %v\n", err)
		return
	}
	defer db.Close()

	googleAdsClient, err := googleads.NewClient()
	if err != nil {
		fmt.Printf("❌ Failed to initialize Google Ads client: %v\n", err)
		return
	}

	groupRepo := repository.NewKeywordGroupRepository(db)
	volumeHistoryRepo := repository.NewSearchVolumeHistoryRepository(db)

	ctx := context.Background()

	// Get all groups (including inactive)
	var groups []domain.KeywordGroup
	query := `SELECT * FROM keyword_groups ORDER BY base_keyword`
	if err := db.SelectContext(ctx, &groups, query); err != nil {
		fmt.Printf("❌ Failed to get groups: %v\n", err)
		return
	}

	fmt.Printf("🔄 Updating search volumes for %d keyword groups\n\n", len(groups))

	updated := 0
	for _, group := range groups {
		// Skip if updated recently (within 24 hours)
		if group.LastVolumeCheck != nil && time.Since(*group.LastVolumeCheck) < 24*time.Hour {
			fmt.Printf("⏭️  Skipping '%s' (updated recently: %d searches/month)\n",
				group.BaseKeyword, *group.SearchVolume)
			continue
		}

		fmt.Printf("🔍 Fetching volume for '%s'...\n", group.BaseKeyword)

		volume, err := googleAdsClient.GetSearchVolumeForKeyword(ctx, group.BaseKeyword)
		if err != nil {
			fmt.Printf("  ❌ Error: %v\n", err)
			continue
		}

		volumeInt := int(volume.MonthlySearches)
		group.SearchVolume = &volumeInt
		now := time.Now()
		group.LastVolumeCheck = &now

		if err := groupRepo.Update(ctx, &group); err != nil {
			fmt.Printf("  ❌ Failed to update group: %v\n", err)
			continue
		}

		history := &domain.SearchVolumeHistory{
			ID:           uuid.New(),
			BaseKeyword:  group.BaseKeyword,
			SearchVolume: volumeInt,
			RecordedAt:   time.Now(),
			Source:       "google_ads",
		}
		volumeHistoryRepo.RecordSearchVolume(ctx, history)

		status := ""
		if !group.IsActive {
			status = " (inactive)"
		}
		fmt.Printf("  ✅ Updated '%s'%s: %d searches/month\n", group.BaseKeyword, status, volumeInt)
		updated++

		time.Sleep(1 * time.Second) // Rate limiting
	}

	fmt.Printf("\n✅ Complete! Updated %d/%d groups\n", updated, len(groups))
}
