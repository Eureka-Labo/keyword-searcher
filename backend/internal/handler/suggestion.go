package handler

import (
	"net/http"

	"keyword-rank-tracker/internal/scraper"

	"github.com/gin-gonic/gin"
)

type SuggestionHandler struct{}

func NewSuggestionHandler() *SuggestionHandler {
	return &SuggestionHandler{}
}

// GetSuggestions returns autocomplete suggestions for a keyword
func (h *SuggestionHandler) GetSuggestions(c *gin.Context) {
	keyword := c.Query("keyword")
	if keyword == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "keyword parameter is required"})
		return
	}

	ctx := c.Request.Context()

	// Get suggestions from all engines
	suggestions, err := scraper.GetAllSuggestions(ctx, keyword)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"keyword":     keyword,
		"suggestions": suggestions,
		"count":       len(suggestions),
	})
}

// GetGoogleSuggestions returns only Google suggestions
func (h *SuggestionHandler) GetGoogleSuggestions(c *gin.Context) {
	keyword := c.Query("keyword")
	if keyword == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "keyword parameter is required"})
		return
	}

	ctx := c.Request.Context()

	result, err := scraper.GetAutocompleteSuggestions(ctx, keyword)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// GetYahooSuggestions returns only Yahoo suggestions
func (h *SuggestionHandler) GetYahooSuggestions(c *gin.Context) {
	keyword := c.Query("keyword")
	if keyword == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "keyword parameter is required"})
		return
	}

	ctx := c.Request.Context()

	result, err := scraper.GetYahooSuggestions(ctx, keyword)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}
