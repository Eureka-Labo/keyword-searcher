package scraper

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// SuggestionResult holds autocomplete suggestions
type SuggestionResult struct {
	Keyword     string   `json:"keyword"`
	Suggestions []string `json:"suggestions"`
	Engine      string   `json:"engine"`
}

// GetAutocompleteSuggestions fetches autocomplete suggestions from Google
func GetAutocompleteSuggestions(ctx context.Context, keyword string) (*SuggestionResult, error) {
	// Google autocomplete API endpoint
	apiURL := fmt.Sprintf("http://suggestqueries.google.com/complete/search?client=firefox&q=%s", url.QueryEscape(keyword))

	req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		return nil, err
	}

	// Set headers to mimic browser
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch suggestions: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// Google returns JSON array: [query, [suggestions]]
	var result []interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse suggestions: %v", err)
	}

	if len(result) < 2 {
		return &SuggestionResult{
			Keyword:     keyword,
			Suggestions: []string{},
			Engine:      "google",
		}, nil
	}

	// Extract suggestions
	var suggestions []string
	if suggestionArray, ok := result[1].([]interface{}); ok {
		for _, s := range suggestionArray {
			if str, ok := s.(string); ok {
				suggestions = append(suggestions, str)
			}
		}
	}

	return &SuggestionResult{
		Keyword:     keyword,
		Suggestions: suggestions,
		Engine:      "google",
	}, nil
}

// GetBingSuggestions fetches autocomplete suggestions from Bing
func GetBingSuggestions(ctx context.Context, keyword string) (*SuggestionResult, error) {
	// Bing autocomplete API
	apiURL := fmt.Sprintf("https://api.bing.microsoft.com/v7.0/Suggestions?q=%s", url.QueryEscape(keyword))

	req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		// Fallback: try Yahoo if Bing fails
		return GetYahooSuggestions(ctx, keyword)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return GetYahooSuggestions(ctx, keyword)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return GetYahooSuggestions(ctx, keyword)
	}

	var suggestions []string
	if suggestionGroups, ok := result["suggestionGroups"].([]interface{}); ok {
		for _, group := range suggestionGroups {
			if g, ok := group.(map[string]interface{}); ok {
				if searchSuggestions, ok := g["searchSuggestions"].([]interface{}); ok {
					for _, s := range searchSuggestions {
						if suggestion, ok := s.(map[string]interface{}); ok {
							if query, ok := suggestion["query"].(string); ok {
								suggestions = append(suggestions, query)
							}
						}
					}
				}
			}
		}
	}

	return &SuggestionResult{
		Keyword:     keyword,
		Suggestions: suggestions,
		Engine:      "bing",
	}, nil
}

// GetYahooSuggestions fetches autocomplete suggestions from Yahoo Japan
func GetYahooSuggestions(ctx context.Context, keyword string) (*SuggestionResult, error) {
	// Yahoo Japan autocomplete
	apiURL := fmt.Sprintf("https://search.yahoo.co.jp/sugg/ff?output=json&command=%s", url.QueryEscape(keyword))

	req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch Yahoo suggestions: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// Clean up JSONP wrapper if present
	bodyStr := string(body)
	bodyStr = strings.TrimPrefix(bodyStr, "ff(")
	bodyStr = strings.TrimSuffix(bodyStr, ")")

	var result map[string]interface{}
	if err := json.Unmarshal([]byte(bodyStr), &result); err != nil {
		return nil, fmt.Errorf("failed to parse Yahoo suggestions: %v", err)
	}

	var suggestions []string
	if suggestionArray, ok := result["gossip"].([]interface{}); ok {
		for _, item := range suggestionArray {
			if suggestion, ok := item.(map[string]interface{}); ok {
				if query, ok := suggestion["q"].(string); ok {
					suggestions = append(suggestions, query)
				}
			}
		}
	}

	return &SuggestionResult{
		Keyword:     keyword,
		Suggestions: suggestions,
		Engine:      "yahoo",
	}, nil
}

// GetAllSuggestions fetches suggestions from all engines and combines them
func GetAllSuggestions(ctx context.Context, keyword string) ([]string, error) {
	// Get Google suggestions
	googleResult, err := GetAutocompleteSuggestions(ctx, keyword)
	if err != nil {
		googleResult = &SuggestionResult{Suggestions: []string{}}
	}

	// Get Yahoo suggestions
	yahooResult, err := GetYahooSuggestions(ctx, keyword)
	if err != nil {
		yahooResult = &SuggestionResult{Suggestions: []string{}}
	}

	// Combine and deduplicate
	suggestionMap := make(map[string]bool)
	for _, s := range googleResult.Suggestions {
		suggestionMap[s] = true
	}
	for _, s := range yahooResult.Suggestions {
		suggestionMap[s] = true
	}

	// Convert back to slice
	var combined []string
	for s := range suggestionMap {
		combined = append(combined, s)
	}

	return combined, nil
}
