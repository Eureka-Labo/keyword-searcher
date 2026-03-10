package service

import (
	"context"
	"log"
	"time"

	"keyword-rank-tracker/internal/domain"
	"keyword-rank-tracker/internal/repository"
	"keyword-rank-tracker/internal/scraper"
	"keyword-rank-tracker/pkg/googleads"
)

type ScraperService struct {
	keywordRepo     *repository.KeywordRepository
	googleAdsClient *googleads.Client
	googleScraper   *scraper.GoogleScraper
	bingScraper     *scraper.BingScraper
	yahooScraper    *scraper.YahooScraper
}

func NewScraperService(
	keywordRepo *repository.KeywordRepository,
	googleScraper *scraper.GoogleScraper,
	bingScraper *scraper.BingScraper,
	yahooScraper *scraper.YahooScraper,
) *ScraperService {
	// Try to initialize Google Ads client
	var googleAdsClient *googleads.Client
	var err error
	googleAdsClient, err = googleads.NewClient()
	if err != nil {
		log.Printf("Warning: Google Ads client not initialized: %v", err)
		googleAdsClient = nil
	}

	return &ScraperService{
		keywordRepo:     keywordRepo,
		googleAdsClient: googleAdsClient,
		googleScraper:   googleScraper,
		bingScraper:     bingScraper,
		yahooScraper:    yahooScraper,
	}
}

// UpdateSearchVolumes fetches search volumes from Google Ads API
func (s *ScraperService) UpdateSearchVolumes(ctx context.Context) error {
	if s.googleAdsClient == nil {
		log.Println("Google Ads client not available, skipping search volume update")
		return nil
	}

	keywords, err := s.keywordRepo.GetActiveKeywords(ctx)
	if err != nil {
		return err
	}

	// Get unique keywords
	keywordMap := make(map[string]*domain.Keyword)
	var keywordStrings []string
	for _, kw := range keywords {
		if _, exists := keywordMap[kw.Keyword]; !exists {
			keywordMap[kw.Keyword] = &kw
			keywordStrings = append(keywordStrings, kw.Keyword)
		}
	}

	// Fetch search volumes in batches
	batchSize := 20
	for i := 0; i < len(keywordStrings); i += batchSize {
		end := i + batchSize
		if end > len(keywordStrings) {
			end = len(keywordStrings)
		}

		batch := keywordStrings[i:end]
		volumes, err := s.googleAdsClient.GetSearchVolumes(ctx, batch)
		if err != nil {
			log.Printf("Error fetching search volumes: %v", err)
			continue
		}

		// Update keywords with search volume data
		for _, volume := range volumes {
			if kw, exists := keywordMap[volume.Keyword]; exists {
				volumeInt := int(volume.MonthlySearches)
				kw.SearchVolume = &volumeInt
				now := time.Now()
				kw.LastVolumeCheck = &now

				if err := s.keywordRepo.Update(ctx, kw); err != nil {
					log.Printf("Error updating keyword search volume: %v", err)
				}
			}
		}

		// Rate limiting between batches
		time.Sleep(2 * time.Second)
	}

	return nil
}

// ScrapeAllKeywords scrapes rankings for all active keywords
func (s *ScraperService) ScrapeAllKeywords(ctx context.Context) error {
	keywords, err := s.keywordRepo.GetActiveKeywords(ctx)
	if err != nil {
		return err
	}

	log.Printf("Starting to scrape %d keywords", len(keywords))

	for _, keyword := range keywords {
		if err := s.ScrapeKeyword(ctx, &keyword); err != nil {
			log.Printf("Error scraping keyword %s: %v", keyword.Keyword, err)
		}

		// Rate limiting: wait 5 seconds between keywords
		time.Sleep(5 * time.Second)
	}

	log.Println("Finished scraping all keywords")
	return nil
}

// ScrapeKeyword scrapes rankings for a single keyword
func (s *ScraperService) ScrapeKeyword(ctx context.Context, keyword *domain.Keyword) error {
	for _, engine := range keyword.SearchEngines {
		var results []scraper.SearchResult
		var err error

		switch engine {
		case "google":
			results, err = s.googleScraper.Search(ctx, keyword.Keyword)
		case "bing":
			results, err = s.bingScraper.Search(ctx, keyword.Keyword)
		case "yahoo":
			results, err = s.yahooScraper.Search(ctx, keyword.Keyword)
		default:
			log.Printf("Unknown search engine: %s", engine)
			continue
		}

		if err != nil {
			log.Printf("Error scraping %s for keyword %s: %v", engine, keyword.Keyword, err)
			continue
		}

		// Store first result (you can modify to store target position)
		if len(results) > 0 {
			ranking := &domain.Ranking{
				KeywordID:    keyword.ID,
				SearchEngine: engine,
				Position:     results[0].Position,
				PageTitle:    &results[0].Title,
				PageURL:      &results[0].URL,
				CheckedAt:    time.Now(),
			}

			if err := s.keywordRepo.CreateRanking(ctx, ranking); err != nil {
				log.Printf("Error storing ranking: %v", err)
			}
		}

		// Rate limiting between engines
		time.Sleep(5 * time.Second)
	}

	return nil
}
