package handler

import (
	"net/http"
	"strconv"

	"keyword-rank-tracker/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type SearchTrackingHandler struct {
	trackingRepo *repository.SearchTrackingRepository
}

func NewSearchTrackingHandler(trackingRepo *repository.SearchTrackingRepository) *SearchTrackingHandler {
	return &SearchTrackingHandler{trackingRepo: trackingRepo}
}

// GetStats returns search statistics
func (h *SearchTrackingHandler) GetStats(c *gin.Context) {
	ctx := c.Request.Context()

	stats, err := h.trackingRepo.GetSearchStats(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GetRecentSessions returns recent search sessions
func (h *SearchTrackingHandler) GetRecentSessions(c *gin.Context) {
	ctx := c.Request.Context()

	limitStr := c.DefaultQuery("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		limit = 10
	}

	sessions, err := h.trackingRepo.GetRecentSessions(ctx, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, sessions)
}

// GetRunningSessions returns currently running sessions
func (h *SearchTrackingHandler) GetRunningSessions(c *gin.Context) {
	ctx := c.Request.Context()

	sessions, err := h.trackingRepo.GetRunningSessions(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, sessions)
}

// GetGroupSearchHistory returns search attempts and tracking for a keyword group
func (h *SearchTrackingHandler) GetGroupSearchHistory(c *gin.Context) {
	ctx := c.Request.Context()

	groupID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid group ID"})
		return
	}

	limitStr := c.DefaultQuery("limit", "20")
	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		limit = 20
	}

	attempts, err := h.trackingRepo.GetAttemptsByGroup(ctx, groupID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	tracking, err := h.trackingRepo.GetGroupTracking(ctx, groupID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"attempts": attempts,
		"tracking": tracking,
	})
}

// GetSessionAttempts returns attempts for a session
func (h *SearchTrackingHandler) GetSessionAttempts(c *gin.Context) {
	ctx := c.Request.Context()

	sessionID := c.Param("sessionId")
	if sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Session ID is required"})
		return
	}

	// Parse UUID
	id, err := uuid.Parse(sessionID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid session ID"})
		return
	}

	attempts, err := h.trackingRepo.GetAttemptsBySession(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, attempts)
}
