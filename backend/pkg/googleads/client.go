package googleads

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// TokenResponse represents OAuth2 token response
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
}

// Client is a Google Ads API client
type Client struct {
	developerToken string
	customerID     string
	clientID       string
	clientSecret   string
	refreshToken   string
	accessToken    string
	tokenExpiry    time.Time
	httpClient     *http.Client
}

// SearchVolume holds search volume data for a keyword
type SearchVolume struct {
	Keyword         string
	MonthlySearches int64
	Competition     float64
	CPC             float64
}

// NewClient creates a new Google Ads API client
func NewClient() (*Client, error) {
	developerToken := os.Getenv("GOOGLE_ADS_DEVELOPER_TOKEN")
	customerID := os.Getenv("GOOGLE_ADS_CUSTOMER_ID")
	clientID := os.Getenv("GOOGLE_ADS_CLIENT_ID")
	clientSecret := os.Getenv("GOOGLE_ADS_CLIENT_SECRET")
	refreshToken := os.Getenv("GOOGLE_ADS_REFRESH_TOKEN")

	if developerToken == "" || customerID == "" {
		return nil, fmt.Errorf("GOOGLE_ADS_DEVELOPER_TOKEN and GOOGLE_ADS_CUSTOMER_ID must be set")
	}

	if clientID == "" || clientSecret == "" || refreshToken == "" {
		return nil, fmt.Errorf("GOOGLE_ADS_CLIENT_ID, GOOGLE_ADS_CLIENT_SECRET, and GOOGLE_ADS_REFRESH_TOKEN must be set. Run ./setup-google-ads.sh first")
	}

	// Remove dashes from customer ID
	customerID = strings.ReplaceAll(customerID, "-", "")

	return &Client{
		developerToken: developerToken,
		customerID:     customerID,
		clientID:       clientID,
		clientSecret:   clientSecret,
		refreshToken:   refreshToken,
		httpClient:     &http.Client{Timeout: 30 * time.Second},
	}, nil
}

// getAccessToken gets a valid access token, refreshing if necessary
func (c *Client) getAccessToken(ctx context.Context) (string, error) {
	// Check if current token is still valid (with 5 minute buffer)
	if c.accessToken != "" && time.Now().Before(c.tokenExpiry.Add(-5*time.Minute)) {
		return c.accessToken, nil
	}

	// Refresh the token
	data := fmt.Sprintf(
		"client_id=%s&client_secret=%s&refresh_token=%s&grant_type=refresh_token",
		c.clientID, c.clientSecret, c.refreshToken,
	)

	req, err := http.NewRequestWithContext(ctx, "POST", "https://oauth2.googleapis.com/token", strings.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("failed to create token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to refresh token: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("token refresh failed: %s - %s", resp.Status, string(body))
	}

	var tokenResp TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return "", fmt.Errorf("failed to decode token response: %w", err)
	}

	c.accessToken = tokenResp.AccessToken
	c.tokenExpiry = time.Now().Add(time.Duration(tokenResp.ExpiresIn) * time.Second)

	return c.accessToken, nil
}

// googleAdsRequest represents a Google Ads API request
type googleAdsRequest struct {
	CustomerID string `json:"customer_id"`
	Query      string `json:"query"`
	PageSize   int    `json:"page_size,omitempty"`
	PageToken  string `json:"page_token,omitempty"`
}

// keywordPlanIdea represents the response from Keyword Plan Idea service
type keywordPlanIdea struct {
	Keyword      string  `json:"keyword"`
	SearchVolume int64   `json:"search_volume"`
	Competition  float64 `json:"competition"`
	CPC          float64 `json:"cpc"`
}

// GetSearchVolumes fetches search volume data for keywords using Google Ads API
func (c *Client) GetSearchVolumes(ctx context.Context, keywords []string) ([]SearchVolume, error) {
	if c == nil {
		return nil, fmt.Errorf("Google Ads client not initialized")
	}

	if len(keywords) == 0 {
		return []SearchVolume{}, nil
	}

	// Get access token
	accessToken, err := c.getAccessToken(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get access token: %w", err)
	}

	// Build the query for KeywordPlanIdeaService
	// Use Google Ads API v16
	apiURL := fmt.Sprintf("https://googleads.googleapis.com/v16/customers/%s/keywordPlanIdeas:generate", c.customerID)

	// Build request body according to Google Ads API spec
	requestBody := map[string]interface{}{
		"customerId": c.customerID,
		"language":   "languageConstants/1005", // Japanese
		"geoTargetConstants": []string{
			"geoTargetConstants/2392", // Japan
		},
		"keywordPlanNetwork": "GOOGLE_SEARCH",
		"keywordSeed": map[string]interface{}{
			"keywords": keywords,
		},
	}

	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", apiURL, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("developer-token", c.developerToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to call Google Ads API: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Google Ads API error: %s - %s", resp.Status, string(body))
	}

	// Parse response
	var result struct {
		Results []struct {
			KeywordIdea struct {
				Text               string `json:"text"`
				KeywordIdeaMetrics struct {
					AvgMonthlySearches     int64   `json:"avgMonthlySearches"`
					Competition            float64 `json:"competition"`
					LowTopOfPageBidMicros  int64   `json:"lowTopOfPageBidMicros"`
					HighTopOfPageBidMicros int64   `json:"highTopOfPageBidMicros"`
				} `json:"keywordIdeaMetrics"`
			} `json:"keywordIdea"`
		} `json:"results"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse Google Ads API response: %w - body: %s", err, string(body))
	}

	// Convert to SearchVolume
	volumeMap := make(map[string]SearchVolume)
	for _, r := range result.Results {
		metrics := r.KeywordIdea.KeywordIdeaMetrics
		cpc := float64(metrics.LowTopOfPageBidMicros+metrics.HighTopOfPageBidMicros) / 2 / 1000000
		if cpc == 0 && metrics.HighTopOfPageBidMicros > 0 {
			cpc = float64(metrics.HighTopOfPageBidMicros) / 1000000
		}

		volumeMap[r.KeywordIdea.Text] = SearchVolume{
			Keyword:         r.KeywordIdea.Text,
			MonthlySearches: metrics.AvgMonthlySearches,
			Competition:     metrics.Competition,
			CPC:             cpc,
		}
	}

	// Build result in same order as input
	var results []SearchVolume
	for _, keyword := range keywords {
		if vol, exists := volumeMap[keyword]; exists {
			results = append(results, vol)
		} else {
			// Return zero values for keywords not found
			results = append(results, SearchVolume{
				Keyword:         keyword,
				MonthlySearches: 0,
				Competition:     0,
				CPC:             0,
			})
		}
	}

	return results, nil
}

// getMockData returns mock search volume data (fallback)
// GetSearchVolumeForKeyword fetches search volume for a single keyword
func (c *Client) GetSearchVolumeForKeyword(ctx context.Context, keyword string) (*SearchVolume, error) {
	results, err := c.GetSearchVolumes(ctx, []string{keyword})
	if err != nil {
		return nil, err
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("no data found for keyword: %s", keyword)
	}

	return &results[0], nil
}

// ValidateCredentials checks if all required credentials are set
func ValidateCredentials() error {
	required := []string{
		"GOOGLE_ADS_DEVELOPER_TOKEN",
		"GOOGLE_ADS_CUSTOMER_ID",
		"GOOGLE_ADS_CLIENT_ID",
		"GOOGLE_ADS_CLIENT_SECRET",
		"GOOGLE_ADS_REFRESH_TOKEN",
	}

	var missing []string
	for _, env := range required {
		if os.Getenv(env) == "" || os.Getenv(env) == "YOUR_REFRESH_TOKEN_HERE" {
			missing = append(missing, env)
		}
	}

	if len(missing) > 0 {
		return fmt.Errorf("missing required environment variables: %v. Run ./setup-google-ads.sh to configure", missing)
	}

	return nil
}
