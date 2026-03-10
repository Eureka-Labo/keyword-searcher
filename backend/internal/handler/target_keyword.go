package handler

import (
	"log"
	"net/http"

	"keyword-rank-tracker/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type TargetKeywordHandler struct {
	targetService *service.TargetKeywordService
}

func NewTargetKeywordHandler(targetService *service.TargetKeywordService) *TargetKeywordHandler {
	return &TargetKeywordHandler{targetService: targetService}
}

type CreateTargetKeywordRequest struct {
	GroupID         string   `json:"group_id" binding:"required"`
	TargetPhrase    string   `json:"target_phrase" binding:"required"`
	SearchEngines   []string `json:"search_engines" binding:"required"`
	TargetPosition  int      `json:"target_position" binding:"min=1"`
	DailyCheckCount *int     `json:"daily_check_count,omitempty"` // Custom daily check count (optional, auto-calculated if not provided)
}

type UpdateTargetKeywordRequest struct {
	TargetPhrase    string   `json:"target_phrase" binding:"required"`
	SearchEngines   []string `json:"search_engines" binding:"required"`
	TargetPosition  int      `json:"target_position" binding:"min=1"`
	IsActive        bool     `json:"is_active"`
	DailyCheckCount *int     `json:"daily_check_count,omitempty"` // Custom daily check count (optional, keeps current if not provided)
}

type SubscribeRequest struct {
	Months int `json:"months" binding:"min=1,max=12"`
}

// Create creates a new target keyword
func (h *TargetKeywordHandler) Create(c *gin.Context) {
	userIDStr, _ := c.Get("user_id")
	userID, err := uuid.Parse(userIDStr.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	var req CreateTargetKeywordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	groupID, err := uuid.Parse(req.GroupID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid group ID"})
		return
	}

	tk, err := h.targetService.CreateTargetKeyword(
		c.Request.Context(),
		userID,
		groupID,
		req.TargetPhrase,
		req.SearchEngines,
		req.TargetPosition,
		req.DailyCheckCount,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, tk)
}

// List returns all target keywords for a user
func (h *TargetKeywordHandler) List(c *gin.Context) {
	userIDStr, _ := c.Get("user_id")
	userID, err := uuid.Parse(userIDStr.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	keywords, err := h.targetService.GetUserTargetKeywords(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, keywords)
}

// ListByGroup returns all target keywords for a specific group
func (h *TargetKeywordHandler) ListByGroup(c *gin.Context) {
	userIDStr, _ := c.Get("user_id")
	userID, err := uuid.Parse(userIDStr.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	groupID, err := uuid.Parse(c.Param("groupId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid group ID"})
		return
	}

	keywords, err := h.targetService.GetTargetKeywordsByGroup(c.Request.Context(), groupID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, keywords)
}

// Get returns a single target keyword
func (h *TargetKeywordHandler) Get(c *gin.Context) {
	userIDStr, _ := c.Get("user_id")
	userID, err := uuid.Parse(userIDStr.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid target keyword ID"})
		return
	}

	tk, err := h.targetService.GetTargetKeyword(c.Request.Context(), id, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if tk == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Target keyword not found"})
		return
	}

	c.JSON(http.StatusOK, tk)
}

// Update updates a target keyword
func (h *TargetKeywordHandler) Update(c *gin.Context) {
	userIDStr, _ := c.Get("user_id")
	userID, err := uuid.Parse(userIDStr.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid target keyword ID"})
		return
	}

	var req UpdateTargetKeywordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Debug logging
	log.Printf("[DEBUG] Update target keyword request: id=%s, target_phrase=%s, target_position=%d, is_active=%v, daily_check_count=%v",
		id, req.TargetPhrase, req.TargetPosition, req.IsActive, req.DailyCheckCount)

	if err := h.targetService.UpdateTargetKeyword(
		c.Request.Context(),
		id,
		userID,
		req.TargetPhrase,
		req.SearchEngines,
		req.TargetPosition,
		req.IsActive,
		req.DailyCheckCount,
	); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Target keyword updated successfully"})
}

// Delete soft deletes a target keyword
func (h *TargetKeywordHandler) Delete(c *gin.Context) {
	userIDStr, _ := c.Get("user_id")
	userID, err := uuid.Parse(userIDStr.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid target keyword ID"})
		return
	}

	if err := h.targetService.DeleteTargetKeyword(c.Request.Context(), id, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Target keyword deleted successfully"})
}

// Subscribe subscribes to a target keyword
func (h *TargetKeywordHandler) Subscribe(c *gin.Context) {
	userIDStr, _ := c.Get("user_id")
	userID, err := uuid.Parse(userIDStr.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid target keyword ID"})
		return
	}

	var req SubscribeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.targetService.SubscribeTargetKeyword(c.Request.Context(), id, userID, req.Months); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Subscribed successfully"})
}

// Unsubscribe unsubscribes from a target keyword
func (h *TargetKeywordHandler) Unsubscribe(c *gin.Context) {
	userIDStr, _ := c.Get("user_id")
	userID, err := uuid.Parse(userIDStr.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid target keyword ID"})
		return
	}

	if err := h.targetService.UnsubscribeTargetKeyword(c.Request.Context(), id, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Unsubscribed successfully"})
}

// GetRankHistory returns rank history for a target keyword
func (h *TargetKeywordHandler) GetRankHistory(c *gin.Context) {
	userIDStr, _ := c.Get("user_id")
	userID, err := uuid.Parse(userIDStr.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid target keyword ID"})
		return
	}

	ranks, err := h.targetService.GetRankHistory(c.Request.Context(), id, userID, 100)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, ranks)
}

// GetAutocompleteHistory returns autocomplete history for a target keyword
func (h *TargetKeywordHandler) GetAutocompleteHistory(c *gin.Context) {
	userIDStr, _ := c.Get("user_id")
	userID, err := uuid.Parse(userIDStr.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid target keyword ID"})
		return
	}

	history, err := h.targetService.GetAutocompleteHistory(c.Request.Context(), id, userID, 100)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, history)
}
