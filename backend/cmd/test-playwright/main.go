package main

import (
	"fmt"
	"log"
	"time"

	"github.com/playwright-community/playwright-go"
)

func main() {
	fmt.Println("🎭 Testing Playwright in Docker container...")

	pw, err := playwright.Run()
	if err != nil {
		log.Fatalf("❌ Failed to start Playwright: %v", err)
	}
	defer pw.Stop()

	fmt.Println("✅ Playwright started successfully")

	browser, err := pw.Chromium.Launch()
	if err != nil {
		log.Fatalf("❌ Failed to launch browser: %v", err)
	}
	defer browser.Close()

	fmt.Println("✅ Browser launched successfully")

	context, err := browser.NewContext()
	if err != nil {
		log.Fatalf("❌ Failed to create context: %v", err)
	}

	page, err := context.NewPage()
	if err != nil {
		log.Fatalf("❌ Failed to create page: %v", err)
	}

	// Test navigating to Google
	fmt.Println("🌐 Navigating to Google...")
	if _, err = page.Goto("https://www.google.com"); err != nil {
		log.Fatalf("❌ Failed to navigate: %v", err)
	}

	fmt.Println("✅ Successfully navigated to Google")

	// Take a screenshot
	fmt.Println("📸 Taking screenshot...")
	if _, err = page.Screenshot(playwright.PageScreenshotOptions{
		Path: playwright.String("/tmp/test-screenshot.png"),
	}); err != nil {
		log.Fatalf("❌ Failed to take screenshot: %v", err)
	}

	fmt.Println("✅ Screenshot saved to /tmp/test-screenshot.png")

	// Test autocomplete by typing
	fmt.Println("⌨️  Testing autocomplete...")
	searchBox := page.Locator("textarea[name='q']").First()
	if searchBox == nil {
		log.Fatal("❌ Failed to find search box")
	}

	if err := searchBox.Type("渋谷 スタートアップ", playwright.LocatorTypeOptions{
		Delay: playwright.Float(100),
	}); err != nil {
		log.Fatalf("❌ Failed to type: %v", err)
	}

	// Wait for autocomplete suggestions
	time.Sleep(2 * time.Second)

	// Get suggestions
	suggestions, err := page.Locator("ul[role='listbox'] li span").All()
	if err != nil {
		log.Printf("⚠️  Could not get suggestions: %v", err)
	} else {
		fmt.Printf("📝 Found %d autocomplete suggestions:\n", len(suggestions))
		for i, suggestion := range suggestions {
			text, _ := suggestion.TextContent()
			fmt.Printf("  %d. %s\n", i+1, text)
		}
	}

	fmt.Println("\n✅ Playwright test completed successfully!")
	fmt.Println("The worker container is ready to use Playwright for scraping.")
}
