package handler

import (
	"io"
	"net/http"

	"keyword-rank-tracker/internal/repository"
	"keyword-rank-tracker/pkg/stripe"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type StripeHandler struct {
	stripeClient     *stripe.Client
	userRepo         *repository.UserRepository
	subscriptionRepo *repository.SubscriptionRepository
}

func NewStripeHandler(stripeClient *stripe.Client, userRepo *repository.UserRepository, subscriptionRepo *repository.SubscriptionRepository) *StripeHandler {
	return &StripeHandler{
		stripeClient:     stripeClient,
		userRepo:         userRepo,
		subscriptionRepo: subscriptionRepo,
	}
}

type CreateCheckoutRequest struct {
	SuccessURL string `json:"success_url" binding:"required"`
	CancelURL  string `json:"cancel_url" binding:"required"`
}

type CreateCheckoutResponse struct {
	URL string `json:"url"`
}

func (h *StripeHandler) CreateCheckoutSession(c *gin.Context) {
	userIDStr, _ := c.Get("user_id")
	userID, err := uuid.Parse(userIDStr.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	var req CreateCheckoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.userRepo.GetByID(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if user == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Create or get Stripe customer
	customer, err := h.stripeClient.CreateCustomer(user.Email, user.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create customer"})
		return
	}

	// Create checkout session
	session, err := h.stripeClient.CreateCheckoutSession(customer.ID, req.SuccessURL, req.CancelURL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create checkout session"})
		return
	}

	c.JSON(http.StatusOK, CreateCheckoutResponse{URL: session.URL})
}

func (h *StripeHandler) Webhook(c *gin.Context) {
	payload, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to read body"})
		return
	}

	event, err := h.stripeClient.ConstructWebhookEvent(payload, c.GetHeader("Stripe-Signature"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to verify webhook"})
		return
	}

	// Handle different event types
	switch event.Type {
	case "checkout.session.completed":
		// Handle successful checkout
		// TODO: Update subscription in database
	case "invoice.payment_succeeded":
		// Handle successful payment
	case "customer.subscription.deleted":
		// Handle subscription cancellation
	}

	c.JSON(http.StatusOK, gin.H{"status": "success"})
}
