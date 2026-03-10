package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"keyword-rank-tracker/internal/scraper"
)

func main() {
	fmt.Println("🎭 Testing Playwright Scraping...")
	fmt.Println("================================")

	// Create Google scraper
	googleScraper := scraper.NewGoogleScraper()
	ctx := context.Background()

	// Test 1: Search for a keyword
	fmt.Println("\n🔍 Test 1: Searching Google for '渋谷 スタートアップ'")
	fmt.Println("------------------------------------------------")

	results, err := googleScraper.Search(ctx, "渋谷 スタートアップ")
	if err != nil {
		log.Printf("❌ Search failed: %v", err)
	} else {
		fmt.Printf("✅ Found %d results:\n", len(results))
		for _, r := range results {
			fmt.Printf("  #%d: %s\n", r.Position, r.Title)
			fmt.Printf("      URL: %s\n", r.URL)
		}
	}

	// Test 2: Check autocomplete
	fmt.Println("\n🔍 Test 2: Checking autocomplete for '渋谷'")
	fmt.Println("------------------------------------------------")
	fmt.Println("Typing: '渋谷'")
	fmt.Println("Looking for: '渋谷 スタートアップ' in suggestions")

	acResult, err := googleScraper.CheckAutocomplete(ctx, "渋谷", "渋谷 スタートアップ")
	if err != nil {
		log.Printf("❌ Autocomplete check failed: %v", err)
	} else {
		if acResult.Appeared {
			fmt.Printf("✅ SUCCESS! '%s' appeared in autocomplete at position #%d\n",
				"渋谷 スタートアップ", acResult.Position)
		} else {
			fmt.Printf("⚠️  '%s' did NOT appear in autocomplete\n", "渋谷 スタートアップ")
		}

		fmt.Printf("\n📋 All suggestions found (%d total):\n", len(acResult.AllSuggestions))
		for i, suggestion := range acResult.AllSuggestions {
			fmt.Printf("  %d. %s\n", i+1, suggestion)
		}
	}

	fmt.Println("\n================================")
	fmt.Println("✅ Test completed!")

	// Keep alive for a bit
	time.Sleep(5 * time.Second)
}
