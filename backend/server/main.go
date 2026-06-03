package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yumi/server/api"
	"github.com/yumi/server/auth"
	"github.com/yumi/server/config"
	"github.com/yumi/server/db"
	"github.com/yumi/server/model"
	"github.com/yumi/server/ping"
	"github.com/yumi/server/scheduler"
	"github.com/yumi/server/theme"
	"github.com/yumi/server/webhook"
	"github.com/yumi/server/ws"
)

func main() {
	cfg := config.Load()

	// Database
	database, err := db.New(cfg.DatabasePath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer database.Close()

	// Auth service
	authSvc := auth.NewService(database, cfg.JWTSecret)

	// Webhook publisher (started before hub/ping so they can wire it in).
	publisher := webhook.NewPublisher(database)
	defer publisher.Stop()

	// WebSocket hub
	hub := ws.NewHub(database)
	hub.SetEmitter(publisher)

	// Ping service
	pingSvc := ping.NewService(database)
	pingSvc.SetEmitter(publisher)

	// Theme engine
	themeEngine := theme.NewEngine(database)

	go func() {
		statusTicker := time.NewTicker(1 * time.Minute)
		cleanupTicker := time.NewTicker(1 * time.Hour)
		defer statusTicker.Stop()
		defer cleanupTicker.Stop()
		for {
			select {
			case <-statusTicker.C:
				stale, _ := database.MarkAgentsOfflineAndReport()
				for _, a := range stale {
					publisher.Publish("agent.offline", map[string]any{
						"agent_id": a.ID,
						"hostname": a.Hostname,
						"reason":   "heartbeat_timeout",
					})
				}
				hub.BroadcastPublicStatus()
			case <-cleanupTicker.C:
				database.CleanOldMetrics(72)
				database.CleanOldPingResults(72)
				database.CleanOldWebhookDeliveries(168) // 7 days
				database.CleanOldWorkerJobRuns(168)     // 7 days
				database.CleanOldWorkerTriggerCalls(168) // 7 days
			}
		}
	}()

	// Distributed ping: keep online agents synced with the current target set.
	go func() {
		hub.BroadcastPingTargets()
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			hub.BroadcastPingTargets()
		}
	}()

	// Create default admin if no users exist
	ensureDefaultAdmin(authSvc)

	// Setup Gin
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	// Theme-based SPA serving: active theme ui/ overrides default public-page
	r.GET("/themes/sdk.js", themeEngine.ServeThemeSDK)
	r.GET("/themes/static/*filepath", themeEngine.ServeThemeStatic)
	r.GET("/themes/assets/:id/*filepath", themeEngine.ServeThemeAsset)
	r.GET("/themes/ui", themeEngine.ServeThemeUI)

	// Setup routes
	h := api.SetupRoutes(r, database, authSvc, hub, pingSvc, themeEngine, publisher, cfg.AllowOrigins, cfg.GitHubClientID, cfg.GitHubClientSecret, cfg.GoogleClientID, cfg.GoogleClientSecret, cfg.OAuthRedirectBase)

	// Worker scheduler: runs cron'd JS jobs in their owning token's KV
	// namespace. Runner is a closure so the scheduler package stays free
	// of api / goja imports.
	runner := func(script string, owner *model.Token, override time.Duration) (interface{}, string, error) {
		limits := api.WorkerLimitsFromDB(database)
		if override > 0 {
			limits.Timeout = override
		}
		return api.RunJSWorkerWithLogs(script, database, owner, limits, nil)
	}
	sched := scheduler.New(database, runner)
	sched.Start()
	defer sched.Stop()
	h.SetScheduler(sched)

	// Graceful shutdown
	go func() {
		addr := fmt.Sprintf(":%d", cfg.Port)
		log.Printf("Yumi Server starting on %s", addr)
		if err := r.Run(addr); err != nil {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")
}

func ensureDefaultAdmin(authSvc *auth.Service) {
	_, err := authSvc.Login("admin", "admin123")
	if err != nil {
		if _, err := authSvc.Register("admin", "admin123"); err != nil {
			log.Printf("Failed to create default admin: %v", err)
		} else {
			log.Println("Created default admin user (admin/admin123) - CHANGE IMMEDIATELY")
		}
	}
}
