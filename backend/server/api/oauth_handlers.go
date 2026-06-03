package api

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/yumi/server/model"
)

func generateState() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// GitHubOAuthURL returns the GitHub OAuth authorization URL
func (h *Handler) GitHubOAuthURL(c *gin.Context) {
	if h.githubClientID == "" {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "GitHub OAuth is not configured"})
		return
	}
	state, err := generateState()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate state"})
		return
	}
	redirectURI := h.oauthRedirectBase + "/api/auth/oauth/github/callback"
	authURL := fmt.Sprintf("https://github.com/login/oauth/authorize?client_id=%s&redirect_uri=%s&state=%s&scope=read:user",
		url.QueryEscape(h.githubClientID), url.QueryEscape(redirectURI), url.QueryEscape(state))
	c.JSON(http.StatusOK, gin.H{"url": authURL, "state": state})
}

// GitHubOAuthCallback handles the GitHub OAuth callback
func (h *Handler) GitHubOAuthCallback(c *gin.Context) {
	code := c.Query("code")
	if code == "" {
		c.Redirect(http.StatusTemporaryRedirect, h.oauthRedirectBase+"/login?error=no_code")
		return
	}

	tokenURL := "https://github.com/login/oauth/access_token"
	data := url.Values{}
	data.Set("client_id", h.githubClientID)
	data.Set("client_secret", h.githubClientSecret)
	data.Set("code", code)

	req, err := http.NewRequest("POST", tokenURL, nil)
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, h.oauthRedirectBase+"/login?error=token_exchange_failed")
		return
	}
	req.URL.RawQuery = data.Encode()
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, h.oauthRedirectBase+"/login?error=token_exchange_failed")
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var tokenResp struct {
		AccessToken string `json:"access_token"`
		Error       string `json:"error"`
	}
	if err := json.Unmarshal(body, &tokenResp); err != nil || tokenResp.AccessToken == "" {
		c.Redirect(http.StatusTemporaryRedirect, h.oauthRedirectBase+"/login?error=token_exchange_failed")
		return
	}

	// Get GitHub user info
	userReq, _ := http.NewRequest("GET", "https://api.github.com/user", nil)
	userReq.Header.Set("Authorization", "Bearer "+tokenResp.AccessToken)
	userReq.Header.Set("Accept", "application/json")
	userResp, err := http.DefaultClient.Do(userReq)
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, h.oauthRedirectBase+"/login?error=user_fetch_failed")
		return
	}
	defer userResp.Body.Close()

	userBody, _ := io.ReadAll(userResp.Body)
	var ghUser struct {
		Login     string `json:"login"`
		ID        int64  `json:"id"`
		AvatarURL string `json:"avatar_url"`
		Email     string `json:"email"`
	}
	if err := json.Unmarshal(userBody, &ghUser); err != nil || ghUser.Login == "" {
		c.Redirect(http.StatusTemporaryRedirect, h.oauthRedirectBase+"/login?error=user_fetch_failed")
		return
	}

	oauthID := fmt.Sprintf("%d", ghUser.ID)
	email := ghUser.Email
	if email == "" {
		email = ghUser.Login + "@github"
	}

	// Attempt OAuth login (whitelist check inside)
	jwtToken, err := h.auth.OAuthLogin("github", oauthID, ghUser.Login, email, ghUser.Login, ghUser.AvatarURL)
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s/login?error=not_authorized&provider=github&identifier=%s",
			h.oauthRedirectBase, url.QueryEscape(ghUser.Login)))
		return
	}

	c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s/auth/callback#token=%s&username=%s",
		h.oauthRedirectBase, url.QueryEscape(jwtToken), url.QueryEscape(ghUser.Login)))
}

// GoogleOAuthURL returns the Google OAuth authorization URL
func (h *Handler) GoogleOAuthURL(c *gin.Context) {
	if h.googleClientID == "" {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Google OAuth is not configured"})
		return
	}
	state, err := generateState()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate state"})
		return
	}
	redirectURI := h.oauthRedirectBase + "/api/auth/oauth/google/callback"
	authURL := fmt.Sprintf("https://accounts.google.com/o/oauth2/v2/auth?client_id=%s&redirect_uri=%s&response_type=code&scope=openid+email+profile&state=%s",
		url.QueryEscape(h.googleClientID), url.QueryEscape(redirectURI), url.QueryEscape(state))
	c.JSON(http.StatusOK, gin.H{"url": authURL, "state": state})
}

// GoogleOAuthCallback handles the Google OAuth callback
func (h *Handler) GoogleOAuthCallback(c *gin.Context) {
	code := c.Query("code")
	if code == "" {
		c.Redirect(http.StatusTemporaryRedirect, h.oauthRedirectBase+"/login?error=no_code")
		return
	}

	redirectURI := h.oauthRedirectBase + "/api/auth/oauth/google/callback"

	data := url.Values{}
	data.Set("client_id", h.googleClientID)
	data.Set("client_secret", h.googleClientSecret)
	data.Set("code", code)
	data.Set("grant_type", "authorization_code")
	data.Set("redirect_uri", redirectURI)

	resp, err := http.PostForm("https://oauth2.googleapis.com/token", data)
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, h.oauthRedirectBase+"/login?error=token_exchange_failed")
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var tokenResp struct {
		IDToken string `json:"id_token"`
		Error   string `json:"error"`
	}
	if err := json.Unmarshal(body, &tokenResp); err != nil || tokenResp.IDToken == "" {
		c.Redirect(http.StatusTemporaryRedirect, h.oauthRedirectBase+"/login?error=token_exchange_failed")
		return
	}

	// Decode id_token payload to get user info (Google signs this JWT)
	parts := strings.SplitN(tokenResp.IDToken, ".", 3)
	if len(parts) < 2 {
		c.Redirect(http.StatusTemporaryRedirect, h.oauthRedirectBase+"/login?error=token_exchange_failed")
		return
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, h.oauthRedirectBase+"/login?error=token_exchange_failed")
		return
	}

	var claims struct {
		Sub     string `json:"sub"`
		Email   string `json:"email"`
		Name    string `json:"name"`
		Picture string `json:"picture"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil || claims.Email == "" {
		c.Redirect(http.StatusTemporaryRedirect, h.oauthRedirectBase+"/login?error=user_fetch_failed")
		return
	}

	jwtToken, err := h.auth.OAuthLogin("google", claims.Sub, claims.Email, claims.Email, claims.Name, claims.Picture)
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s/login?error=not_authorized&provider=google&identifier=%s",
			h.oauthRedirectBase, url.QueryEscape(claims.Email)))
		return
	}

	c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s/auth/callback#token=%s&username=%s",
		h.oauthRedirectBase, url.QueryEscape(jwtToken), url.QueryEscape(claims.Name)))
}

// ListOAuthAdmins lists all OAuth admin whitelist entries
func (h *Handler) ListOAuthAdmins(c *gin.Context) {
	admins, err := h.db.ListOAuthAdmins()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list OAuth admins"})
		return
	}
	if admins == nil {
		admins = []model.OAuthAdmin{}
	}
	c.JSON(http.StatusOK, gin.H{"oauth_admins": admins})
}

// AddOAuthAdmin adds an entry to the OAuth admin whitelist
func (h *Handler) AddOAuthAdmin(c *gin.Context) {
	var req struct {
		Provider   string `json:"provider"`
		Identifier string `json:"identifier"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Provider == "" || req.Identifier == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "provider and identifier are required"})
		return
	}
	if req.Provider != "github" && req.Provider != "google" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "provider must be 'github' or 'google'"})
		return
	}

	var addedBy int64

	admin, err := h.db.AddOAuthAdmin(req.Provider, req.Identifier, addedBy)
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Entry already exists or failed to add"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"oauth_admin": admin})
}

// RemoveOAuthAdmin removes an entry from the OAuth admin whitelist
func (h *Handler) RemoveOAuthAdmin(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.db.RemoveOAuthAdmin(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to remove"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
