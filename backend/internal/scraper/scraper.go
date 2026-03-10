package scraper

import (
	"context"
	"time"

	"github.com/playwright-community/playwright-go"
)

type SearchResult struct {
	Position int
	Title    string
	URL      string
	Engine   string
}

type AutocompleteResult struct {
	Appeared       bool
	Position       int
	AllSuggestions []string
	ScreenshotPath string
}

// GoogleScraper wrapper for PlaywrightScraper
type GoogleScraper struct {
	pw *PlaywrightScraper
}

func NewGoogleScraper() *GoogleScraper {
	return &GoogleScraper{}
}

func (s *GoogleScraper) Search(ctx context.Context, keyword string) ([]SearchResult, error) {
	if s.pw == nil {
		pw, err := NewPlaywrightScraper()
		if err != nil {
			return nil, err
		}
		s.pw = pw
	}
	return s.pw.SearchGoogle(ctx, keyword)
}

func (s *GoogleScraper) CheckAutocomplete(ctx context.Context, baseKeyword, targetKeyword string) (*AutocompleteResult, error) {
	if s.pw == nil {
		pw, err := NewPlaywrightScraper()
		if err != nil {
			return nil, err
		}
		s.pw = pw
	}
	return s.pw.CheckAutocompleteGoogle(ctx, baseKeyword, targetKeyword)
}

type BingScraper struct {
	pw *PlaywrightScraper
}

func NewBingScraper() *BingScraper {
	return &BingScraper{}
}

func (s *BingScraper) Search(ctx context.Context, keyword string) ([]SearchResult, error) {
	if s.pw == nil {
		pw, err := NewPlaywrightScraper()
		if err != nil {
			return nil, err
		}
		s.pw = pw
	}
	return s.pw.SearchBing(ctx, keyword)
}

func (s *BingScraper) CheckAutocomplete(ctx context.Context, baseKeyword, targetKeyword string) (*AutocompleteResult, error) {
	// Bing autocomplete not yet implemented with Playwright
	time.Sleep(2 * time.Second)
	return &AutocompleteResult{
		Appeared:       false,
		Position:       -1,
		AllSuggestions: []string{},
	}, nil
}

type YahooScraper struct {
	pw *PlaywrightScraper
}

func NewYahooScraper() *YahooScraper {
	return &YahooScraper{}
}

func (s *YahooScraper) Search(ctx context.Context, keyword string) ([]SearchResult, error) {
	if s.pw == nil {
		pw, err := NewPlaywrightScraper()
		if err != nil {
			return nil, err
		}
		s.pw = pw
	}
	return s.pw.SearchYahoo(ctx, keyword)
}

func (s *YahooScraper) CheckAutocomplete(ctx context.Context, baseKeyword, targetKeyword string) (*AutocompleteResult, error) {
	// Yahoo autocomplete not yet implemented with Playwright
	time.Sleep(2 * time.Second)
	return &AutocompleteResult{
		Appeared:       false,
		Position:       -1,
		AllSuggestions: []string{},
	}, nil
}

// CheckAutocomplete is a helper for backward compatibility
func CheckAutocomplete(ctx context.Context, baseKeyword, targetKeyword, engine string) (*AutocompleteResult, error) {
	scraper := NewGoogleScraper()
	return scraper.CheckAutocomplete(ctx, baseKeyword, targetKeyword)
}

// ensure Playwright types are available
var _ = playwright.BrowserTypeLaunchOptions{}
