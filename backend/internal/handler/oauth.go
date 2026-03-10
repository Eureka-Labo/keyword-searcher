package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// OAuthCallback handles the OAuth redirect from Google
type OAuthHandler struct{}

func NewOAuthHandler() *OAuthHandler {
	return &OAuthHandler{}
}

func (h *OAuthHandler) HandleCallback(c *gin.Context) {
	code := c.Query("code")
	errorMsg := c.Query("error")

	if errorMsg != "" {
		c.String(http.StatusBadRequest, `Error: %s

Please close this window and try again.`, errorMsg)
		return
	}

	if code == "" {
		c.String(http.StatusBadRequest, "Error: No authorization code received\n\nPlease close this window and try again.")
		return
	}

	c.String(http.StatusOK, `Authorization Successful!

Your authorization code is:
%s

Please copy this code and paste it in the terminal where you ran the setup script.

You can close this window now.`, code)
}
