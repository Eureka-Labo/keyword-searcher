package dataforseo

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

// DataForSEOClient handles API calls to DataForSEO
type DataForSEOClient struct {
	login    string
	password string
	client   *http.Client
}

// SearchVolume holds search volume data
type SearchVolume struct {
	Keyword         string
	MonthlySearches int64
	Competition     float64
	CPC             float64
}

// NewDataForSEOClient creates a new DataForSEO client
func NewDataForSEOClient() (*DataForSEOClient, error) {
	login := os.Getenv("DATAFORSEO_LOGIN")
	password := os.Getenv("DATAFORSEO_PASSWORD")

	if login == "" || password == "" {
		return nil, fmt.Errorf("DATAFORSEO_LOGIN and DATAFORSEO_PASSWORD must be set")
	}

	return &DataForSEOClient{
		login:    login,
		password: password,
		client:   &http.Client{Timeout: 60 * time.Second},
	}, nil
}

// GetSearchVolumes fetches search volumes using the task-based API
func (c *DataForSEOClient) GetSearchVolumes(ctx context.Context, keywords []string) ([]SearchVolume, error) {
	if len(keywords) == 0 {
		return []SearchVolume{}, nil
	}

	// Step 1: Create a task
	taskID, err := c.createTask(ctx, keywords)
	if err != nil {
		return nil, fmt.Errorf("failed to create task: %w", err)
	}

	// Step 2: Get task results (with polling)
	return c.getTaskResults(ctx, taskID)
}

// createTask creates a new task to fetch search volumes
func (c *DataForSEOClient) createTask(ctx context.Context, keywords []string) (string, error) {
	apiURL := "https://api.dataforseo.com/v3/keywords_data/google_ads/search_volume/task_post"

	// Build request body - array of tasks
	tasks := []map[string]interface{}{
		{
			"keywords": keywords,
		},
	}

	jsonBody, err := json.Marshal(tasks)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", apiURL, bytes.NewReader(jsonBody))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	// Set Basic Auth header
	auth := base64.StdEncoding.EncodeToString([]byte(c.login + ":" + c.password))
	req.Header.Set("Authorization", "Basic "+auth)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to call DataForSEO API: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		StatusCode int    `json:"status_code"`
		Status     string `json:"status_message"`
		Tasks      []struct {
			ID         string `json:"id"`
			StatusCode int    `json:"status_code"`
		} `json:"tasks"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	if result.StatusCode != 20000 {
		return "", fmt.Errorf("DataForSEO API error: %s (code: %d)", result.Status, result.StatusCode)
	}

	if len(result.Tasks) == 0 {
		return "", fmt.Errorf("no task created")
	}

	task := result.Tasks[0]
	if task.StatusCode != 20100 {
		return "", fmt.Errorf("task creation failed: %s (code: %d)", result.Status, task.StatusCode)
	}

	return task.ID, nil
}

// getTaskResults retrieves results for a completed task with polling
func (c *DataForSEOClient) getTaskResults(ctx context.Context, taskID string) ([]SearchVolume, error) {
	apiURL := fmt.Sprintf("https://api.dataforseo.com/v3/keywords_data/google_ads/search_volume/task_get/%s", taskID)

	// Poll for task completion (max 10 attempts, 2 seconds between attempts)
	maxAttempts := 10
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to create request: %w", err)
		}

		// Set Basic Auth header
		auth := base64.StdEncoding.EncodeToString([]byte(c.login + ":" + c.password))
		req.Header.Set("Authorization", "Basic "+auth)

		resp, err := c.client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("failed to call DataForSEO API: %w", err)
		}

		var result struct {
			StatusCode int    `json:"status_code"`
			Status     string `json:"status_message"`
			Tasks      []struct {
				StatusCode int `json:"status_code"`
				Result     []struct {
					Keyword          string  `json:"keyword"`
					SearchVolume     int64   `json:"search_volume"`
					Competition      string  `json:"competition"`
					CompetitionIndex int     `json:"competition_index"`
					CPC              float64 `json:"cpc"`
				} `json:"result"`
			} `json:"tasks"`
		}

		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			resp.Body.Close()
			return nil, fmt.Errorf("failed to parse response: %w", err)
		}
		resp.Body.Close()

		if result.StatusCode != 20000 {
			return nil, fmt.Errorf("DataForSEO API error: %s (code: %d)", result.Status, result.StatusCode)
		}

		// Check if task is ready
		if len(result.Tasks) > 0 && result.Tasks[0].StatusCode == 20000 {
			// Extract results
			var volumes []SearchVolume
			for _, r := range result.Tasks[0].Result {
				// Convert competition string to float (DataForSEO returns "LOW", "MEDIUM", "HIGH")
				var comp float64
				switch r.Competition {
				case "LOW":
					comp = 0.33
				case "MEDIUM":
					comp = 0.66
				case "HIGH":
					comp = 1.0
				default:
					comp = 0.0
				}

				volumes = append(volumes, SearchVolume{
					Keyword:         r.Keyword,
					MonthlySearches: r.SearchVolume,
					Competition:     comp,
					CPC:             r.CPC,
				})
			}
			return volumes, nil
		}

		// Task not ready yet, wait and retry
		if attempt < maxAttempts {
			time.Sleep(2 * time.Second)
		}
	}

	return nil, fmt.Errorf("task did not complete within %d attempts", maxAttempts)
}

// GetSearchVolumeForKeyword fetches search volume for a single keyword
func (c *DataForSEOClient) GetSearchVolumeForKeyword(ctx context.Context, keyword string) (*SearchVolume, error) {
	volumes, err := c.GetSearchVolumes(ctx, []string{keyword})
	if err != nil {
		return nil, err
	}

	if len(volumes) == 0 {
		return nil, fmt.Errorf("no data found for keyword: %s", keyword)
	}

	return &volumes[0], nil
}
