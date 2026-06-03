package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yumi/server/model"
	"github.com/yumi/server/webhook"
)

// --- Webhook subscriptions ---

func (h *Handler) ListWebhooks(c *gin.Context) {
	subs, err := h.db.ListWebhooks()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list webhooks"})
		return
	}
	// Strip secret from list response.
	for i := range subs {
		subs[i].Secret = ""
	}
	c.JSON(http.StatusOK, gin.H{"webhooks": subs, "events": model.AllWebhookEventTypes})
}

func (h *Handler) CreateWebhook(c *gin.Context) {
	var req struct {
		Name    string   `json:"name" binding:"required"`
		URL     string   `json:"url" binding:"required,url"`
		Events  []string `json:"events"`
		Enabled *bool    `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	secret := webhook.NewSecret()
	sub, err := h.db.CreateWebhook(req.Name, req.URL, secret, req.Events, enabled)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create webhook"})
		return
	}
	// Return the secret EXACTLY ONCE in the create response.
	c.JSON(http.StatusCreated, gin.H{"webhook": sub, "secret": secret})
}

func (h *Handler) UpdateWebhook(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req struct {
		Name    string   `json:"name" binding:"required"`
		URL     string   `json:"url" binding:"required,url"`
		Events  []string `json:"events"`
		Enabled *bool    `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	sub, err := h.db.UpdateWebhook(id, req.Name, req.URL, req.Events, enabled)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "webhook not found"})
		return
	}
	sub.Secret = ""
	c.JSON(http.StatusOK, gin.H{"webhook": sub})
}

func (h *Handler) DeleteWebhook(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.db.DeleteWebhook(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete webhook"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func (h *Handler) ListWebhookDeliveries(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	limit := 100
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 500 {
			limit = parsed
		}
	}
	deliveries, err := h.db.ListWebhookDeliveries(id, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list deliveries"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deliveries": deliveries})
}

func (h *Handler) TestWebhook(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if _, err := h.db.GetWebhook(id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "webhook not found"})
		return
	}
	if h.publisher == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "webhook publisher not running"})
		return
	}
	h.publisher.Publish("webhook.test", map[string]any{
		"subscription_id": id,
		"message":         "Yumi webhook test event",
	})
	c.JSON(http.StatusOK, gin.H{"message": "test event queued"})
}
