package scraper

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/playwright-community/playwright-go"
)

type PlaywrightScraper struct {
	pw      *playwright.Playwright
	browser playwright.Browser
}

func NewPlaywrightScraper() (*PlaywrightScraper, error) {
	// Note: Playwright browsers must be installed in the Docker image
	// The Dockerfile uses mcr.microsoft.com/playwright which has browsers pre-installed
	return &PlaywrightScraper{}, nil
}

func (s *PlaywrightScraper) init() error {
	if s.browser != nil {
		return nil
	}

	pw, err := playwright.Run()
	if err != nil {
		return fmt.Errorf("could not start playwright: %v", err)
	}
	s.pw = pw

	browser, err := pw.Chromium.Launch(playwright.BrowserTypeLaunchOptions{
		Headless: playwright.Bool(true),
		Args: []string{
			"--disable-blink-features=AutomationControlled",
			"--disable-web-security",
			"--disable-features=IsolateOrigins,site-per-process",
		},
	})
	if err != nil {
		return fmt.Errorf("could not launch browser: %v", err)
	}
	s.browser = browser

	return nil
}

func (s *PlaywrightScraper) Close() error {
	if s.browser != nil {
		if err := s.browser.Close(); err != nil {
			return err
		}
	}
	if s.pw != nil {
		if err := s.pw.Stop(); err != nil {
			return err
		}
	}
	return nil
}

func (s *PlaywrightScraper) SearchGoogle(ctx context.Context, keyword string) ([]SearchResult, error) {
	if err := s.init(); err != nil {
		return nil, err
	}

	context, err := s.browser.NewContext(playwright.BrowserNewContextOptions{
		UserAgent: playwright.String("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"),
	})
	if err != nil {
		return nil, err
	}
	defer context.Close()

	page, err := context.NewPage()
	if err != nil {
		return nil, err
	}

	// Navigate to Google
	if _, err := page.Goto(fmt.Sprintf("https://www.google.com/search?q=%s", strings.ReplaceAll(keyword, " ", "+")), playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateNetworkidle,
	}); err != nil {
		return nil, fmt.Errorf("could not goto: %v", err)
	}

	// Wait for results
	_, err = page.WaitForSelector("div[data-async-context]", playwright.PageWaitForSelectorOptions{
		Timeout: playwright.Float(10000),
	})
	if err != nil {
		// Try alternative selector
		_, err = page.WaitForSelector("#search", playwright.PageWaitForSelectorOptions{
			Timeout: playwright.Float(10000),
		})
		if err != nil {
			return nil, fmt.Errorf("could not find search results: %v", err)
		}
	}

	// Extract results
	results, err := page.Evaluate(`() => {
		const results = [];
		const elements = document.querySelectorAll('div[data-async-context] h3, #search h3');
		elements.forEach((el, index) => {
			const link = el.closest('a') || el.parentElement?.querySelector('a');
			if (link) {
				results.push({
					position: index + 1,
					title: el.innerText,
					url: link.href
				});
			}
		});
		return results.slice(0, 10);
	}`)
	if err != nil {
		return nil, fmt.Errorf("could not evaluate: %v", err)
	}

	// Parse results
	var searchResults []SearchResult
	if items, ok := results.([]interface{}); ok {
		for _, item := range items {
			if data, ok := item.(map[string]interface{}); ok {
				position := 0
				if p, ok := data["position"].(float64); ok {
					position = int(p)
				}
				title := ""
				if t, ok := data["title"].(string); ok {
					title = t
				}
				url := ""
				if u, ok := data["url"].(string); ok {
					url = u
				}

				searchResults = append(searchResults, SearchResult{
					Position: position,
					Title:    title,
					URL:      url,
					Engine:   "google",
				})
			}
		}
	}

	// Add delay to avoid rate limiting
	time.Sleep(2 * time.Second)

	return searchResults, nil
}

func (s *PlaywrightScraper) SearchBing(ctx context.Context, keyword string) ([]SearchResult, error) {
	if err := s.init(); err != nil {
		return nil, err
	}

	context, err := s.browser.NewContext(playwright.BrowserNewContextOptions{
		UserAgent: playwright.String("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36 Edg/120.0.0.0"),
	})
	if err != nil {
		return nil, err
	}
	defer context.Close()

	page, err := context.NewPage()
	if err != nil {
		return nil, err
	}

	if _, err := page.Goto(fmt.Sprintf("https://www.bing.com/search?q=%s", strings.ReplaceAll(keyword, " ", "+")), playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateNetworkidle,
	}); err != nil {
		return nil, fmt.Errorf("could not goto: %v", err)
	}

	_, err = page.WaitForSelector("#b_results", playwright.PageWaitForSelectorOptions{
		Timeout: playwright.Float(10000),
	})
	if err != nil {
		return nil, fmt.Errorf("could not find search results: %v", err)
	}

	results, err := page.Evaluate(`() => {
		const results = [];
		const elements = document.querySelectorAll('#b_results h2');
		elements.forEach((el, index) => {
			const link = el.querySelector('a');
			if (link) {
				results.push({
					position: index + 1,
					title: link.innerText,
					url: link.href
				});
			}
		});
		return results.slice(0, 10);
	}`)
	if err != nil {
		return nil, fmt.Errorf("could not evaluate: %v", err)
	}

	var searchResults []SearchResult
	if items, ok := results.([]interface{}); ok {
		for _, item := range items {
			if data, ok := item.(map[string]interface{}); ok {
				position := 0
				if p, ok := data["position"].(float64); ok {
					position = int(p)
				}
				title := ""
				if t, ok := data["title"].(string); ok {
					title = t
				}
				url := ""
				if u, ok := data["url"].(string); ok {
					url = u
				}

				searchResults = append(searchResults, SearchResult{
					Position: position,
					Title:    title,
					URL:      url,
					Engine:   "bing",
				})
			}
		}
	}

	time.Sleep(2 * time.Second)
	return searchResults, nil
}

// CheckAutocompleteGoogle checks if a keyword appears in Google autocomplete suggestions
func (s *PlaywrightScraper) CheckAutocompleteGoogle(ctx context.Context, baseKeyword, targetKeyword string) (*AutocompleteResult, error) {
	if err := s.init(); err != nil {
		return nil, err
	}

	context, err := s.browser.NewContext(playwright.BrowserNewContextOptions{
		UserAgent: playwright.String("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"),
	})
	if err != nil {
		return nil, err
	}
	defer context.Close()

	page, err := context.NewPage()
	if err != nil {
		return nil, err
	}

	// Create screenshots directory
	screenshotDir := "/app/screenshots"
	os.MkdirAll(screenshotDir, 0755)

	// Navigate to Google
	if _, err := page.Goto("https://www.google.com", playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateNetworkidle,
	}); err != nil {
		return nil, fmt.Errorf("could not goto Google: %v", err)
	}

	// Take screenshot of initial page
	timestamp := time.Now().Format("20060102_150405")
	screenshotPath := fmt.Sprintf("%s/autocomplete_%s_%s.png", screenshotDir, strings.ReplaceAll(baseKeyword, " ", "_"), timestamp)
	if _, err := page.Screenshot(playwright.PageScreenshotOptions{
		Path:     playwright.String(screenshotPath),
		FullPage: playwright.Bool(false),
	}); err != nil {
		log.Printf("Warning: could not take initial screenshot: %v", err)
	}

	// Find search box and type slowly to trigger autocomplete
	searchBox := page.Locator("textarea[name='q']").First()
	if searchBox == nil {
		return nil, fmt.Errorf("could not find search box")
	}

	// Type character by character to trigger autocomplete
	for _, char := range baseKeyword {
		if err := searchBox.Type(string(char), playwright.LocatorTypeOptions{
			Delay: playwright.Float(50),
		}); err != nil {
			return nil, fmt.Errorf("failed to type: %v", err)
		}
		time.Sleep(100 * time.Millisecond)
	}

	// Wait for autocomplete dropdown
	time.Sleep(2 * time.Second)

	result := &AutocompleteResult{
		Appeared:       false,
		Position:       -1,
		AllSuggestions: []string{},
	}

	// Take screenshot with autocomplete dropdown visible
	screenshotPathWithDropdown := fmt.Sprintf("%s/autocomplete_%s_%s_dropdown.png", screenshotDir, strings.ReplaceAll(baseKeyword, " ", "_"), timestamp)
	if _, err := page.Screenshot(playwright.PageScreenshotOptions{
		Path:     playwright.String(screenshotPathWithDropdown),
		FullPage: playwright.Bool(false),
	}); err != nil {
		log.Printf("Warning: could not take dropdown screenshot: %v", err)
	}
	result.ScreenshotPath = screenshotPathWithDropdown

	// Try to get suggestions using JavaScript
	suggestions, err := page.Evaluate(`() => {
		const items = [];
		const elements = document.querySelectorAll('ul[role="listbox"] li, div[role="listbox"] div[role="option"]');
		elements.forEach((el, index) => {
			const text = el.innerText || el.textContent;
			if (text) {
				items.push(text.trim());
			}
		});
		return items;
	}`)
	if err != nil {
		// Try alternative method
		suggestions, err = page.Evaluate(`() => {
			const items = [];
			const elements = document.querySelectorAll('ul li.sbct, .suggestions li');
			elements.forEach((el) => {
				const text = el.innerText || el.textContent;
				if (text) {
					items.push(text.trim());
				}
			});
			return items;
		}`)
	}

	if err == nil {
		if items, ok := suggestions.([]interface{}); ok {
			// Extract target phrase (what comes after base keyword)
			targetPhrase := ""
			if strings.HasPrefix(targetKeyword, baseKeyword) {
				targetPhrase = strings.TrimSpace(strings.TrimPrefix(targetKeyword, baseKeyword))
			}

			for i, item := range items {
				if text, ok := item.(string); ok {
					result.AllSuggestions = append(result.AllSuggestions, text)

					// Check if this suggestion contains the target phrase
					// targetPhrase is the specific part we're looking for (e.g., "Eureka Labo")
					if targetPhrase != "" && strings.Contains(text, targetPhrase) {
						result.Appeared = true
						result.Position = i + 1
					}
				}
			}
		}
	}

	// Close search box
	if err := page.Keyboard().Press("Escape"); err != nil {
		// Ignore error
	}

	time.Sleep(1 * time.Second)
	return result, nil
}

func (s *PlaywrightScraper) SearchYahoo(ctx context.Context, keyword string) ([]SearchResult, error) {
	if err := s.init(); err != nil {
		return nil, err
	}

	context, err := s.browser.NewContext(playwright.BrowserNewContextOptions{
		UserAgent: playwright.String("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"),
	})
	if err != nil {
		return nil, err
	}
	defer context.Close()

	page, err := context.NewPage()
	if err != nil {
		return nil, err
	}

	if _, err := page.Goto(fmt.Sprintf("https://search.yahoo.co.jp/search?p=%s", strings.ReplaceAll(keyword, " ", "+")), playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateNetworkidle,
	}); err != nil {
		return nil, fmt.Errorf("could not goto: %v", err)
	}

	_, err = page.WaitForSelector("#contents", playwright.PageWaitForSelectorOptions{
		Timeout: playwright.Float(10000),
	})
	if err != nil {
		return nil, fmt.Errorf("could not find search results: %v", err)
	}

	results, err := page.Evaluate(`() => {
		const results = [];
		const elements = document.querySelectorAll('#contents h3');
		elements.forEach((el, index) => {
			const link = el.querySelector('a');
			if (link) {
				results.push({
					position: index + 1,
					title: link.innerText,
					url: link.href
				});
			}
		});
		return results.slice(0, 10);
	}`)
	if err != nil {
		return nil, fmt.Errorf("could not evaluate: %v", err)
	}

	var searchResults []SearchResult
	if items, ok := results.([]interface{}); ok {
		for _, item := range items {
			if data, ok := item.(map[string]interface{}); ok {
				position := 0
				if p, ok := data["position"].(float64); ok {
					position = int(p)
				}
				title := ""
				if t, ok := data["title"].(string); ok {
					title = t
				}
				url := ""
				if u, ok := data["url"].(string); ok {
					url = u
				}

				searchResults = append(searchResults, SearchResult{
					Position: position,
					Title:    title,
					URL:      url,
					Engine:   "yahoo",
				})
			}
		}
	}

	time.Sleep(2 * time.Second)
	return searchResults, nil
}
