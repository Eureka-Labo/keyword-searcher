package job

import (
	"context"
	"log"
	"time"

	"keyword-rank-tracker/internal/domain"
	"keyword-rank-tracker/internal/repository"
	"keyword-rank-tracker/internal/scraper"

	"github.com/google/uuid"
)

type Scheduler struct {
	keywordRepo   *repository.KeywordRepository
	googleScraper *scraper.GoogleScraper
	bingScraper   *scraper.BingScraper
	yahooScraper  *scraper.YahooScraper
	location      *time.Location
}

func NewScheduler(
	keywordRepo *repository.KeywordRepository,
	googleScraper *scraper.GoogleScraper,
	bingScraper *scraper.BingScraper,
	yahooScraper *scraper.YahooScraper,
	location *time.Location,
) *Scheduler {
	return &Scheduler{
		keywordRepo:   keywordRepo,
		googleScraper: googleScraper,
		bingScraper:   bingScraper,
		yahooScraper:  yahooScraper,
		location:      location,
	}
}

func (s *Scheduler) RunDailyCheck(ctx context.Context) error {
	keywords, err := s.keywordRepo.GetActiveKeywords(ctx)
	if err != nil {
		return err
	}

	log.Printf("Starting daily check for %d keywords", len(keywords))

	for _, keyword := range keywords {
		if err := s.checkKeyword(ctx, &keyword); err != nil {
			log.Printf("Error checking keyword %s: %v", keyword.Keyword, err)
		}
		// Rate limiting: wait 5 seconds between keywords
		time.Sleep(5 * time.Second)
	}

	log.Println("Daily check completed")
	return nil
}

func (s *Scheduler) checkKeyword(ctx context.Context, keyword *domain.Keyword) error {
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
			continue
		}

		if err != nil {
			log.Printf("Error scraping %s for keyword %s: %v", engine, keyword.Keyword, err)
			continue
		}

		// Store first result (you can modify to store target position)
		if len(results) > 0 {
			ranking := &domain.Ranking{
				ID:           uuid.New(),
				KeywordID:    keyword.ID,
				SearchEngine: engine,
				Position:     results[0].Position,
				PageTitle:    &results[0].Title,
				PageURL:      &results[0].URL,
				CheckedAt:    time.Now().In(s.location),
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
