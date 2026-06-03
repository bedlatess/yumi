package api

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yumi/server/model"
)

type telegramUpdate struct {
	Message struct {
		Text string `json:"text"`
		Chat struct {
			ID int64 `json:"id"`
		} `json:"chat"`
	} `json:"message"`
}

type telegramAPIResponse struct {
	OK          bool   `json:"ok"`
	Description string `json:"description"`
}

type telegramCommandRequest struct {
	Command     string `json:"command" binding:"required"`
	Description string `json:"description" binding:"required"`
	Response    string `json:"response"`
	Enabled     bool   `json:"enabled"`
	SortOrder   int    `json:"sort_order"`
}

type telegramCommandSyncResponse struct {
	BotID    int64                      `json:"bot_id"`
	Commands []model.TelegramBotCommand `json:"commands"`
	Synced   []map[string]string        `json:"synced"`
	Message  string                     `json:"message"`
}

type telegramBotRequest struct {
	Name           string  `json:"name" binding:"required"`
	BotUsername    string  `json:"bot_username" binding:"required"`
	OwnerUsername  string  `json:"owner_username" binding:"required"`
	ChatID         string  `json:"chat_id"`
	APIToken       string  `json:"api_token"`
	Enabled        bool    `json:"enabled"`
	AlertEnabled   bool    `json:"alert_enabled"`
	AlertCPU       float64 `json:"alert_cpu"`
	AlertMemory    float64 `json:"alert_memory"`
	AlertDisk      float64 `json:"alert_disk"`
	OfflineMinutes int     `json:"offline_minutes"`
	NotifyRecovery bool    `json:"notify_recovery"`
}

func normalizeTelegramRequest(req *telegramBotRequest) {
	req.Name = strings.TrimSpace(req.Name)
	req.BotUsername = strings.TrimSpace(strings.TrimPrefix(req.BotUsername, "@"))
	req.OwnerUsername = strings.TrimSpace(strings.TrimPrefix(req.OwnerUsername, "@"))
	req.ChatID = strings.TrimSpace(req.ChatID)
	req.APIToken = strings.TrimSpace(req.APIToken)
	if req.AlertCPU <= 0 || req.AlertCPU > 100 {
		req.AlertCPU = 85
	}
	if req.AlertMemory <= 0 || req.AlertMemory > 100 {
		req.AlertMemory = 85
	}
	if req.AlertDisk <= 0 || req.AlertDisk > 100 {
		req.AlertDisk = 90
	}
	if req.OfflineMinutes <= 0 {
		req.OfflineMinutes = 5
	}
}

func normalizeTelegramCommandRequest(req *telegramCommandRequest) error {
	req.Command = strings.TrimSpace(strings.ToLower(strings.TrimPrefix(req.Command, "/")))
	req.Description = strings.TrimSpace(req.Description)
	req.Response = strings.TrimSpace(req.Response)
	if req.Command == "" {
		return fmt.Errorf("command is required")
	}
	if strings.Contains(req.Command, " ") || strings.Contains(req.Command, "@") || strings.Contains(req.Command, "/") {
		return fmt.Errorf("command must be a single Bot API command name without / or @")
	}
	for _, r := range req.Command {
		if !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9') && r != '_' {
			return fmt.Errorf("command may only contain lowercase letters, digits, and underscores")
		}
	}
	if len(req.Command) > 32 {
		return fmt.Errorf("command must be 32 characters or less")
	}
	if req.Description == "" {
		return fmt.Errorf("description is required")
	}
	if len([]rune(req.Description)) > 256 {
		return fmt.Errorf("description must be 256 characters or less")
	}
	return nil
}

func defaultTelegramBotCommands(botID int64) []model.TelegramBotCommand {
	return []model.TelegramBotCommand{
		{BotID: botID, Command: "status", Description: "显示 CPU/内存/硬盘概览", Response: "", Enabled: true, SortOrder: 10},
		{BotID: botID, Command: "alerts", Description: "显示当前预警", Response: "", Enabled: true, SortOrder: 20},
		{BotID: botID, Command: "nodes", Description: "显示节点列表", Response: "", Enabled: true, SortOrder: 30},
		{BotID: botID, Command: "help", Description: "显示帮助", Response: "", Enabled: true, SortOrder: 40},
	}
}

func (h *Handler) ListTelegramBots(c *gin.Context) {
	bots, err := h.db.ListTelegramBots()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list telegram bots"})
		return
	}
	if bots == nil {
		bots = []model.TelegramBot{}
	}
	c.JSON(http.StatusOK, gin.H{"bots": bots})
}

func (h *Handler) CreateTelegramBot(c *gin.Context) {
	var req telegramBotRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	normalizeTelegramRequest(&req)
	if req.APIToken == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "api_token is required"})
		return
	}
	bot, err := h.db.CreateTelegramBot(req.Name, req.BotUsername, req.OwnerUsername, req.ChatID, req.APIToken, req.Enabled, req.AlertEnabled, req.AlertCPU, req.AlertMemory, req.AlertDisk, req.OfflineMinutes, req.NotifyRecovery)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create telegram bot"})
		return
	}
	if err := h.db.SeedTelegramBotCommands(bot.ID, defaultTelegramBotCommands(bot.ID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to seed telegram commands"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"bot": bot})
}

func (h *Handler) UpdateTelegramBot(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid bot id"})
		return
	}
	var req telegramBotRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	normalizeTelegramRequest(&req)
	updateToken := req.APIToken != ""
	bot, err := h.db.UpdateTelegramBot(id, req.Name, req.BotUsername, req.OwnerUsername, req.ChatID, req.APIToken, updateToken, req.Enabled, req.AlertEnabled, req.AlertCPU, req.AlertMemory, req.AlertDisk, req.OfflineMinutes, req.NotifyRecovery)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "telegram bot not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"bot": bot})
}

func (h *Handler) DeleteTelegramBot(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid bot id"})
		return
	}
	if err := h.db.DeleteTelegramBot(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete telegram bot"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "telegram bot deleted"})
}

func (h *Handler) TestTelegramBot(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid bot id"})
		return
	}
	bot, err := h.db.GetTelegramBot(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "telegram bot not found"})
		return
	}
	message := fmt.Sprintf("✅ Yumi Telegram 机器人绑定测试成功\n机器人：@%s\n绑定用户：@%s\n时间：%s", bot.BotUsername, bot.OwnerUsername, time.Now().Format(time.RFC3339))
	if bot.ChatID == "" {
		bot, _ = h.db.MarkTelegramBotTestResult(id, "chat_id is empty; save a Telegram chat id before sending test messages")
		c.JSON(http.StatusBadRequest, gin.H{"error": "chat_id is required for test messages", "bot": bot})
		return
	}
	if err := sendTelegramMessage(bot.APIToken, bot.ChatID, message); err != nil {
		bot, _ = h.db.MarkTelegramBotTestResult(id, err.Error())
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error(), "bot": bot})
		return
	}
	bot, _ = h.db.MarkTelegramBotTestResult(id, "")
	c.JSON(http.StatusOK, gin.H{"message": "test message sent", "bot": bot})
}

func (h *Handler) SetupTelegramBot(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid bot id"})
		return
	}
	bot, err := h.db.GetTelegramBot(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "telegram bot not found"})
		return
	}
	webhookURL := fmt.Sprintf("https://api.pawn.eu.org/api/telegram/webhook/%d", bot.ID)
	if _, err := h.syncTelegramBotCommands(bot); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "set commands failed: " + err.Error()})
		return
	}
	if err := configureTelegramMenu(bot.APIToken, "Yumi 控制台", "https://tgbot.pawn.eu.org/"); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "set menu failed: " + err.Error()})
		return
	}
	if err := configureTelegramWebhook(bot.APIToken, webhookURL); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "set webhook failed: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "telegram bot configured", "webhook_url": webhookURL})
}

func parseTelegramBotID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid bot id"})
		return 0, false
	}
	return id, true
}

func parseTelegramCommandID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("command_id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid command id"})
		return 0, false
	}
	return id, true
}

func (h *Handler) ensureTelegramBotCommands(botID int64) ([]model.TelegramBotCommand, error) {
	commands, err := h.db.ListTelegramBotCommands(botID)
	if err != nil {
		return nil, err
	}
	if len(commands) > 0 {
		return commands, nil
	}
	if err := h.db.SeedTelegramBotCommands(botID, defaultTelegramBotCommands(botID)); err != nil {
		return nil, err
	}
	return h.db.ListTelegramBotCommands(botID)
}

func enabledTelegramCommands(commands []model.TelegramBotCommand) []map[string]string {
	out := make([]map[string]string, 0, len(commands))
	for _, cmd := range commands {
		if !cmd.Enabled {
			continue
		}
		out = append(out, map[string]string{"command": cmd.Command, "description": cmd.Description})
	}
	return out
}

func (h *Handler) syncTelegramBotCommands(bot *model.TelegramBot) (*telegramCommandSyncResponse, error) {
	commands, err := h.ensureTelegramBotCommands(bot.ID)
	if err != nil {
		return nil, err
	}
	synced := enabledTelegramCommands(commands)
	if err := configureTelegramCommands(bot.APIToken, synced); err != nil {
		return nil, err
	}
	return &telegramCommandSyncResponse{BotID: bot.ID, Commands: commands, Synced: synced, Message: "telegram commands synced"}, nil
}

func (h *Handler) ListTelegramBotCommands(c *gin.Context) {
	botID, ok := parseTelegramBotID(c)
	if !ok {
		return
	}
	if _, err := h.db.GetTelegramBot(botID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "telegram bot not found"})
		return
	}
	commands, err := h.ensureTelegramBotCommands(botID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list telegram commands"})
		return
	}
	if commands == nil {
		commands = []model.TelegramBotCommand{}
	}
	c.JSON(http.StatusOK, gin.H{"commands": commands})
}

func (h *Handler) CreateTelegramBotCommand(c *gin.Context) {
	botID, ok := parseTelegramBotID(c)
	if !ok {
		return
	}
	bot, err := h.db.GetTelegramBot(botID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "telegram bot not found"})
		return
	}
	var req telegramCommandRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := normalizeTelegramCommandRequest(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	cmd, err := h.db.CreateTelegramBotCommand(botID, req.Command, req.Description, req.Response, req.Enabled, req.SortOrder)
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "failed to create telegram command: " + err.Error()})
		return
	}
	sync, err := h.syncTelegramBotCommands(bot)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "command saved but telegram sync failed: " + err.Error(), "command": cmd})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"command": cmd, "sync": sync})
}

func (h *Handler) UpdateTelegramBotCommand(c *gin.Context) {
	botID, ok := parseTelegramBotID(c)
	if !ok {
		return
	}
	commandID, ok := parseTelegramCommandID(c)
	if !ok {
		return
	}
	bot, err := h.db.GetTelegramBot(botID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "telegram bot not found"})
		return
	}
	var req telegramCommandRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := normalizeTelegramCommandRequest(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	cmd, err := h.db.UpdateTelegramBotCommand(botID, commandID, req.Command, req.Description, req.Response, req.Enabled, req.SortOrder)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "telegram command not found"})
		return
	}
	sync, err := h.syncTelegramBotCommands(bot)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "command saved but telegram sync failed: " + err.Error(), "command": cmd})
		return
	}
	c.JSON(http.StatusOK, gin.H{"command": cmd, "sync": sync})
}

func (h *Handler) DeleteTelegramBotCommand(c *gin.Context) {
	botID, ok := parseTelegramBotID(c)
	if !ok {
		return
	}
	commandID, ok := parseTelegramCommandID(c)
	if !ok {
		return
	}
	bot, err := h.db.GetTelegramBot(botID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "telegram bot not found"})
		return
	}
	if err := h.db.DeleteTelegramBotCommand(botID, commandID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete telegram command"})
		return
	}
	sync, err := h.syncTelegramBotCommands(bot)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "command deleted but telegram sync failed: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "telegram command deleted", "sync": sync})
}

func (h *Handler) SyncTelegramBotCommands(c *gin.Context) {
	botID, ok := parseTelegramBotID(c)
	if !ok {
		return
	}
	bot, err := h.db.GetTelegramBot(botID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "telegram bot not found"})
		return
	}
	sync, err := h.syncTelegramBotCommands(bot)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, sync)
}

func (h *Handler) SetTelegramWebhook(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid bot id"})
		return
	}
	bot, err := h.db.GetTelegramBot(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "telegram bot not found"})
		return
	}
	webhookURL := fmt.Sprintf("https://api.pawn.eu.org/api/telegram/webhook/%d", bot.ID)
	if err := configureTelegramWebhook(bot.APIToken, webhookURL); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "webhook configured", "webhook_url": webhookURL})
}

func (h *Handler) TelegramWebhook(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid bot id"})
		return
	}
	bot, err := h.db.GetTelegramBot(id)
	if err != nil || !bot.Enabled {
		c.JSON(http.StatusOK, gin.H{"ok": true})
		return
	}
	if secret := c.GetHeader("X-Telegram-Bot-Api-Secret-Token"); secret != telegramSecretToken(bot.APIToken) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid telegram secret"})
		return
	}
	var update telegramUpdate
	if err := c.ShouldBindJSON(&update); err != nil {
		c.JSON(http.StatusOK, gin.H{"ok": true})
		return
	}
	chatID := update.Message.Chat.ID
	text := strings.TrimSpace(update.Message.Text)
	if chatID == 0 || text == "" {
		c.JSON(http.StatusOK, gin.H{"ok": true})
		return
	}
	if bot.ChatID == "" {
		bot.ChatID = strconv.FormatInt(chatID, 10)
	}
	response := h.telegramCommandResponse(bot, text)
	if response != "" {
		_ = sendTelegramMessage(bot.APIToken, strconv.FormatInt(chatID, 10), response)
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) TelegramMonitor(c *gin.Context) {
	botID := int64(0)
	var bot *model.TelegramBot
	if raw := c.Query("bot_id"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid bot_id"})
			return
		}
		botID = id
		bot, err = h.db.GetTelegramBot(botID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "telegram bot not found"})
			return
		}
	}

	overview, nodes, alerts, err := h.buildTelegramMonitorSnapshot(bot)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to build telegram monitor"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"overview": overview, "nodes": nodes, "alerts": alerts})
}

func (h *Handler) TelegramAlerts(c *gin.Context) {
	botID := int64(0)
	var bot *model.TelegramBot
	if raw := c.Query("bot_id"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid bot_id"})
			return
		}
		botID = id
		bot, err = h.db.GetTelegramBot(botID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "telegram bot not found"})
			return
		}
	}
	_, _, alerts, err := h.buildTelegramMonitorSnapshot(bot)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to build telegram alerts"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"alerts": alerts})
}

func (h *Handler) buildTelegramMonitorSnapshot(bot *model.TelegramBot) (*model.TelegramMonitorOverview, []model.TelegramMonitorNode, []model.TelegramAlert, error) {
	agents, err := h.db.ListAgents()
	if err != nil {
		return nil, nil, nil, err
	}
	agentIDs := make([]int64, 0, len(agents))
	for _, a := range agents {
		agentIDs = append(agentIDs, a.ID)
	}
	latestMetrics, err := h.db.GetLatestMetricsForAgents(agentIDs)
	if err != nil {
		return nil, nil, nil, err
	}

	cpuThreshold := 85.0
	memoryThreshold := 85.0
	diskThreshold := 90.0
	offlineMinutes := 5
	if bot != nil {
		cpuThreshold = bot.AlertCPU
		memoryThreshold = bot.AlertMemory
		diskThreshold = bot.AlertDisk
		offlineMinutes = bot.OfflineMinutes
	}
	if offlineMinutes <= 0 {
		offlineMinutes = 5
	}

	now := time.Now()
	nodes := make([]model.TelegramMonitorNode, 0, len(agents))
	alerts := []model.TelegramAlert{}
	overview := &model.TelegramMonitorOverview{
		GeneratedAt:     now,
		TotalAgents:     len(agents),
		CPUThreshold:    cpuThreshold,
		MemoryThreshold: memoryThreshold,
		DiskThreshold:   diskThreshold,
		OfflineMinutes:  offlineMinutes,
	}
	var cpuSum, memorySum, diskSum float64
	var metricCount int
	for _, a := range agents {
		node := model.TelegramMonitorNode{
			ID:        a.ID,
			Name:      a.Name,
			Hostname:  a.Hostname,
			Status:    a.Status,
			GroupName: a.GroupName,
			Tags:      a.Tags,
			LastSeen:  a.LastSeen.Format(time.RFC3339),
			Alerts:    []model.TelegramAlert{},
		}
		if a.Status == "online" {
			overview.OnlineAgents++
		} else {
			overview.OfflineAgents++
		}
		if m := latestMetrics[a.ID]; m != nil {
			node.CPUPercent = m.CPUPercent
			node.MemoryTotal = m.MemoryTotal
			node.MemoryUsed = m.MemoryUsed
			node.MemoryPercent = m.MemoryPercent
			node.DiskTotal = m.DiskTotal
			node.DiskUsed = m.DiskUsed
			node.DiskPercent = m.DiskPercent
			node.NetworkRx = m.NetworkRx
			node.NetworkTx = m.NetworkTx
			node.Uptime = m.Uptime
			node.Load1 = m.Load1
			node.Load5 = m.Load5
			node.Load15 = m.Load15
			overview.MemoryTotal += m.MemoryTotal
			overview.MemoryUsed += m.MemoryUsed
			overview.DiskTotal += m.DiskTotal
			overview.DiskUsed += m.DiskUsed
			overview.NetworkRx += m.NetworkRx
			overview.NetworkTx += m.NetworkTx
			cpuSum += m.CPUPercent
			memorySum += m.MemoryPercent
			diskSum += m.DiskPercent
			metricCount++
		}

		pushAlert := func(kind, message string, value, threshold float64) {
			alert := model.TelegramAlert{Level: "warning", Kind: kind, AgentID: a.ID, AgentName: a.Name, Message: message, Value: value, Threshold: threshold, CreatedAt: now}
			node.Alerts = append(node.Alerts, alert)
			alerts = append(alerts, alert)
		}
		if node.CPUPercent >= cpuThreshold {
			pushAlert("cpu", fmt.Sprintf("%s CPU %.1f%% >= %.1f%%", displayAgentName(a), node.CPUPercent, cpuThreshold), node.CPUPercent, cpuThreshold)
		}
		if node.MemoryPercent >= memoryThreshold {
			pushAlert("memory", fmt.Sprintf("%s memory %.1f%% >= %.1f%%", displayAgentName(a), node.MemoryPercent, memoryThreshold), node.MemoryPercent, memoryThreshold)
		}
		if node.DiskPercent >= diskThreshold {
			pushAlert("disk", fmt.Sprintf("%s disk %.1f%% >= %.1f%%", displayAgentName(a), node.DiskPercent, diskThreshold), node.DiskPercent, diskThreshold)
		}
		if a.Status != "online" || now.Sub(a.LastSeen) > time.Duration(offlineMinutes)*time.Minute {
			minutes := now.Sub(a.LastSeen).Minutes()
			pushAlert("offline", fmt.Sprintf("%s offline %.0f minutes", displayAgentName(a), minutes), minutes, float64(offlineMinutes))
		}
		nodes = append(nodes, node)
	}
	if metricCount > 0 {
		overview.AverageCPU = cpuSum / float64(metricCount)
		overview.AverageMemory = memorySum / float64(metricCount)
		overview.AverageDisk = diskSum / float64(metricCount)
	}
	overview.AlertCount = len(alerts)
	sort.Slice(alerts, func(i, j int) bool {
		if alerts[i].Level == alerts[j].Level {
			return alerts[i].Kind < alerts[j].Kind
		}
		return alerts[i].Level < alerts[j].Level
	})
	return overview, nodes, alerts, nil
}

func (h *Handler) telegramHelpResponse(bot *model.TelegramBot) string {
	commands, err := h.ensureTelegramBotCommands(bot.ID)
	if err != nil || len(commands) == 0 {
		return "🤖 Yumi 监控机器人\n\n/status - 查看 CPU/内存/硬盘概览\n/alerts - 查看当前预警\n/nodes - 查看节点列表\n/help - 显示帮助\n\n控制台：https://tgbot.pawn.eu.org/"
	}
	lines := []string{"🤖 Yumi 监控机器人"}
	for _, cmd := range commands {
		if cmd.Enabled {
			lines = append(lines, fmt.Sprintf("/%s - %s", cmd.Command, cmd.Description))
		}
	}
	lines = append(lines, "", "控制台：https://tgbot.pawn.eu.org/")
	return strings.Join(lines, "\n")
}

func (h *Handler) telegramStatusResponse(bot *model.TelegramBot) string {
	overview, _, _, err := h.buildTelegramMonitorSnapshot(bot)
	if err != nil {
		return "读取监控状态失败"
	}
	return fmt.Sprintf("📊 Yumi 状态\n节点：%d/%d 在线\nCPU 平均：%.1f%%\n内存：%.1f%% (%s/%s)\n硬盘：%.1f%% (%s/%s)\n预警：%d 条", overview.OnlineAgents, overview.TotalAgents, overview.AverageCPU, overview.AverageMemory, formatTelegramBytes(overview.MemoryUsed), formatTelegramBytes(overview.MemoryTotal), overview.AverageDisk, formatTelegramBytes(overview.DiskUsed), formatTelegramBytes(overview.DiskTotal), overview.AlertCount)
}

func (h *Handler) telegramAlertsResponse(bot *model.TelegramBot) string {
	_, _, alerts, err := h.buildTelegramMonitorSnapshot(bot)
	if err != nil {
		return "读取预警失败"
	}
	if len(alerts) == 0 {
		return "✅ 当前没有预警"
	}
	lines := []string{"⚠️ 当前预警"}
	for i, alert := range alerts {
		if i >= 10 {
			lines = append(lines, fmt.Sprintf("... 还有 %d 条", len(alerts)-i))
			break
		}
		lines = append(lines, "• "+alert.Message)
	}
	return strings.Join(lines, "\n")
}

func (h *Handler) telegramNodesResponse(bot *model.TelegramBot) string {
	_, nodes, _, err := h.buildTelegramMonitorSnapshot(bot)
	if err != nil {
		return "读取节点失败"
	}
	if len(nodes) == 0 {
		return "暂无节点"
	}
	lines := []string{"🖥 节点列表"}
	for i, node := range nodes {
		if i >= 15 {
			lines = append(lines, fmt.Sprintf("... 还有 %d 个节点", len(nodes)-i))
			break
		}
		name := node.Name
		if name == "" {
			name = node.Hostname
		}
		lines = append(lines, fmt.Sprintf("• %s [%s] CPU %.1f%% MEM %.1f%% DISK %.1f%%", name, node.Status, node.CPUPercent, node.MemoryPercent, node.DiskPercent))
	}
	return strings.Join(lines, "\n")
}

func (h *Handler) telegramTimeResponse() string {
	now := time.Now()
	return fmt.Sprintf("🕒 服务器时间\n本地：%s\nUTC：%s", now.Format("2006-01-02 15:04:05 MST"), now.UTC().Format("2006-01-02 15:04:05 UTC"))
}

func (h *Handler) telegramIPResponse() string {
	lines := []string{"🌐 服务器 IP"}
	if hostname, err := os.Hostname(); err == nil && hostname != "" {
		lines = append(lines, "Hostname: "+hostname)
	}
	ifaces, err := net.Interfaces()
	if err == nil {
		for _, iface := range ifaces {
			if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
				continue
			}
			addrs, err := iface.Addrs()
			if err != nil {
				continue
			}
			for _, addr := range addrs {
				ip, _, err := net.ParseCIDR(addr.String())
				if err != nil || ip == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
					continue
				}
				lines = append(lines, fmt.Sprintf("%s: %s", iface.Name, ip.String()))
			}
		}
	}
	client := &http.Client{Timeout: 3 * time.Second}
	if resp, err := client.Get("https://api.ipify.org"); err == nil {
		defer resp.Body.Close()
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			body, _ := io.ReadAll(io.LimitReader(resp.Body, 64))
			publicIP := strings.TrimSpace(string(body))
			if publicIP != "" {
				lines = append(lines, "Public: "+publicIP)
			}
		}
	}
	if len(lines) == 1 {
		return "读取服务器 IP 失败"
	}
	return strings.Join(lines, "\n")
}

func intentText(command model.TelegramBotCommand, query string) string {
	return strings.ToLower(strings.Join([]string{command.Command, command.Description, command.Response, query}, " "))
}

func hasAny(text string, words ...string) bool {
	for _, word := range words {
		if strings.Contains(text, strings.ToLower(word)) {
			return true
		}
	}
	return false
}

func (h *Handler) telegramSmartCommandResponse(bot *model.TelegramBot, command *model.TelegramBotCommand, query string) string {
	return h.telegramSmartTextResponse(bot, intentText(*command, query))
}

func (h *Handler) telegramSmartTextResponse(bot *model.TelegramBot, text string) string {
	text = strings.ToLower(strings.TrimSpace(text))
	if text == "" {
		return ""
	}
	if hasAny(text, "ip", "地址", "服务器ip", "公网", "内网", "network") {
		return h.telegramIPResponse()
	}
	if hasAny(text, "time", "date", "几点", "时间", "日期", "now") {
		return h.telegramTimeResponse()
	}
	if hasAny(text, "status", "状态", "概览", "资源", "cpu", "memory", "内存", "disk", "硬盘") {
		return h.telegramStatusResponse(bot)
	}
	if hasAny(text, "node", "nodes", "agent", "节点", "机器", "服务器列表") {
		return h.telegramNodesResponse(bot)
	}
	if hasAny(text, "alert", "alerts", "warning", "预警", "告警", "报警") {
		return h.telegramAlertsResponse(bot)
	}
	return ""
}

func (h *Handler) telegramCommandResponse(bot *model.TelegramBot, text string) string {
	fields := strings.Fields(text)
	if len(fields) == 0 {
		return ""
	}
	command := strings.ToLower(fields[0])
	if at := strings.Index(command, "@"); at >= 0 {
		command = command[:at]
	}
	commandName := strings.TrimPrefix(command, "/")
	query := strings.TrimSpace(strings.TrimPrefix(text, fields[0]))
	switch command {
	case "/start", "/help":
		return h.telegramHelpResponse(bot)
	case "/status":
		return h.telegramStatusResponse(bot)
	case "/alerts":
		return h.telegramAlertsResponse(bot)
	case "/nodes":
		return h.telegramNodesResponse(bot)
	default:
		custom, err := h.db.GetTelegramBotCommandByName(bot.ID, commandName)
		if err == nil && custom.Enabled {
			if custom.Response != "" {
				return custom.Response
			}
			if response := h.telegramSmartCommandResponse(bot, custom, query); response != "" {
				return response
			}
			return fmt.Sprintf("/%s 已启用，但还没有可执行意图。请在后台补充 Reply text，或把描述写成：显示服务器IP / 显示服务器时间 / 显示节点状态。", custom.Command)
		}
		if response := h.telegramSmartTextResponse(bot, commandName+" "+query); response != "" {
			return response
		}
		return "未知命令。发送 /help 查看可用命令。"
	}
}

func formatTelegramBytes(value uint64) string {
	if value == 0 {
		return "--"
	}
	units := []string{"B", "KB", "MB", "GB", "TB"}
	size := float64(value)
	unit := 0
	for size >= 1024 && unit < len(units)-1 {
		size /= 1024
		unit++
	}
	if unit == 0 {
		return fmt.Sprintf("%.0f%s", size, units[unit])
	}
	return fmt.Sprintf("%.1f%s", size, units[unit])
}

func telegramSecretToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])[:32]
}

func callTelegramAPI(token, method string, payload interface{}) error {
	body, _ := json.Marshal(payload)
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Post(fmt.Sprintf("https://api.telegram.org/bot%s/%s", token, method), "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var apiResp telegramAPIResponse
	_ = json.NewDecoder(resp.Body).Decode(&apiResp)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 || !apiResp.OK {
		if apiResp.Description != "" {
			return fmt.Errorf(apiResp.Description)
		}
		return fmt.Errorf("telegram %s returned status %d", method, resp.StatusCode)
	}
	return nil
}

func configureTelegramCommands(token string, commands []map[string]string) error {
	if commands == nil {
		commands = []map[string]string{}
	}
	return callTelegramAPI(token, "setMyCommands", gin.H{"commands": commands})
}

func configureTelegramMenu(token, text, url string) error {
	return callTelegramAPI(token, "setChatMenuButton", gin.H{"menu_button": gin.H{"type": "web_app", "text": text, "web_app": gin.H{"url": url}}})
}

func configureTelegramWebhook(token, webhookURL string) error {
	return callTelegramAPI(token, "setWebhook", gin.H{"url": webhookURL, "secret_token": telegramSecretToken(token), "allowed_updates": []string{"message"}})
}

func displayAgentName(a model.Agent) string {
	if a.Name != "" {
		return a.Name
	}
	return a.Hostname
}

func sendTelegramMessage(token, chatID, text string) error {
	if token == "" {
		return fmt.Errorf("telegram api token is empty")
	}
	return callTelegramAPI(token, "sendMessage", gin.H{"chat_id": chatID, "text": text})
}
