package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

func main() {
	login := os.Getenv("DATAFORSEO_LOGIN")
	password := os.Getenv("DATAFORSEO_PASSWORD")

	apiURL := "https://api.dataforseo.com/v3/keywords_data/google_ads/search_volume/live"

	// Try sending as array directly (not wrapped in "data" field)
	tasks := []map[string]interface{}{
		{
			"keyword":       "渋谷",
			"location_code": 2392,
			"language_code": "ja",
		},
	}

	jsonBody, _ := json.Marshal(tasks)
	fmt.Printf("Request body: %s\n", string(jsonBody))

	req, _ := http.NewRequest("POST", apiURL, bytes.NewReader(jsonBody))

	auth := base64.StdEncoding.EncodeToString([]byte(login + ":" + password))
	req.Header.Set("Authorization", "Basic "+auth)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	defer resp.Body.Close()

	fmt.Printf("Status: %s\n", resp.Status)

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)

	resultJSON, _ := json.MarshalIndent(result, "", "  ")
	fmt.Printf("Response:\n%s\n", string(resultJSON))
}
