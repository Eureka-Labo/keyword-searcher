package tests

import (
	"testing"

	"github.com/google/uuid"
	"keyword-rank-tracker/internal/domain"
)

func TestUserCreation(t *testing.T) {
	user := &domain.User{
		Email: "test@example.com",
		Name:  "Test User",
	}

	if user.Email != "test@example.com" {
		t.Errorf("Expected email to be test@example.com, got %s", user.Email)
	}

	if user.Name != "Test User" {
		t.Errorf("Expected name to be Test User, got %s", user.Name)
	}
}

func TestKeywordCreation(t *testing.T) {
	userID := uuid.New()
	keyword := &domain.Keyword{
		UserID:        userID,
		Keyword:       "test keyword",
		SearchEngines: []string{"google", "bing"},
		IsActive:      true,
	}

	if keyword.Keyword != "test keyword" {
		t.Errorf("Expected keyword to be 'test keyword', got %s", keyword.Keyword)
	}

	if len(keyword.SearchEngines) != 2 {
		t.Errorf("Expected 2 search engines, got %d", len(keyword.SearchEngines))
	}
}
