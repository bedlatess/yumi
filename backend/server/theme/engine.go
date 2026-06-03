package theme

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yumi/server/db"
	"github.com/yumi/server/model"
)

const (
	themesBaseDir        = "/opt/yumi/themes"
	defaultPublicPageDir = "/opt/yumi/frontend/public-page"
)

type Manifest struct {
	ID            string        `json:"id"`
	Name          string        `json:"name"`
	Version       string        `json:"version"`
	Description   string        `json:"description,omitempty"`
	Thumbnail     string        `json:"thumbnail"`
	Screenshots   []string      `json:"screenshots,omitempty"`
	Tags          []string      `json:"tags,omitempty"`
	Homepage      string        `json:"homepage,omitempty"`
	License       string        `json:"license,omitempty"`
	Developer     Developer     `json:"developer"`
	Compatibility Compatibility `json:"compatibility,omitempty"`
	Entrypoints   Entrypoints   `json:"entrypoints,omitempty"`
	OptionGroups  []OptionGroup `json:"option_groups,omitempty"`
	DesignTokens  []DesignToken `json:"design_tokens,omitempty"`
	Slots         []Slot        `json:"slots,omitempty"`
	Options       []Option      `json:"options"`
}

type Developer struct {
	Name    string `json:"name"`
	Website string `json:"website"`
	Email   string `json:"email,omitempty"`
}

type Compatibility struct {
	Yumi     string `json:"yumi,omitempty"`
	ThemeAPI string `json:"theme_api,omitempty"`
}

type Entrypoints struct {
	UI  string `json:"ui,omitempty"`
	CSS string `json:"css,omitempty"`
	JS  string `json:"js,omitempty"`
}

type OptionGroup struct {
	Key         string `json:"key"`
	Label       string `json:"label"`
	Description string `json:"description,omitempty"`
	Order       int    `json:"order,omitempty"`
}

type DesignToken struct {
	Key         string `json:"key"`
	Label       string `json:"label"`
	CSSVariable string `json:"css_variable"`
	Default     any    `json:"default,omitempty"`
}

type Slot struct {
	Key         string `json:"key"`
	Label       string `json:"label"`
	Description string `json:"description,omitempty"`
	Required    bool   `json:"required,omitempty"`
}

type Choice struct {
	Label string `json:"label"`
	Value any    `json:"value"`
}

type Option struct {
	Key         string   `json:"key"`
	Label       string   `json:"label"`
	Description string   `json:"description,omitempty"`
	Type        string   `json:"type"`
	Default     any      `json:"default,omitempty"`
	Choices     []Choice `json:"choices,omitempty"`
	Value       any      `json:"value,omitempty"`
	Placeholder string   `json:"placeholder,omitempty"`
	Group       string   `json:"group,omitempty"`
	Order       int      `json:"order,omitempty"`
	Required    bool     `json:"required,omitempty"`
	Min         *float64 `json:"min,omitempty"`
	Max         *float64 `json:"max,omitempty"`
	Step        *float64 `json:"step,omitempty"`
	Unit        string   `json:"unit,omitempty"`
	CSSVariable string   `json:"css_variable,omitempty"`
	Accept      string   `json:"accept,omitempty"`
	Multiple    bool     `json:"multiple,omitempty"`
}

type Engine struct {
	db *db.DB
}

func NewEngine(database *db.DB) *Engine {
	if err := os.MkdirAll(themesBaseDir, 0755); err != nil {
		fmt.Printf("[theme] failed to create themes dir: %v\n", err)
	}
	return &Engine{db: database}
}

func validThemeID(id string) bool {
	if id == "" {
		return false
	}
	for _, ch := range id {
		if !((ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '-' || ch == '_') {
			return false
		}
	}
	return true
}

const ThemeAPIVersion = "1.3.0"

func (e *Engine) defaultManifest() Manifest {
	viewChoices := []Choice{
		{Label: "Cards", Value: "cards"},
		{Label: "List", Value: "list"},
	}
	colorChoices := []Choice{
		{Label: "Dark", Value: "dark"},
		{Label: "Light", Value: "light"},
	}
	return Manifest{
		ID:            "default",
		Name:          "Yumi Default",
		Version:       "1.0.0",
		Thumbnail:     "",
		Description:   "Built-in public status page theme.",
		Developer:     Developer{Name: "Yumi", Website: ""},
		Compatibility: Compatibility{Yumi: ">=1.0.0", ThemeAPI: ThemeAPIVersion},
		Entrypoints:   Entrypoints{UI: "index.html"},
		Options: []Option{
			{Key: "default_view_mode", Label: "Default public view", Type: "select", Default: "cards", Choices: viewChoices},
			{Key: "default_color_scheme", Label: "Default color scheme", Type: "select", Default: "dark", Choices: colorChoices},
			{Key: "show_stats_bar", Label: "Show stats bar", Type: "boolean", Default: true},
			{Key: "show_filter_bar", Label: "Show search and filters", Type: "boolean", Default: true},
			{Key: "show_groups", Label: "Group cards by node group", Type: "boolean", Default: true},
			{Key: "show_footer", Label: "Show footer", Type: "boolean", Default: true},
			{Key: "show_telegram_link", Label: "Show Telegram shortcut", Type: "boolean", Default: true},
		},
	}
}

func settingBool(value string, fallback bool) bool {
	switch strings.ToLower(value) {
	case "true", "1", "yes", "on":
		return true
	case "false", "0", "no", "off":
		return false
	default:
		return fallback
	}
}

func optionBool(value any, fallback bool) bool {
	switch v := value.(type) {
	case bool:
		return v
	case string:
		return settingBool(v, fallback)
	default:
		return fallback
	}
}

func optionString(value any, fallback string) string {
	if v, ok := value.(string); ok && v != "" {
		return v
	}
	return fallback
}

func (e *Engine) defaultOptions() []Option {
	options := e.defaultManifest().Options
	for i := range options {
		value, err := e.db.GetSiteSetting(options[i].Key)
		if err != nil || value == "" {
			continue
		}
		if options[i].Type == "boolean" {
			options[i].Value = settingBool(value, optionBool(options[i].Default, true))
		} else {
			options[i].Value = value
		}
	}
	return options
}

func (e *Engine) applyDefaultOptions(options []Option) {
	for _, opt := range options {
		switch opt.Key {
		case "default_view_mode":
			mode := optionString(opt.Value, optionString(opt.Default, "cards"))
			if mode != "cards" && mode != "list" {
				mode = "cards"
			}
			e.db.SetSiteSetting(opt.Key, mode)
		case "default_color_scheme":
			scheme := optionString(opt.Value, optionString(opt.Default, "dark"))
			if scheme != "dark" && scheme != "light" {
				scheme = "dark"
			}
			e.db.SetSiteSetting(opt.Key, scheme)
		case "show_stats_bar", "show_filter_bar", "show_groups", "show_footer", "show_telegram_link":
			e.db.SetSiteSetting(opt.Key, fmt.Sprintf("%t", optionBool(opt.Value, optionBool(opt.Default, true))))
		}
	}
}

func (e *Engine) activeThemeID() string {
	activeTheme, err := e.db.GetSiteSetting("active_theme")
	if err != nil || activeTheme == "" || !validThemeID(activeTheme) {
		return "default"
	}
	if activeTheme == "default" {
		return activeTheme
	}
	if _, _, ok, err := e.installedThemeDir(activeTheme); err == nil && ok {
		return activeTheme
	}
	_ = e.db.SetSiteSetting("active_theme", "default")
	return "default"
}

func readManifestFromDir(dir string) (Manifest, error) {
	data, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return Manifest{}, err
	}
	var manifest Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return Manifest{}, err
	}
	if !validThemeID(manifest.ID) {
		return Manifest{}, fmt.Errorf("invalid manifest id")
	}
	return manifest, nil
}

func (e *Engine) installedThemeDirs(themeID string) ([]string, error) {
	entries, err := os.ReadDir(themesBaseDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	dirs := make([]string, 0, 1)
	seen := map[string]bool{}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dir := filepath.Join(themesBaseDir, entry.Name())
		manifest, err := readManifestFromDir(dir)
		if err != nil || manifest.ID != themeID || seen[dir] {
			continue
		}
		seen[dir] = true
		dirs = append(dirs, dir)
	}
	sort.Strings(dirs)
	return dirs, nil
}

func (e *Engine) installedThemeDir(themeID string) (string, Manifest, bool, error) {
	canonicalDir := filepath.Join(themesBaseDir, themeID)
	if manifest, err := readManifestFromDir(canonicalDir); err == nil && manifest.ID == themeID {
		return canonicalDir, manifest, true, nil
	}

	dirs, err := e.installedThemeDirs(themeID)
	if err != nil {
		return "", Manifest{}, false, err
	}
	if len(dirs) == 0 {
		return "", Manifest{}, false, nil
	}
	manifest, err := readManifestFromDir(dirs[0])
	if err != nil {
		return "", Manifest{}, false, err
	}
	return dirs[0], manifest, true, nil
}

func (e *Engine) deleteThemeDirs(themeID string) ([]string, error) {
	dirs, err := e.installedThemeDirs(themeID)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]bool, len(dirs)+1)
	for _, dir := range dirs {
		seen[dir] = true
	}
	canonicalDir := filepath.Join(themesBaseDir, themeID)
	if info, err := os.Stat(canonicalDir); err == nil && info.IsDir() && !seen[canonicalDir] {
		dirs = append(dirs, canonicalDir)
	}
	sort.Strings(dirs)
	return dirs, nil
}

func themeUIPath(themeDir string, manifest Manifest) (string, string, bool) {
	entrypoint := strings.ReplaceAll(normalizeEntryPoints(manifest).UI, "\\", "/")
	if entrypoint == "" || path.IsAbs(entrypoint) {
		return "", "", false
	}
	cleanEntry := path.Clean(entrypoint)
	if cleanEntry == "." || cleanEntry == ".." || strings.HasPrefix(cleanEntry, "../") {
		return "", "", false
	}
	uiDir := filepath.Join(themeDir, "ui")
	target := filepath.Clean(filepath.Join(uiDir, filepath.FromSlash(cleanEntry)))
	if !strings.HasPrefix(target, filepath.Clean(uiDir)+string(os.PathSeparator)) {
		return "", "", false
	}
	info, err := os.Stat(target)
	if err != nil || info.IsDir() {
		return "", "", false
	}
	return uiDir, cleanEntry, true
}

func (e *Engine) manifestForTheme(themeID string) Manifest {
	if themeID == "default" || !validThemeID(themeID) {
		return e.defaultManifest()
	}
	_, manifest, ok, err := e.installedThemeDir(themeID)
	if err != nil || !ok {
		return e.defaultManifest()
	}
	return manifest
}

func (e *Engine) optionsForTheme(themeID string, manifest Manifest) []Option {
	if themeID == "default" {
		return e.defaultOptions()
	}
	value, err := e.db.GetSiteSetting("theme_options_" + themeID)
	if err != nil || value == "" {
		return manifest.Options
	}
	var stored []Option
	if err := json.Unmarshal([]byte(value), &stored); err != nil {
		return manifest.Options
	}
	return mergeOptions(manifest.Options, stored)
}

func optionRuntimeValue(opt Option) any {
	if opt.Value != nil {
		return opt.Value
	}
	return opt.Default
}

func optionValues(options []Option) map[string]any {
	values := make(map[string]any, len(options))
	for _, opt := range options {
		if opt.Key != "" {
			values[opt.Key] = optionRuntimeValue(opt)
		}
	}
	return values
}

func optionCSSVariables(options []Option, manifest Manifest) map[string]any {
	variables := make(map[string]any)
	for _, token := range manifest.DesignTokens {
		if token.CSSVariable != "" {
			variables[token.CSSVariable] = token.Default
		}
	}
	for _, opt := range options {
		if opt.CSSVariable != "" {
			variables[opt.CSSVariable] = optionRuntimeValue(opt)
		}
	}
	return variables
}

func cssVariableText(variables map[string]any) string {
	keys := make([]string, 0, len(variables))
	for key := range variables {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString(":root{\n")
	for _, key := range keys {
		if key == "" || !strings.HasPrefix(key, "--") {
			continue
		}
		b.WriteString("  ")
		b.WriteString(key)
		b.WriteString(": ")
		b.WriteString(fmt.Sprint(variables[key]))
		b.WriteString(";\n")
	}
	b.WriteString("}\n")
	return b.String()
}

func mergeOptions(schema []Option, stored []Option) []Option {
	if len(schema) == 0 {
		return stored
	}
	storedByKey := make(map[string]Option, len(stored))
	for _, opt := range stored {
		storedByKey[opt.Key] = opt
	}
	merged := make([]Option, 0, len(schema))
	for _, opt := range schema {
		if saved, ok := storedByKey[opt.Key]; ok {
			opt.Value = optionRuntimeValue(saved)
		}
		merged = append(merged, opt)
	}
	return merged
}

func normalizeEntryPoints(manifest Manifest) Entrypoints {
	entrypoints := manifest.Entrypoints
	if entrypoints.UI == "" {
		entrypoints.UI = "index.html"
	}
	return entrypoints
}

func (e *Engine) runtimeTheme() (string, Manifest, []Option) {
	themeID := e.activeThemeID()
	manifest := e.manifestForTheme(themeID)
	if manifest.ID != themeID {
		themeID = manifest.ID
	}
	manifest.Entrypoints = normalizeEntryPoints(manifest)
	options := e.optionsForTheme(themeID, manifest)
	return themeID, manifest, options
}

func (e *Engine) publicURLs(themeID string) gin.H {
	return gin.H{
		"api_base":         "/api/public",
		"ws_base":          "/ws/public",
		"ui":               "/themes/ui",
		"asset_base":       "/themes/static",
		"theme_asset_base": "/themes/assets/" + themeID,
		"sdk":              "/themes/sdk.js",
		"bootstrap":        "/api/public/bootstrap",
		"theme":            "/api/public/theme",
		"theme_css":        "/api/public/theme.css",
		"theme_schema":     "/api/public/theme/schema",
		"capabilities":     "/api/public/capabilities",
		"openapi":          "/api/public/openapi.json",
		"status":           "/api/public/status",
		"site_settings":    "/api/public/site-settings",
		"summary":          "/api/public/summary",
		"nodes":            "/api/public/nodes",
		"node":             "/api/public/nodes/{id}",
		"node_metrics":     "/api/public/nodes/{id}/metrics",
		"groups":           "/api/public/groups",
		"tags":             "/api/public/tags",
		"geo":              "/api/public/geo",
		"timeline":         "/api/public/timeline",
		"compat":           "/api/public/compat/{format}",
		"prometheus":       "/api/public/prometheus",
		"ping":             "/api/public/ping",
		"ping_targets":     "/api/public/ping/targets",
		"ping_node":        "/api/public/ping/node?agent_id={id}",
		"ping_chart":       "/api/public/ping/chart?target_id={id}&agent_id={agent_id}&minutes=60&limit=300",
	}
}

func (e *Engine) PublicTheme(c *gin.Context) {
	themeID, manifest, options := e.runtimeTheme()
	cssVariables := optionCSSVariables(options, manifest)
	c.JSON(http.StatusOK, gin.H{
		"active_theme":     themeID,
		"manifest":         manifest,
		"options":          options,
		"option_values":    optionValues(options),
		"css_variables":    cssVariables,
		"css_text":         cssVariableText(cssVariables),
		"asset_base":       "/themes/static",
		"theme_asset_base": "/themes/assets/" + themeID,
		"urls":             e.publicURLs(themeID),
		"api": gin.H{
			"version": ThemeAPIVersion,
		},
	})
}

func (e *Engine) publicStatus() (model.PublicStatus, error) {
	agents, err := e.db.ListAgents()
	if err != nil {
		return model.PublicStatus{}, err
	}
	agentIDs := make([]int64, 0, len(agents))
	for _, a := range agents {
		agentIDs = append(agentIDs, a.ID)
	}
	latestMetrics, err := e.db.GetLatestMetricsForAgents(agentIDs)
	if err != nil {
		return model.PublicStatus{}, err
	}
	latestPings, err := e.db.GetLatestAgentPingsForAgents(agentIDs)
	if err != nil {
		return model.PublicStatus{}, err
	}
	pubAgents := make([]model.PublicAgent, 0, len(agents))
	for _, a := range agents {
		pa := model.PublicAgent{
			ID:        a.ID,
			UUID:      a.UUID,
			Name:      a.Name,
			Hostname:  a.Hostname,
			Status:    a.Status,
			OS:        a.OS,
			Arch:      a.Arch,
			Country:   a.Country,
			Region:    a.Region,
			LastSeen:  a.LastSeen.Format(time.RFC3339),
			Tags:      a.Tags,
			GroupName: a.GroupName,
		}
		if m := latestMetrics[a.ID]; m != nil {
			pa.CPUPercent = m.CPUPercent
			pa.MemoryPercent = m.MemoryPercent
			pa.MemoryTotal = m.MemoryTotal
			pa.MemoryUsed = m.MemoryUsed
			pa.DiskPercent = m.DiskPercent
			pa.DiskTotal = m.DiskTotal
			pa.DiskUsed = m.DiskUsed
			pa.NetworkRx = m.NetworkRx
			pa.NetworkTx = m.NetworkTx
			pa.Load1 = m.Load1
			pa.Load5 = m.Load5
			pa.Load15 = m.Load15
			pa.Uptime = m.Uptime
		}
		if p := latestPings[a.ID]; p != nil {
			pa.LatestRTT = p.Latency
			pa.LatestPingID = p.TargetID
		}
		pubAgents = append(pubAgents, pa)
	}
	return model.PublicStatus{Agents: pubAgents}, nil
}

func (e *Engine) PublicBootstrap(c *gin.Context) {
	themeID, manifest, options := e.runtimeTheme()
	settings, err := e.db.GetSiteSettings()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get settings"})
		return
	}
	status, err := e.publicStatus()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get status"})
		return
	}
	summary := publicSummaryFromStatus(status)
	cssVariables := optionCSSVariables(options, manifest)
	c.JSON(http.StatusOK, gin.H{
		"api": gin.H{
			"version": ThemeAPIVersion,
		},
		"theme": gin.H{
			"active_theme":     themeID,
			"manifest":         manifest,
			"options":          options,
			"option_values":    optionValues(options),
			"css_variables":    cssVariables,
			"css_text":         cssVariableText(cssVariables),
			"asset_base":       "/themes/static",
			"theme_asset_base": "/themes/assets/" + themeID,
			"urls":             e.publicURLs(themeID),
			"api": gin.H{
				"version": ThemeAPIVersion,
			},
		},
		"settings": settings,
		"status":   status,
		"summary":  summary,
		"groups":   publicGroups(status.Agents),
		"tags":     publicTags(status.Agents),
	})
}

func publicSummaryFromStatus(status model.PublicStatus) gin.H {
	total := len(status.Agents)
	online := 0
	offline := 0
	errorCount := 0
	var cpuTotal float64
	var memoryTotal float64
	var diskTotal float64
	var rxTotal uint64
	var txTotal uint64
	for _, agent := range status.Agents {
		switch agent.Status {
		case "online":
			online++
		case "error":
			errorCount++
		default:
			offline++
		}
		cpuTotal += agent.CPUPercent
		memoryTotal += agent.MemoryPercent
		diskTotal += agent.DiskPercent
		rxTotal += agent.NetworkRx
		txTotal += agent.NetworkTx
	}
	avg := func(value float64) float64 {
		if total == 0 {
			return 0
		}
		return value / float64(total)
	}
	return gin.H{
		"total":          total,
		"online":         online,
		"offline":        offline,
		"error":          errorCount,
		"availability":   availabilityPercent(online, total),
		"avg_cpu":        avg(cpuTotal),
		"avg_memory":     avg(memoryTotal),
		"avg_disk":       avg(diskTotal),
		"network_rx":     rxTotal,
		"network_tx":     txTotal,
		"generated_at":   time.Now().Format(time.RFC3339),
		"status_message": statusMessage(online, total, errorCount),
	}
}

func availabilityPercent(online int, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(online) * 100 / float64(total)
}

func statusMessage(online int, total int, errorCount int) string {
	if total == 0 {
		return "No nodes"
	}
	if errorCount > 0 {
		return "Partial outage"
	}
	if online == total {
		return "All systems operational"
	}
	if online == 0 {
		return "All nodes offline"
	}
	return "Partial availability"
}

func splitAgentTags(tags string) []string {
	parts := strings.FieldsFunc(tags, func(r rune) bool {
		return r == ',' || r == ';' || r == ' ' || r == '\n' || r == '\t'
	})
	result := make([]string, 0, len(parts))
	seen := map[string]bool{}
	for _, part := range parts {
		tag := strings.TrimSpace(part)
		if tag == "" || seen[tag] {
			continue
		}
		seen[tag] = true
		result = append(result, tag)
	}
	return result
}

func publicGroups(agents []model.PublicAgent) []gin.H {
	groups := map[string]gin.H{}
	for _, agent := range agents {
		groupName := strings.TrimSpace(agent.GroupName)
		if groupName == "" {
			groupName = "default"
		}
		group, ok := groups[groupName]
		if !ok {
			group = gin.H{"name": groupName, "total": 0, "online": 0, "offline": 0, "agents": []int64{}}
			groups[groupName] = group
		}
		group["total"] = group["total"].(int) + 1
		if agent.Status == "online" {
			group["online"] = group["online"].(int) + 1
		} else {
			group["offline"] = group["offline"].(int) + 1
		}
		group["agents"] = append(group["agents"].([]int64), agent.ID)
	}
	names := make([]string, 0, len(groups))
	for name := range groups {
		names = append(names, name)
	}
	sort.Strings(names)
	result := make([]gin.H, 0, len(names))
	for _, name := range names {
		result = append(result, groups[name])
	}
	return result
}

func publicTags(agents []model.PublicAgent) []gin.H {
	tags := map[string]gin.H{}
	for _, agent := range agents {
		for _, tag := range splitAgentTags(agent.Tags) {
			entry, ok := tags[tag]
			if !ok {
				entry = gin.H{"name": tag, "total": 0, "online": 0, "offline": 0, "agents": []int64{}}
				tags[tag] = entry
			}
			entry["total"] = entry["total"].(int) + 1
			if agent.Status == "online" {
				entry["online"] = entry["online"].(int) + 1
			} else {
				entry["offline"] = entry["offline"].(int) + 1
			}
			entry["agents"] = append(entry["agents"].([]int64), agent.ID)
		}
	}
	names := make([]string, 0, len(tags))
	for name := range tags {
		names = append(names, name)
	}
	sort.Strings(names)
	result := make([]gin.H, 0, len(names))
	for _, name := range names {
		result = append(result, tags[name])
	}
	return result
}

func publicAgentByID(status model.PublicStatus, id int64) (*model.PublicAgent, bool) {
	for i := range status.Agents {
		if status.Agents[i].ID == id {
			return &status.Agents[i], true
		}
	}
	return nil, false
}

func metricPoints(metrics []model.Metric) []gin.H {
	points := make([]gin.H, 0, len(metrics))
	for i := len(metrics) - 1; i >= 0; i-- {
		m := metrics[i]
		points = append(points, gin.H{
			"timestamp":      m.Timestamp.Format(time.RFC3339),
			"cpu_percent":    m.CPUPercent,
			"memory_total":   m.MemoryTotal,
			"memory_used":    m.MemoryUsed,
			"memory_percent": m.MemoryPercent,
			"disk_total":     m.DiskTotal,
			"disk_used":      m.DiskUsed,
			"disk_percent":   m.DiskPercent,
			"network_rx":     m.NetworkRx,
			"network_tx":     m.NetworkTx,
			"uptime":         m.Uptime,
			"load_1":         m.Load1,
			"load_5":         m.Load5,
			"load_15":        m.Load15,
		})
	}
	return points
}

func komariNode(agent model.PublicAgent) gin.H {
	return gin.H{
		"id":             agent.ID,
		"uuid":           agent.UUID,
		"name":           agent.Name,
		"ipv4":           agent.Hostname,
		"os":             agent.OS,
		"arch":           agent.Arch,
		"status":         agent.Status,
		"latest_rtt":     agent.LatestRTT,
		"latest_ping_id": agent.LatestPingID,
		"region":         agent.Region,
		"country":        agent.Country,
		"group":          agent.GroupName,
		"tags":           agent.Tags,
		"uptime":         agent.Uptime,
		"stats": gin.H{
			"cpu":        gin.H{"usage": agent.CPUPercent},
			"ram":        gin.H{"total": agent.MemoryTotal, "used": agent.MemoryUsed, "used_percent": agent.MemoryPercent},
			"disk":       gin.H{"total": agent.DiskTotal, "used": agent.DiskUsed, "used_percent": agent.DiskPercent},
			"network":    gin.H{"up": agent.NetworkTx, "down": agent.NetworkRx},
			"load":       gin.H{"load1": agent.Load1, "load5": agent.Load5, "load15": agent.Load15},
			"uptime":     agent.Uptime,
			"updated_at": agent.LastSeen,
		},
	}
}

func serverStatusNode(agent model.PublicAgent) gin.H {
	return gin.H{
		"name":       agent.Name,
		"type":       agent.OS,
		"host":       agent.Hostname,
		"location":   strings.TrimSpace(strings.TrimSpace(agent.Country + " " + agent.Region)),
		"online":     agent.Status == "online",
		"uptime":     agent.Uptime,
		"load":       agent.Load1,
		"network_rx": agent.NetworkRx,
		"network_tx": agent.NetworkTx,
		"cpu":        agent.CPUPercent,
		"memory":     agent.MemoryPercent,
		"hdd":        agent.DiskPercent,
	}
}

func statuspageComponent(agent model.PublicAgent) gin.H {
	status := "operational"
	if agent.Status == "error" {
		status = "degraded_performance"
	} else if agent.Status != "online" {
		status = "major_outage"
	}
	return gin.H{
		"id":          fmt.Sprintf("node-%d", agent.ID),
		"name":        agent.Name,
		"status":      status,
		"group":       agent.GroupName,
		"description": strings.TrimSpace(strings.TrimSpace(agent.Country + " " + agent.Region)),
		"updated_at":  agent.LastSeen,
	}
}

func uptimeKumaMonitor(agent model.PublicAgent) gin.H {
	return gin.H{
		"id":       agent.ID,
		"name":     agent.Name,
		"url":      agent.Hostname,
		"type":     "push",
		"active":   true,
		"status":   map[bool]int{true: 1, false: 0}[agent.Status == "online"],
		"ping":     agent.LatestRTT,
		"hostname": agent.Hostname,
		"tags":     splitAgentTags(agent.Tags),
	}
}

func publicEndpoints() []gin.H {
	return []gin.H{
		{"name": "bootstrap", "group": "runtime", "method": "GET", "path": "/api/public/bootstrap", "description": "Theme, settings, status, summary, groups, and tags in one response.", "response_schema": "PublicBootstrap", "example": "/api/public/bootstrap?token=YOUR_TOKEN"},
		{"name": "theme", "group": "theme", "method": "GET", "path": "/api/public/theme", "description": "Active theme metadata, options, CSS variables, asset URLs, and API version.", "response_schema": "PublicTheme", "example": "/api/public/theme?token=YOUR_TOKEN"},
		{"name": "theme_css", "group": "theme", "method": "GET", "path": "/api/public/theme.css", "description": "Runtime CSS variables generated from theme tokens and saved options.", "response_schema": "CssText", "example": "/api/public/theme.css?token=YOUR_TOKEN"},
		{"name": "theme_schema", "group": "theme", "method": "GET", "path": "/api/public/theme/schema", "description": "Manifest, option field, endpoint, and theme package schema for theme authors.", "response_schema": "ThemeSchema", "example": "/api/public/theme/schema?token=YOUR_TOKEN"},
		{"name": "capabilities", "group": "developer", "method": "GET", "path": "/api/public/capabilities", "description": "Machine-readable Yumi capability map for public pages, themes, and integrations.", "response_schema": "CapabilityMap", "example": "/api/public/capabilities?token=YOUR_TOKEN"},
		{"name": "openapi", "group": "developer", "method": "GET", "path": "/api/public/openapi.json", "description": "OpenAPI 3.0 document for Yumi public endpoints with schemas and auth parameters.", "response_schema": "OpenAPI", "example": "/api/public/openapi.json?token=YOUR_TOKEN"},
		{"name": "status", "group": "status", "method": "GET", "path": "/api/public/status", "description": "Current public node status, including latest resource and latency data.", "response_schema": "PublicStatus", "example": "/api/public/status?token=YOUR_TOKEN"},
		{"name": "site_settings", "group": "runtime", "method": "GET", "path": "/api/public/site-settings", "description": "Public page branding, visibility, announcement, and custom presentation settings.", "response_schema": "PublicSettings", "example": "/api/public/site-settings?token=YOUR_TOKEN"},
		{"name": "summary", "group": "status", "method": "GET", "path": "/api/public/summary", "description": "Aggregate node count, availability, average load, and traffic totals.", "response_schema": "PublicSummary", "example": "/api/public/summary?token=YOUR_TOKEN"},
		{"name": "nodes", "group": "status", "method": "GET", "path": "/api/public/nodes", "description": "Filterable node list with status, group, tag, and search query support.", "response_schema": "PublicNodeList", "query": []gin.H{{"name": "status", "type": "string"}, {"name": "group", "type": "string"}, {"name": "tag", "type": "string"}, {"name": "search", "type": "string"}}, "example": "/api/public/nodes?status=online&token=YOUR_TOKEN"},
		{"name": "node", "group": "status", "method": "GET", "path": "/api/public/nodes/{id}", "description": "Single public node with its latest public ping target states.", "response_schema": "PublicNodeDetail", "path_params": []gin.H{{"name": "id", "type": "integer"}}, "example": "/api/public/nodes/1?token=YOUR_TOKEN"},
		{"name": "node_metrics", "group": "telemetry", "method": "GET", "path": "/api/public/nodes/{id}/metrics", "description": "Recent metric history for one node, suitable for CPU, memory, disk, traffic, and load charts.", "response_schema": "PublicNodeMetrics", "path_params": []gin.H{{"name": "id", "type": "integer"}}, "query": []gin.H{{"name": "limit", "type": "integer"}}, "example": "/api/public/nodes/1/metrics?limit=120&token=YOUR_TOKEN"},
		{"name": "groups", "group": "status", "method": "GET", "path": "/api/public/groups", "description": "Group counts, online/offline totals, and node ids for grouped dashboards.", "response_schema": "PublicGroups", "example": "/api/public/groups?token=YOUR_TOKEN"},
		{"name": "tags", "group": "status", "method": "GET", "path": "/api/public/tags", "description": "Tag counts, online/offline totals, and node ids for metadata filters.", "response_schema": "PublicTags", "example": "/api/public/tags?token=YOUR_TOKEN"},
		{"name": "geo", "group": "status", "method": "GET", "path": "/api/public/geo", "description": "Country and region aggregation for maps and global availability widgets.", "response_schema": "PublicGeo", "example": "/api/public/geo?token=YOUR_TOKEN"},
		{"name": "timeline", "group": "telemetry", "method": "GET", "path": "/api/public/timeline", "description": "Recent per-node metric series for global charts and live operations boards.", "response_schema": "PublicTimeline", "query": []gin.H{{"name": "limit", "type": "integer"}, {"name": "nodes", "type": "integer"}}, "example": "/api/public/timeline?limit=80&nodes=8&token=YOUR_TOKEN"},
		{"name": "formats", "group": "integrations", "method": "GET", "path": "/api/public/compat/{format}", "description": "Read-only status data formatted for supported external dashboard ecosystems.", "response_schema": "IntegrationFormat", "path_params": []gin.H{{"name": "format", "type": "string"}}, "example": "/api/public/compat/statuspage?token=YOUR_TOKEN"},
		{"name": "prometheus", "group": "integrations", "method": "GET", "path": "/api/public/prometheus", "description": "Prometheus text exposition for public node health and resource metrics.", "response_schema": "PrometheusText", "example": "/api/public/prometheus?token=YOUR_TOKEN"},
		{"name": "ping", "group": "ping", "method": "GET", "path": "/api/public/ping", "description": "Single public ping check for diagnostics and synthetic monitoring probes.", "response_schema": "PingResult", "query": []gin.H{{"name": "target", "type": "string"}, {"name": "type", "type": "string"}, {"name": "port", "type": "integer"}}, "example": "/api/public/ping?target=example.com&type=tcp&port=443&token=YOUR_TOKEN"},
		{"name": "ping_targets", "group": "ping", "method": "GET", "path": "/api/public/ping/targets", "description": "Public ping targets and source status for uptime and latency dashboards.", "response_schema": "PingTargets", "example": "/api/public/ping/targets?token=YOUR_TOKEN"},
		{"name": "ping_node", "group": "ping", "method": "GET", "path": "/api/public/ping/node", "description": "Ping target states observed from a specific node.", "response_schema": "NodePingStatus", "query": []gin.H{{"name": "agent_id", "type": "integer", "required": true}}, "example": "/api/public/ping/node?agent_id=1&token=YOUR_TOKEN"},
		{"name": "ping_chart", "group": "ping", "method": "GET", "path": "/api/public/ping/chart", "description": "Latency chart data by target, optional node, time window, and point limit.", "response_schema": "PingChart", "query": []gin.H{{"name": "target_id", "type": "integer", "required": true}, {"name": "agent_id", "type": "integer"}, {"name": "minutes", "type": "integer"}, {"name": "limit", "type": "integer"}}, "example": "/api/public/ping/chart?target_id=1&minutes=60&limit=300&token=YOUR_TOKEN"},
	}
}

func publicCapabilityGroups() []gin.H {
	return []gin.H{
		{"key": "agent_observability", "label": "Agent Observability", "summary": "Live node inventory, resource telemetry, group/tag metadata, location aggregation, and metric history.", "public": true, "endpoints": []string{"status", "summary", "nodes", "node", "node_metrics", "timeline", "groups", "tags", "geo"}, "dashboard": []string{"Dashboard", "Agent detail", "Metric history"}},
		{"key": "realtime_status", "label": "Realtime Status Stream", "summary": "WebSocket push channel for status_update and full_update messages, with HTTP polling fallback for public pages.", "public": true, "endpoints": []string{"/ws/public", "status"}, "dashboard": []string{"Public page live feed", "Dashboard refresh"}},
		{"key": "ping_monitoring", "label": "Ping Monitoring", "summary": "Synthetic TCP/ICMP checks, public target lists, per-node probe state, and latency charts.", "public": true, "endpoints": []string{"ping", "ping_targets", "ping_node", "ping_chart"}, "dashboard": []string{"Ping targets", "Ping charts", "Node detail latency"}},
		{"key": "theme_runtime", "label": "Theme Runtime", "summary": "Installable theme packages, runtime options, CSS variables, SDK, schema, and active-theme bootstrap payloads.", "public": true, "endpoints": []string{"bootstrap", "theme", "theme_css", "theme_schema", "capabilities", "openapi"}, "dashboard": []string{"Theme engine", "Theme options", "Public page"}},
		{"key": "access_control", "label": "Access Control", "summary": "JWT-protected admin dashboard plus full/restricted API tokens for agents and public read-only pages.", "public": false, "endpoints": []string{"/api/auth/login", "/api/tokens", "/api/public/*"}, "dashboard": []string{"Token management", "User management", "OAuth admins"}},
		{"key": "open_integrations", "label": "Open Integrations", "summary": "OpenAPI, machine-readable capability map, Prometheus export, and read-only integration formats for external dashboards.", "public": true, "endpoints": []string{"capabilities", "openapi", "prometheus", "formats"}, "dashboard": []string{"Open API console", "Public API docs"}},
		{"key": "outbound_events", "label": "Outbound Events", "summary": "Webhook subscriptions push agent/ping state transitions to third-party HTTP receivers, signed with HMAC-SHA256 and retried with backoff.", "public": false, "endpoints": []string{"/api/webhooks", "/api/webhooks/:id/test", "/api/webhooks/:id/deliveries"}, "dashboard": []string{"Webhooks"}},
		{"key": "managed_workers", "label": "Managed Workers", "summary": "Stored JS scripts run on cron schedules in tenant-scoped sandboxes, with bounded fetch, KV namespace, and timeout enforcement.", "public": false, "endpoints": []string{"/api/worker/jobs", "/api/v1/rpc yumi.worker.run"}, "dashboard": []string{"Worker Jobs"}},
		{"key": "http_triggers", "label": "HTTP Triggers", "summary": "Public URLs at /api/triggers/<slug> synchronously execute a stored script and return its JSON result. Optional HMAC signing.", "public": true, "endpoints": []string{"/api/triggers/{slug}", "/api/worker/triggers"}, "dashboard": []string{"Triggers"}},
	}
}

func publicSchemas() gin.H {
	stringSchema := gin.H{"type": "string"}
	numberSchema := gin.H{"type": "number"}
	integerSchema := gin.H{"type": "integer"}
	return gin.H{
		"PublicAgent": gin.H{"type": "object", "description": "A public Yumi node with latest resource and latency fields.", "properties": gin.H{
			"id": integerSchema, "uuid": stringSchema, "name": stringSchema, "hostname": stringSchema, "status": stringSchema, "os": stringSchema, "arch": stringSchema, "country": stringSchema, "region": stringSchema,
			"cpu_percent": numberSchema, "memory_percent": numberSchema, "memory_total": integerSchema, "memory_used": integerSchema, "disk_percent": numberSchema, "disk_total": integerSchema, "disk_used": integerSchema,
			"network_rx": integerSchema, "network_tx": integerSchema, "latest_rtt": numberSchema, "load_1": numberSchema, "load_5": numberSchema, "load_15": numberSchema, "uptime": integerSchema, "last_seen": stringSchema, "tags": stringSchema, "group_name": stringSchema,
		}},
		"PublicSummary":     gin.H{"type": "object", "properties": gin.H{"total": integerSchema, "online": integerSchema, "offline": integerSchema, "error": integerSchema, "availability": numberSchema, "avg_cpu": numberSchema, "avg_memory": numberSchema, "avg_disk": numberSchema, "network_rx": integerSchema, "network_tx": integerSchema, "generated_at": stringSchema, "status_message": stringSchema}},
		"MetricPoint":       gin.H{"type": "object", "properties": gin.H{"timestamp": stringSchema, "cpu_percent": numberSchema, "memory_percent": numberSchema, "disk_percent": numberSchema, "network_rx": integerSchema, "network_tx": integerSchema, "uptime": integerSchema, "load_1": numberSchema, "load_5": numberSchema, "load_15": numberSchema}},
		"PublicBootstrap":   gin.H{"type": "object", "properties": gin.H{"api": gin.H{"type": "object"}, "theme": gin.H{"$ref": "#/components/schemas/PublicTheme"}, "settings": gin.H{"type": "object"}, "status": gin.H{"$ref": "#/components/schemas/PublicStatus"}, "summary": gin.H{"$ref": "#/components/schemas/PublicSummary"}, "groups": gin.H{"type": "array"}, "tags": gin.H{"type": "array"}}},
		"PublicTheme":       gin.H{"type": "object", "properties": gin.H{"active_theme": stringSchema, "manifest": gin.H{"type": "object"}, "options": gin.H{"type": "array"}, "option_values": gin.H{"type": "object"}, "css_variables": gin.H{"type": "object"}, "urls": gin.H{"type": "object"}, "api": gin.H{"type": "object"}}},
		"PublicStatus":      gin.H{"type": "object", "properties": gin.H{"agents": gin.H{"type": "array", "items": gin.H{"$ref": "#/components/schemas/PublicAgent"}}}},
		"PublicNodeList":    gin.H{"type": "object", "properties": gin.H{"nodes": gin.H{"type": "array", "items": gin.H{"$ref": "#/components/schemas/PublicAgent"}}}},
		"PublicNodeDetail":  gin.H{"type": "object", "properties": gin.H{"node": gin.H{"$ref": "#/components/schemas/PublicAgent"}, "ping_targets": gin.H{"type": "array"}}},
		"PublicNodeMetrics": gin.H{"type": "object", "properties": gin.H{"node_id": integerSchema, "metrics": gin.H{"type": "array"}, "points": gin.H{"type": "array", "items": gin.H{"$ref": "#/components/schemas/MetricPoint"}}}},
		"PublicTimeline":    gin.H{"type": "object", "properties": gin.H{"series": gin.H{"type": "array"}}},
		"PublicGroups":      gin.H{"type": "object", "properties": gin.H{"groups": gin.H{"type": "array"}}},
		"PublicTags":        gin.H{"type": "object", "properties": gin.H{"tags": gin.H{"type": "array"}}},
		"PublicGeo":         gin.H{"type": "object", "properties": gin.H{"locations": gin.H{"type": "array"}}},
		"PingTargets":       gin.H{"type": "object", "properties": gin.H{"targets": gin.H{"type": "array"}}},
		"NodePingStatus":    gin.H{"type": "object", "properties": gin.H{"targets": gin.H{"type": "array"}}},
		"PingChart":         gin.H{"type": "object", "properties": gin.H{"target": gin.H{"type": "object"}, "points": gin.H{"type": "array"}}},
		"CapabilityMap":     gin.H{"type": "object", "properties": gin.H{"product": gin.H{"type": "object"}, "capability_groups": gin.H{"type": "array"}, "endpoints": gin.H{"type": "array"}}},
		"ThemeSchema":       gin.H{"type": "object"}, "IntegrationFormat": gin.H{"type": "object"}, "PrometheusText": gin.H{"type": "string"}, "CssText": gin.H{"type": "string"}, "PingResult": gin.H{"type": "object"}, "OpenAPI": gin.H{"type": "object"}, "PublicSettings": gin.H{"type": "object"},
	}
}

func publicCapabilities() gin.H {
	return gin.H{
		"api":               gin.H{"version": ThemeAPIVersion, "name": "Yumi Public API", "stability": "stable"},
		"product":           gin.H{"name": "Yumi", "summary": "Go server monitoring platform with realtime public status pages, React dashboard, installable themes, ping monitoring, and read-only public integrations."},
		"auth":              gin.H{"query": "token", "header": "X-API-Token", "runtime_config": "/yumi.config.js", "token_types": []string{"restricted", "full"}, "public_recommendation": "Use restricted tokens for browser-visible public pages."},
		"capability_groups": publicCapabilityGroups(),
		"option_types":      []string{"string", "textarea", "number", "range", "select", "multiselect", "boolean", "color", "image", "url", "json"},
		"integration_formats": []gin.H{
			{"key": "komari", "label": "Komari-style node list"},
			{"key": "serverstatus", "label": "ServerStatus-style servers"},
			{"key": "nezha", "label": "Nezha-style servers"},
			{"key": "statuspage", "label": "StatusPage components"},
			{"key": "upptime", "label": "Upptime components"},
			{"key": "uptime-kuma", "label": "Uptime Kuma monitors"},
		},
		"compat_formats": []string{"komari", "serverstatus", "nezha", "statuspage", "upptime", "uptime-kuma", "uptimekuma"},
		"endpoints":      publicEndpoints(),
		"schemas":        publicSchemas(),
		"websocket":      gin.H{"url": "/ws/public", "messages": []string{"status_update", "full_update"}, "payload": "{ type, payload: { agents } }"},
		"webhook_events": webhookEventsCatalogue(),
		"sdk_typings": gin.H{
			"language":    "typescript",
			"path":        "/api/worker/yumi.d.ts",
			"description": "TypeScript declarations for the Worker runtime (yumi global + request global). Drop next to your script and reference it for IDE completion.",
			"applies_to":  []string{"yumi.worker.run", "worker_jobs", "worker_triggers"},
		},
		"jsonrpc": gin.H{
			"path":           "/api/v1/rpc/",
			"version":        "2.0",
			"methods_lookup": "/api/v1/rpc/methods",
			"description":    "JSON-RPC 2.0 endpoint for KV, sandboxed JS workers, and read-only node/ping queries. Capability-gated via the same API token used for /api/public.",
		},
		"admin_surface": []gin.H{
			{"name": "Dashboard", "path": "/", "auth": "JWT", "description": "Protected operations dashboard."},
			{"name": "Theme Engine", "path": "/themes", "auth": "JWT", "description": "Install, activate, configure, and document themes."},
			{"name": "Webhooks", "path": "/webhooks", "auth": "JWT", "description": "Outbound subscriptions for agent and ping events."},
			{"name": "Worker Jobs", "path": "/worker", "auth": "JWT", "description": "Cron-scheduled JS scripts in tenant KV namespaces."},
			{"name": "HTTP Triggers", "path": "/worker/triggers", "auth": "JWT", "description": "Public URL endpoints that synchronously execute a stored script."},
			{"name": "Open API Console", "path": "/open-api", "auth": "JWT", "description": "Visual capability map and public API reference."},
		},
	}
}

// webhookEventsCatalogue documents the events Yumi will POST to subscribed
// receivers, so SDK code-gen / contract tests can pick them up.
func webhookEventsCatalogue() []gin.H {
	return []gin.H{
		{
			"type":        "agent.online",
			"description": "Fired when an agent first connects (or reconnects) to a server.",
			"data": gin.H{
				"agent_id": "integer", "hostname": "string",
			},
		},
		{
			"type":        "agent.offline",
			"description": "Fired when an agent disconnects or its heartbeat times out. The reason field is 'disconnect' or 'heartbeat_timeout'.",
			"data": gin.H{
				"agent_id": "integer", "hostname": "string", "reason": "string",
			},
		},
		{
			"type":        "ping.up",
			"description": "Ping target transitioned from down/unknown to up. Emitted only on transitions, not every probe.",
			"data": gin.H{
				"target_id": "integer", "target_name": "string", "host": "string", "port": "integer",
				"type": "string", "latency": "number", "agent_id": "integer (when from distributed agent probe)",
				"prev_status": "string",
			},
		},
		{
			"type":        "ping.down",
			"description": "Ping target transitioned to down. Emitted only on transitions.",
			"data": gin.H{
				"target_id": "integer", "target_name": "string", "host": "string", "port": "integer",
				"type": "string", "error": "string", "prev_status": "string",
			},
		},
		{
			"type":        "webhook.test",
			"description": "Synthetic event emitted by the dashboard \"Send test\" button.",
			"data": gin.H{
				"subscription_id": "integer", "message": "string",
			},
		},
	}
}

func openAPIParameters(endpoint gin.H) []gin.H {
	params := []gin.H{
		{"name": "token", "in": "query", "required": false, "schema": gin.H{"type": "string"}, "description": "Public API token. Prefer X-API-Token header for non-browser clients."},
	}
	if items, ok := endpoint["path_params"].([]gin.H); ok {
		for _, item := range items {
			params = append(params, gin.H{"name": item["name"], "in": "path", "required": true, "schema": gin.H{"type": item["type"]}})
		}
	}
	if items, ok := endpoint["query"].([]gin.H); ok {
		for _, item := range items {
			required, _ := item["required"].(bool)
			params = append(params, gin.H{"name": item["name"], "in": "query", "required": required, "schema": gin.H{"type": item["type"]}})
		}
	}
	return params
}

func publicOpenAPI() gin.H {
	paths := gin.H{}
	for _, endpoint := range publicEndpoints() {
		method := strings.ToLower(endpoint["method"].(string))
		responseSchema := endpoint["response_schema"].(string)
		contentType := "application/json"
		if responseSchema == "PrometheusText" || responseSchema == "CssText" {
			contentType = "text/plain"
		}
		paths[endpoint["path"].(string)] = gin.H{
			method: gin.H{
				"tags":        []string{endpoint["group"].(string)},
				"operationId": endpoint["name"],
				"summary":     endpoint["description"],
				"parameters":  openAPIParameters(endpoint),
				"responses": gin.H{
					"200": gin.H{"description": "OK", "content": gin.H{contentType: gin.H{"schema": gin.H{"$ref": "#/components/schemas/" + responseSchema}}}},
					"401": gin.H{"description": "Missing, invalid, or expired public API token."},
					"403": gin.H{"description": "Token does not have the required permission level."},
				},
			},
		}
	}
	return gin.H{
		"openapi": "3.0.3",
		"info": gin.H{
			"title":       "Yumi Public API",
			"version":     ThemeAPIVersion,
			"description": "Public, browser-safe API for Yumi status pages, installable themes, telemetry dashboards, ping charts, and read-only integrations.",
		},
		"servers":  []gin.H{{"url": "/", "description": "Current Yumi server"}},
		"security": []gin.H{{"ApiTokenHeader": []string{}}, {"ApiTokenQuery": []string{}}},
		"tags": []gin.H{
			{"name": "runtime", "description": "Bootstrap and public page runtime."},
			{"name": "theme", "description": "Theme metadata, schemas, CSS, and package runtime."},
			{"name": "developer", "description": "Capability maps and OpenAPI metadata."},
			{"name": "status", "description": "Node status, grouping, tags, and geo views."},
			{"name": "telemetry", "description": "Metric history and live chart data."},
			{"name": "ping", "description": "Synthetic monitoring and latency charts."},
			{"name": "integrations", "description": "Prometheus and read-only external formats."},
		},
		"paths": paths,
		"components": gin.H{
			"securitySchemes": gin.H{
				"ApiTokenHeader": gin.H{"type": "apiKey", "in": "header", "name": "X-API-Token"},
				"ApiTokenQuery":  gin.H{"type": "apiKey", "in": "query", "name": "token"},
			},
			"schemas": publicSchemas(),
		},
	}
}

func publicGeo(agents []model.PublicAgent) []gin.H {
	places := map[string]gin.H{}
	for _, agent := range agents {
		country := strings.TrimSpace(agent.Country)
		region := strings.TrimSpace(agent.Region)
		if country == "" {
			country = "Unknown"
		}
		key := country + "\x00" + region
		entry, ok := places[key]
		if !ok {
			entry = gin.H{"country": country, "region": region, "total": 0, "online": 0, "offline": 0, "agents": []int64{}}
			places[key] = entry
		}
		entry["total"] = entry["total"].(int) + 1
		if agent.Status == "online" {
			entry["online"] = entry["online"].(int) + 1
		} else {
			entry["offline"] = entry["offline"].(int) + 1
		}
		entry["agents"] = append(entry["agents"].([]int64), agent.ID)
	}
	keys := make([]string, 0, len(places))
	for key := range places {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	result := make([]gin.H, 0, len(keys))
	for _, key := range keys {
		result = append(result, places[key])
	}
	return result
}

func (e *Engine) PublicCapabilities(c *gin.Context) {
	c.JSON(http.StatusOK, publicCapabilities())
}

func (e *Engine) PublicOpenAPI(c *gin.Context) {
	c.JSON(http.StatusOK, publicOpenAPI())
}

func (e *Engine) PublicSummary(c *gin.Context) {
	status, err := e.publicStatus()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get summary"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"summary": publicSummaryFromStatus(status)})
}

func (e *Engine) PublicNodes(c *gin.Context) {
	status, err := e.publicStatus()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get nodes"})
		return
	}
	result := status.Agents
	filterStatus := c.Query("status")
	group := c.Query("group")
	tag := c.Query("tag")
	search := strings.ToLower(c.Query("search"))
	if filterStatus != "" || group != "" || tag != "" || search != "" {
		result = make([]model.PublicAgent, 0, len(status.Agents))
		for _, agent := range status.Agents {
			if filterStatus != "" && filterStatus != "all" && agent.Status != filterStatus {
				continue
			}
			if group != "" && agent.GroupName != group {
				continue
			}
			if tag != "" {
				matched := false
				for _, agentTag := range splitAgentTags(agent.Tags) {
					if agentTag == tag {
						matched = true
						break
					}
				}
				if !matched {
					continue
				}
			}
			if search != "" {
				haystack := strings.ToLower(agent.Name + " " + agent.Hostname + " " + agent.Region + " " + agent.Country + " " + agent.OS + " " + agent.Tags + " " + agent.UUID)
				if !strings.Contains(haystack, search) {
					continue
				}
			}
			result = append(result, agent)
		}
	}
	c.JSON(http.StatusOK, gin.H{"nodes": result})
}

func (e *Engine) PublicNode(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid node id"})
		return
	}
	status, err := e.publicStatus()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get node"})
		return
	}
	agent, ok := publicAgentByID(status, id)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "node not found"})
		return
	}
	pingStatuses, _ := e.db.GetNodePingTargetStatuses(id)
	c.JSON(http.StatusOK, gin.H{"node": agent, "ping_targets": pingStatuses})
}

func (e *Engine) PublicNodeMetrics(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid node id"})
		return
	}
	status, err := e.publicStatus()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get node metrics"})
		return
	}
	if _, ok := publicAgentByID(status, id); !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "node not found"})
		return
	}
	limit := 100
	if raw := c.Query("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 && parsed <= 1000 {
			limit = parsed
		}
	}
	metrics, err := e.db.GetMetricsHistory(id, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get node metrics"})
		return
	}
	if metrics == nil {
		metrics = []model.Metric{}
	}
	c.JSON(http.StatusOK, gin.H{"node_id": id, "metrics": metrics, "points": metricPoints(metrics)})
}

func (e *Engine) PublicGroups(c *gin.Context) {
	status, err := e.publicStatus()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get groups"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"groups": publicGroups(status.Agents)})
}

func (e *Engine) PublicTags(c *gin.Context) {
	status, err := e.publicStatus()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get tags"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"tags": publicTags(status.Agents)})
}

func (e *Engine) PublicThemeCSS(c *gin.Context) {
	_, manifest, options := e.runtimeTheme()
	c.Header("Content-Type", "text/css; charset=utf-8")
	c.String(http.StatusOK, cssVariableText(optionCSSVariables(options, manifest)))
}

func (e *Engine) PublicGeo(c *gin.Context) {
	status, err := e.publicStatus()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get geo data"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"locations": publicGeo(status.Agents)})
}

func (e *Engine) PublicTimeline(c *gin.Context) {
	status, err := e.publicStatus()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get timeline"})
		return
	}
	limit := 30
	if raw := c.Query("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 && parsed <= 300 {
			limit = parsed
		}
	}
	nodeLimit := len(status.Agents)
	if raw := c.Query("nodes"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 && parsed < nodeLimit {
			nodeLimit = parsed
		}
	}
	series := make([]gin.H, 0, nodeLimit)
	for i, agent := range status.Agents {
		if i >= nodeLimit {
			break
		}
		metrics, err := e.db.GetMetricsHistory(agent.ID, limit)
		if err != nil {
			continue
		}
		series = append(series, gin.H{"node": agent, "points": metricPoints(metrics)})
	}
	c.JSON(http.StatusOK, gin.H{"series": series})
}

func prometheusText(status model.PublicStatus) string {
	var b strings.Builder
	summary := publicSummaryFromStatus(status)
	b.WriteString("# HELP yumi_nodes_total Total public nodes\n# TYPE yumi_nodes_total gauge\n")
	b.WriteString(fmt.Sprintf("yumi_nodes_total %d\n", summary["total"]))
	b.WriteString("# HELP yumi_nodes_online Online public nodes\n# TYPE yumi_nodes_online gauge\n")
	b.WriteString(fmt.Sprintf("yumi_nodes_online %d\n", summary["online"]))
	b.WriteString("# HELP yumi_node_status Node online status, 1 means online\n# TYPE yumi_node_status gauge\n")
	for _, agent := range status.Agents {
		value := 0
		if agent.Status == "online" {
			value = 1
		}
		labels := fmt.Sprintf("id=\"%d\",name=\"%s\",group=\"%s\",country=\"%s\"", agent.ID, prometheusEscape(agent.Name), prometheusEscape(agent.GroupName), prometheusEscape(agent.Country))
		b.WriteString(fmt.Sprintf("yumi_node_status{%s} %d\n", labels, value))
		b.WriteString(fmt.Sprintf("yumi_node_cpu_percent{%s} %.4f\n", labels, agent.CPUPercent))
		b.WriteString(fmt.Sprintf("yumi_node_memory_percent{%s} %.4f\n", labels, agent.MemoryPercent))
		b.WriteString(fmt.Sprintf("yumi_node_disk_percent{%s} %.4f\n", labels, agent.DiskPercent))
		b.WriteString(fmt.Sprintf("yumi_node_network_rx_bytes{%s} %d\n", labels, agent.NetworkRx))
		b.WriteString(fmt.Sprintf("yumi_node_network_tx_bytes{%s} %d\n", labels, agent.NetworkTx))
	}
	return b.String()
}

func prometheusEscape(value string) string {
	value = strings.ReplaceAll(value, "\\", "\\\\")
	value = strings.ReplaceAll(value, "\"", "\\\"")
	value = strings.ReplaceAll(value, "\n", "\\n")
	return value
}

func (e *Engine) PublicPrometheus(c *gin.Context) {
	status, err := e.publicStatus()
	if err != nil {
		c.String(http.StatusInternalServerError, "failed to get prometheus data")
		return
	}
	c.Header("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	c.String(http.StatusOK, prometheusText(status))
}

func (e *Engine) PublicCompat(c *gin.Context) {
	format := strings.ToLower(c.Param("format"))
	status, err := e.publicStatus()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get compatibility data"})
		return
	}
	switch format {
	case "komari":
		nodes := make([]gin.H, 0, len(status.Agents))
		for _, agent := range status.Agents {
			nodes = append(nodes, komariNode(agent))
		}
		c.JSON(http.StatusOK, gin.H{"nodes": nodes, "summary": publicSummaryFromStatus(status)})
	case "serverstatus", "nezha":
		servers := make([]gin.H, 0, len(status.Agents))
		for _, agent := range status.Agents {
			servers = append(servers, serverStatusNode(agent))
		}
		c.JSON(http.StatusOK, gin.H{"servers": servers, "updated_at": time.Now().Format(time.RFC3339)})
	case "statuspage", "upptime":
		components := make([]gin.H, 0, len(status.Agents))
		for _, agent := range status.Agents {
			components = append(components, statuspageComponent(agent))
		}
		c.JSON(http.StatusOK, gin.H{"page": gin.H{"name": "Yumi Status", "updated_at": time.Now().Format(time.RFC3339)}, "components": components, "summary": publicSummaryFromStatus(status)})
	case "uptime-kuma", "uptimekuma":
		monitors := make([]gin.H, 0, len(status.Agents))
		for _, agent := range status.Agents {
			monitors = append(monitors, uptimeKumaMonitor(agent))
		}
		c.JSON(http.StatusOK, gin.H{"monitors": monitors, "updated_at": time.Now().Format(time.RFC3339)})
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported compatibility format"})
	}
}

func (e *Engine) PublicThemeSchema(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"api": gin.H{"version": ThemeAPIVersion},
		"manifest": gin.H{
			"required": []string{"id", "name", "version"},
			"entrypoints": gin.H{
				"ui":  "Path under ui/ served by /themes/ui. Defaults to index.html.",
				"css": "Optional CSS file path under ui/ for tooling/documentation.",
				"js":  "Optional JS file path under ui/ for tooling/documentation.",
			},
			"metadata": []string{"description", "thumbnail", "screenshots", "tags", "homepage", "license", "developer", "compatibility"},
		},
		"option_types":  []string{"string", "textarea", "number", "range", "select", "multiselect", "boolean", "color", "image", "url", "json"},
		"option_fields": []string{"key", "label", "description", "type", "default", "choices", "placeholder", "group", "order", "required", "min", "max", "step", "unit", "css_variable", "accept", "multiple"},
		"public_endpoints": gin.H{
			"bootstrap":     "/api/public/bootstrap",
			"theme":         "/api/public/theme",
			"theme_css":     "/api/public/theme.css",
			"theme_schema":  "/api/public/theme/schema",
			"capabilities":  "/api/public/capabilities",
			"openapi":       "/api/public/openapi.json",
			"summary":       "/api/public/summary",
			"nodes":         "/api/public/nodes",
			"node":          "/api/public/nodes/{id}",
			"node_metrics":  "/api/public/nodes/{id}/metrics",
			"groups":        "/api/public/groups",
			"tags":          "/api/public/tags",
			"geo":           "/api/public/geo",
			"timeline":      "/api/public/timeline",
			"compat":        "/api/public/compat/{format}",
			"prometheus":    "/api/public/prometheus",
			"status":        "/api/public/status",
			"site_settings": "/api/public/site-settings",
			"ping_targets":  "/api/public/ping/targets",
			"ping_node":     "/api/public/ping/node?agent_id={id}",
			"ping_chart":    "/api/public/ping/chart?target_id={id}&agent_id={agent_id}&minutes=60&limit=300",
		},
		"compat_formats": []string{"komari", "serverstatus", "nezha", "statuspage", "upptime", "uptime-kuma", "uptimekuma"},
		"websocket": gin.H{
			"url":      "/ws/public",
			"messages": []string{"status_update", "full_update"},
		},
	})
}

// ListInstalled scans /opt/yumi/themes/ and reads manifests
func (e *Engine) ListInstalled() ([]Manifest, error) {
	entries, err := os.ReadDir(themesBaseDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []Manifest{e.defaultManifest()}, nil
		}
		return nil, err
	}

	themes := []Manifest{e.defaultManifest()}
	seen := map[string]bool{"default": true}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		m, err := readManifestFromDir(filepath.Join(themesBaseDir, entry.Name()))
		if err != nil || seen[m.ID] {
			continue
		}
		seen[m.ID] = true
		themes = append(themes, m)
	}
	return themes, nil
}

// Install handles .ytp file upload and extraction
func (e *Engine) Install(c *gin.Context) {
	file, err := c.FormFile("theme")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "theme file is required"})
		return
	}
	if !strings.HasSuffix(strings.ToLower(file.Filename), ".ytp") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "only .ytp files are accepted"})
		return
	}

	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to open uploaded file"})
		return
	}
	defer src.Close()

	// Create temp file
	tmpFile, err := os.CreateTemp("", "yumi-theme-*.zip")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create temp file"})
		return
	}
	defer os.Remove(tmpFile.Name())

	if _, err := io.Copy(tmpFile, src); err != nil {
		tmpFile.Close()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save uploaded file"})
		return
	}
	tmpFile.Close()

	// Read manifest from zip first to get theme ID
	zipReader, err := zip.OpenReader(tmpFile.Name())
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid zip archive"})
		return
	}

	var manifest Manifest
	var manifestFound bool
	for _, f := range zipReader.File {
		if f.Name == "manifest.json" {
			rc, err := f.Open()
			if err != nil {
				continue
			}
			data, err := io.ReadAll(rc)
			rc.Close()
			if err != nil {
				continue
			}
			if err := json.Unmarshal(data, &manifest); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid manifest.json: " + err.Error()})
				zipReader.Close()
				return
			}
			manifestFound = true
			break
		}
	}
	zipReader.Close()

	if !manifestFound {
		c.JSON(http.StatusBadRequest, gin.H{"error": "manifest.json not found in archive"})
		return
	}
	if manifest.ID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "manifest.id is required"})
		return
	}

	if !validThemeID(manifest.ID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "manifest.id must be alphanumeric"})
		return
	}
	if manifest.ID == "default" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "default is a reserved theme id"})
		return
	}

	// Extract to themes/{id}/
	destDir := filepath.Join(themesBaseDir, manifest.ID)
	if err := os.RemoveAll(destDir); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to clean existing theme"})
		return
	}
	if err := os.MkdirAll(destDir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create theme directory"})
		return
	}

	// Re-open zip for full extraction
	zipReader2, err := zip.OpenReader(tmpFile.Name())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to re-open archive"})
		return
	}
	defer zipReader2.Close()

	for _, f := range zipReader2.File {
		target := filepath.Join(destDir, f.Name)
		// Prevent zip slip
		if !strings.HasPrefix(filepath.Clean(target), filepath.Clean(destDir)+string(os.PathSeparator)) {
			continue
		}
		if f.FileInfo().IsDir() {
			os.MkdirAll(target, 0755)
			continue
		}
		os.MkdirAll(filepath.Dir(target), 0755)
		rc, err := f.Open()
		if err != nil {
			continue
		}
		out, err := os.Create(target)
		if err != nil {
			rc.Close()
			continue
		}
		io.Copy(out, rc)
		out.Close()
		rc.Close()
	}

	// Update site_settings with theme_options for this theme
	if len(manifest.Options) > 0 {
		optionsJSON, _ := json.Marshal(manifest.Options)
		e.db.SetSiteSetting("theme_options_"+manifest.ID, string(optionsJSON))
	}

	c.JSON(http.StatusOK, gin.H{"status": "installed", "manifest": manifest})
}

// Activate marks a theme as active (stores theme ID in site_settings)
func (e *Engine) Activate(c *gin.Context) {
	var req struct {
		ID string `json:"id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id is required"})
		return
	}

	if !validThemeID(req.ID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id must be alphanumeric"})
		return
	}
	if req.ID != "default" {
		themeDir, manifest, ok, err := e.installedThemeDir(req.ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to inspect theme"})
			return
		}
		if !ok {
			c.JSON(http.StatusNotFound, gin.H{"error": "theme not found"})
			return
		}
		if _, _, ok := themeUIPath(themeDir, manifest); !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "theme UI entrypoint not found"})
			return
		}
	}

	if err := e.db.SetSiteSetting("active_theme", req.ID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to activate theme"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "activated", "id": req.ID})
}

// GetThemeOptions returns stored option values for a theme
func (e *Engine) GetThemeOptions(themeID string, c *gin.Context) {
	if !validThemeID(themeID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id must be alphanumeric"})
		return
	}
	if themeID == "default" {
		c.JSON(http.StatusOK, gin.H{"options": e.defaultOptions()})
		return
	}

	value, err := e.db.GetSiteSetting("theme_options_" + themeID)
	if err != nil || value == "" {
		c.JSON(http.StatusOK, gin.H{"options": nil})
		return
	}
	var options []Option
	if err := json.Unmarshal([]byte(value), &options); err != nil {
		c.JSON(http.StatusOK, gin.H{"options": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"options": options})
}

// SaveThemeOptions saves option values
func (e *Engine) SaveThemeOptions(themeID string, c *gin.Context) {
	if !validThemeID(themeID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id must be alphanumeric"})
		return
	}
	var options []Option
	if err := c.ShouldBindJSON(&options); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if themeID == "default" {
		e.applyDefaultOptions(options)
		c.JSON(http.StatusOK, gin.H{"status": "saved"})
		return
	}
	data, _ := json.Marshal(options)
	if err := e.db.SetSiteSetting("theme_options_"+themeID, string(data)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save theme options"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "saved"})
}

// DeleteTheme removes a theme directory
func (e *Engine) DeleteTheme(c *gin.Context) {
	var req struct {
		ID   string `json:"id" binding:"required"`
		Name string `json:"name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id is required"})
		return
	}

	if !validThemeID(req.ID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id must be alphanumeric"})
		return
	}
	if req.ID == "default" || req.Name == "default" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "The default system theme cannot be deleted to ensure frontend stability."})
		return
	}

	// Don't delete active theme
	active, _ := e.db.GetSiteSetting("active_theme")
	if active == req.ID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cannot delete active theme"})
		return
	}

	dirs, err := e.deleteThemeDirs(req.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to inspect theme"})
		return
	}
	if len(dirs) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "theme not found"})
		return
	}
	for _, dir := range dirs {
		if err := os.RemoveAll(dir); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete theme"})
			return
		}
	}
	if err := e.db.DeleteSiteSetting("theme_options_" + req.ID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to clean theme options"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "deleted"})
}

// resolveThemeDir returns the ui/ directory for the active theme, falling back to "default"
func (e *Engine) resolveThemeDir() (string, string, string) {
	activeTheme := e.activeThemeID()
	if activeTheme != "default" {
		themeDir, manifest, ok, err := e.installedThemeDir(activeTheme)
		if err == nil && ok {
			if uiDir, entrypoint, ok := themeUIPath(themeDir, manifest); ok {
				return uiDir, activeTheme, entrypoint
			}
		}
	}
	return defaultPublicPageDir, "default", "index.html"
}

func themeConfigScript(themeID string) string {
	return fmt.Sprintf(`<script>(function(){
  var existing = window.YUMI_CONFIG || {};
  var queryToken = new URLSearchParams(location.search).get('token') || '';
  var configToken = existing.token || existing.publicToken || queryToken || '';
  window.YUMI_CONFIG = Object.assign({}, existing, {
    token: configToken,
    publicToken: existing.publicToken || existing.token || queryToken || '',
    apiBase: existing.apiBase || existing.publicApiBase || '/api/public',
    publicApiBase: existing.publicApiBase || existing.apiBase || '/api/public',
    wsBase: existing.wsBase || existing.serverUrl || ((location.protocol === 'https:' ? 'wss://' : 'ws://') + location.host + '/ws/public'),
    serverUrl: existing.serverUrl || existing.wsBase || ((location.protocol === 'https:' ? 'wss://' : 'ws://') + location.host + '/ws/public'),
    apiUrl: existing.apiUrl || ('/api/public/status' + (configToken ? '?token=' + encodeURIComponent(configToken) : '')),
    backendUrl: existing.backendUrl || '',
    assetBase: '/themes/static',
    themeAssetBase: '/themes/assets/%s',
    themeUiUrl: '/themes/ui',
    activeTheme: '%s',
    themeApiVersion: '%s',
    sdk: '/themes/sdk.js'
  });
})();</script>`, themeID, themeID, ThemeAPIVersion)
}

const themeSDKScript = `(function () {
  function readConfig() {
    var config = window.YUMI_CONFIG || {};
    var token = config.token || config.publicToken || new URLSearchParams(window.location.search).get('token') || '';
    var apiBase = config.apiBase || config.publicApiBase || '/api/public';
    var wsBase = config.wsBase || config.serverUrl || ((window.location.protocol === 'https:' ? 'wss://' : 'ws://') + window.location.host + '/ws/public');
    return {
      token: token,
      publicToken: config.publicToken || token,
      apiBase: apiBase,
      publicApiBase: config.publicApiBase || apiBase,
      wsBase: wsBase,
      serverUrl: config.serverUrl || wsBase,
      assetBase: config.assetBase || '/themes/static',
      themeAssetBase: config.themeAssetBase || '',
      activeTheme: config.activeTheme || '',
      themeApiVersion: config.themeApiVersion || '` + ThemeAPIVersion + `',
      sdk: config.sdk || '/themes/sdk.js'
    };
  }

  function withToken(path, token) {
    var joiner = path.indexOf('?') === -1 ? '?' : '&';
    return path + joiner + 'token=' + encodeURIComponent(token);
  }

  function createClient(config) {
    config = Object.assign(readConfig(), config || {});

    async function request(path, init) {
      var res = await fetch(config.apiBase + withToken(path, config.token), Object.assign({ cache: 'no-store' }, init || {}));
      if (!res.ok) throw new Error('HTTP ' + res.status + ': ' + res.statusText);
      return res.json();
    }

    async function requestText(path, init) {
      var res = await fetch(config.apiBase + withToken(path, config.token), Object.assign({ cache: 'no-store' }, init || {}));
      if (!res.ok) throw new Error('HTTP ' + res.status + ': ' + res.statusText);
      return res.text();
    }

    return {
      config: config,
      request: request,
      requestText: requestText,
      getBootstrap: function () { return request('/bootstrap'); },
      getTheme: function () { return request('/theme'); },
      getThemeCSS: function () { return requestText('/theme.css'); },
      getThemeSchema: function () { return request('/theme/schema'); },
      getCapabilities: function () { return request('/capabilities'); },
      getOpenAPI: function () { return request('/openapi.json'); },
      getSummary: function () { return request('/summary'); },
      getStatus: function () { return request('/status'); },
      getSettings: function () { return request('/site-settings'); },
      getNodes: function (params) {
        var search = new URLSearchParams(params || {});
        var suffix = search.toString() ? '?' + search.toString() : '';
        return request('/nodes' + suffix);
      },
      getNode: function (agentId) { return request('/nodes/' + encodeURIComponent(agentId)); },
      getNodeMetrics: function (agentId, params) {
        var search = new URLSearchParams(params || {});
        var suffix = search.toString() ? '?' + search.toString() : '';
        return request('/nodes/' + encodeURIComponent(agentId) + '/metrics' + suffix);
      },
      getGroups: function () { return request('/groups'); },
      getTags: function () { return request('/tags'); },
      getGeo: function () { return request('/geo'); },
      getTimeline: function (params) {
        var search = new URLSearchParams(params || {});
        var suffix = search.toString() ? '?' + search.toString() : '';
        return request('/timeline' + suffix);
      },
      getCompat: function (format) { return request('/compat/' + encodeURIComponent(format)); },
      getPrometheus: function () { return requestText('/prometheus'); },
      getPingTargets: function () { return request('/ping/targets'); },
      getNodePingStatus: function (agentId) { return request('/ping/node?agent_id=' + encodeURIComponent(agentId)); },
      getPingChart: function (params) {
        params = params || {};
        var search = new URLSearchParams();
        if (params.target_id != null) search.set('target_id', params.target_id);
        if (params.agent_id != null) search.set('agent_id', params.agent_id);
        if (params.minutes != null) search.set('minutes', params.minutes);
        if (params.limit != null) search.set('limit', params.limit);
        return request('/ping/chart?' + search.toString());
      },
      optionValues: function (themeResponse) {
        if (themeResponse && themeResponse.option_values) return themeResponse.option_values;
        var options = themeResponse && (themeResponse.options || (themeResponse.theme && themeResponse.theme.options)) || [];
        return options.reduce(function (acc, option) {
          acc[option.key] = option.value !== undefined && option.value !== null ? option.value : option.default;
          return acc;
        }, {});
      },
      asset: function (path) {
        return config.assetBase.replace(/\/$/, '') + '/' + String(path || '').replace(/^\//, '');
      },
      themeAsset: function (path) {
        return config.themeAssetBase.replace(/\/$/, '') + '/' + String(path || '').replace(/^\//, '');
      },
      connect: function (handlers) {
        handlers = handlers || {};
        var socket = new WebSocket(config.wsBase + '?token=' + encodeURIComponent(config.token));
        socket.onopen = function (event) { if (handlers.open) handlers.open(event); };
        socket.onerror = function (event) { if (handlers.error) handlers.error(event); };
        socket.onclose = function (event) { if (handlers.close) handlers.close(event); };
        socket.onmessage = function (event) {
          var message = JSON.parse(event.data);
          if (handlers.message) handlers.message(message);
          if ((message.type === 'status_update' || message.type === 'full_update') && handlers.status) {
            handlers.status(message.payload && message.payload.agents || [], message);
          }
        };
        return socket;
      }
    };
  }

  window.YumiTheme = {
    version: '` + ThemeAPIVersion + `',
    readConfig: readConfig,
    createClient: createClient,
    client: createClient()
  };
})();`

func (e *Engine) ServeThemeSDK(c *gin.Context) {
	c.Header("Content-Type", "application/javascript; charset=utf-8")
	c.String(http.StatusOK, themeSDKScript)
}

// ServeThemeUI serves the active theme's index.html with fallback
func (e *Engine) ServeThemeUI(c *gin.Context) {
	uiDir, themeID, entrypoint := e.resolveThemeDir()
	indexPath := filepath.Join(uiDir, entrypoint)

	content, err := os.ReadFile(indexPath)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}

	htmlContent := string(content)

	pageTitle, _ := e.db.GetSiteSetting("page_title")
	if pageTitle != "" {
		escapedTitle := html.EscapeString(pageTitle)
		if strings.Contains(htmlContent, "<!-- YUMI_TITLE -->") {
			htmlContent = strings.Replace(htmlContent, "<!-- YUMI_TITLE -->", escapedTitle, 1)
		} else {
			htmlContent = strings.Replace(htmlContent, "<title>", "<title>"+escapedTitle+" - ", 1)
		}
	}
	configScript := themeConfigScript(themeID)
	if strings.Contains(htmlContent, "<!-- YUMI_CONFIG -->") {
		htmlContent = strings.Replace(htmlContent, "<!-- YUMI_CONFIG -->", configScript, 1)
	} else if strings.Contains(htmlContent, "<script src=\"/yumi.config.js\"></script>") {
		htmlContent = strings.Replace(htmlContent, "<script src=\"/yumi.config.js\"></script>", "<script src=\"/yumi.config.js\"></script>"+configScript, 1)
	} else if strings.Contains(strings.ToLower(htmlContent), "</head>") {
		headClose := strings.LastIndex(strings.ToLower(htmlContent), "</head>")
		htmlContent = htmlContent[:headClose] + configScript + htmlContent[headClose:]
	} else {
		htmlContent = configScript + htmlContent
	}
	if themeID == "default" {
		htmlContent = strings.ReplaceAll(htmlContent, `src="/assets/`, `src="/themes/static/assets/`)
		htmlContent = strings.ReplaceAll(htmlContent, `href="/assets/`, `href="/themes/static/assets/`)
	}

	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(http.StatusOK, htmlContent)
}

func serveThemeFile(c *gin.Context, uiDir string, filePath string) {
	target := filepath.Clean(filepath.Join(uiDir, filePath))
	if !strings.HasPrefix(target, filepath.Clean(uiDir)+string(os.PathSeparator)) {
		c.Status(http.StatusForbidden)
		return
	}
	c.File(target)
}

// ServeThemeStatic serves static files from active theme with fallback
func (e *Engine) ServeThemeStatic(c *gin.Context) {
	uiDir, themeID, _ := e.resolveThemeDir()
	if themeID == "default" {
		serveThemeFile(c, defaultPublicPageDir, c.Param("filepath"))
		return
	}
	serveThemeFile(c, uiDir, c.Param("filepath"))
}

// ServeThemeAsset serves static files from a specific installed theme.
func (e *Engine) ServeThemeAsset(c *gin.Context) {
	themeID := c.Param("id")
	if !validThemeID(themeID) {
		c.Status(http.StatusBadRequest)
		return
	}
	themeDir, _, ok, err := e.installedThemeDir(themeID)
	if err != nil {
		c.Status(http.StatusInternalServerError)
		return
	}
	if !ok {
		c.Status(http.StatusNotFound)
		return
	}
	serveThemeFile(c, filepath.Join(themeDir, "ui"), c.Param("filepath"))
}
