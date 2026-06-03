package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/yumi/server/auth"
	"github.com/yumi/server/db"
	"github.com/yumi/server/middleware"
	pingsvc "github.com/yumi/server/ping"
	"github.com/yumi/server/theme"
	"github.com/yumi/server/webhook"
	ws2 "github.com/yumi/server/ws"
)

func SetupRoutes(r *gin.Engine, database *db.DB, authSvc *auth.Service, hub *ws2.Hub, pingSvc *pingsvc.Service, themeEngine *theme.Engine, publisher *webhook.Publisher, allowOrigins, githubClientID, githubClientSecret, googleClientID, googleClientSecret, oauthRedirectBase string) *Handler {
	h := NewHandler(database, authSvc, hub, pingSvc, publisher, githubClientID, githubClientSecret, googleClientID, googleClientSecret, oauthRedirectBase)

	r.Use(middleware.CORSMiddleware(allowOrigins))
	r.StaticFS("/agent", http.Dir("/opt/yumi/frontend/public-page/agent"))

	api := r.Group("/api")

	// Public routes (no auth)
	api.GET("/server/info", h.ServerInfo)
	api.POST("/auth/register", h.Register)
	api.POST("/auth/login", h.Login)
	api.GET("/auth/oauth/github", h.GitHubOAuthURL)
	api.GET("/auth/oauth/github/callback", h.GitHubOAuthCallback)
	api.GET("/auth/oauth/google", h.GoogleOAuthURL)
	api.GET("/auth/oauth/google/callback", h.GoogleOAuthCallback)
	api.POST("/telegram/webhook/:id", h.TelegramWebhook)

	// Public worker triggers (HTTP-in). The trigger row carries the owning
	// token so executions still run inside a tenant KV namespace; callers
	// only need the slug, optionally signed via X-Yumi-Signature.
	triggerGroup := api.Group("/triggers")
	triggerGroup.Use(middleware.RateLimitByToken(120, 30)) // anonymous IP bucket
	triggerGroup.Any("/:slug", h.ExecuteWorkerTrigger)

	// Worker SDK typings. Public so editors fetching .d.ts directly work.
	api.GET("/worker/yumi.d.ts", h.ServeWorkerTypings)

	// Public status routes (restricted token + per-token rate limit)
	pub := api.Group("/public")
	pub.Use(middleware.APITokenAuth(authSvc, "restricted"))
	pub.Use(middleware.RateLimitByToken(600, 120))
	{
		pub.GET("/status", h.PublicStatus)
		pub.GET("/site-settings", h.PublicSiteSettings)
		pub.GET("/theme", themeEngine.PublicTheme)
		pub.GET("/theme.css", themeEngine.PublicThemeCSS)
		pub.GET("/theme/schema", themeEngine.PublicThemeSchema)
		pub.GET("/capabilities", themeEngine.PublicCapabilities)
		pub.GET("/openapi.json", themeEngine.PublicOpenAPI)
		pub.GET("/bootstrap", themeEngine.PublicBootstrap)
		pub.GET("/summary", themeEngine.PublicSummary)
		pub.GET("/nodes", themeEngine.PublicNodes)
		pub.GET("/nodes/:id", themeEngine.PublicNode)
		pub.GET("/nodes/:id/metrics", themeEngine.PublicNodeMetrics)
		pub.GET("/groups", themeEngine.PublicGroups)
		pub.GET("/tags", themeEngine.PublicTags)
		pub.GET("/geo", themeEngine.PublicGeo)
		pub.GET("/timeline", themeEngine.PublicTimeline)
		pub.GET("/compat/:format", themeEngine.PublicCompat)
		pub.GET("/prometheus", themeEngine.PublicPrometheus)
		pub.GET("/ping", h.PublicPingCheck)
		pub.GET("/ping/targets", h.PublicListPingTargets)
		pub.GET("/ping/node", h.PublicNodePingStatus)
		pub.GET("/ping/chart", h.PublicPingChart)
	}

	// Protected routes (JWT)
	protected := api.Group("")
	protected.Use(middleware.JWTAuth(authSvc))
	{
		protected.POST("/auth/change-password", h.ChangePassword)

		protected.GET("/agents", h.ListAgents)
		protected.GET("/agents/groups", h.ListAgentGroups)
		protected.GET("/agents/:id", h.GetAgent)
		protected.PATCH("/agents/:id", h.UpdateAgent)
		protected.DELETE("/agents/:id", h.DeleteAgent)
		protected.GET("/agents/:id/metrics/latest", h.GetLatestMetrics)
		protected.GET("/agents/:id/metrics/history", h.GetMetricsHistory)

		protected.POST("/tokens", h.CreateToken)
		protected.GET("/tokens", h.ListTokens)
		protected.GET("/tokens/capabilities", h.ListTokenCapabilities)
		protected.DELETE("/tokens/:id", h.DeleteToken)

		protected.GET("/users", h.ListUsers)
		protected.POST("/users", h.CreateUser)
		protected.DELETE("/users/:id", h.DeleteUser)

		protected.GET("/site-settings", h.GetSiteSettings)
		protected.PUT("/site-settings", h.UpdateSiteSettings)

		protected.GET("/oauth-admins", h.ListOAuthAdmins)
		protected.POST("/oauth-admins", h.AddOAuthAdmin)
		protected.DELETE("/oauth-admins/:id", h.RemoveOAuthAdmin)

		protected.GET("/stats", h.SystemStats)

		// Webhooks (third-party event subscriptions). Admin-only via JWT.
		protected.GET("/webhooks", h.ListWebhooks)
		protected.POST("/webhooks", h.CreateWebhook)
		protected.PATCH("/webhooks/:id", h.UpdateWebhook)
		protected.DELETE("/webhooks/:id", h.DeleteWebhook)
		protected.GET("/webhooks/:id/deliveries", h.ListWebhookDeliveries)
		protected.POST("/webhooks/:id/test", h.TestWebhook)

		// Worker jobs: cron'd JS scripts in tenant-scoped sandboxes.
		protected.GET("/worker/jobs", h.ListWorkerJobs)
		protected.POST("/worker/jobs", h.CreateWorkerJob)
		protected.GET("/worker/jobs/:id", h.GetWorkerJob)
		protected.PATCH("/worker/jobs/:id", h.UpdateWorkerJob)
		protected.DELETE("/worker/jobs/:id", h.DeleteWorkerJob)
		protected.POST("/worker/jobs/:id/pause", h.PauseWorkerJob)
		protected.POST("/worker/jobs/:id/resume", h.ResumeWorkerJob)
		protected.POST("/worker/jobs/:id/run", h.RunWorkerJobNow)
		protected.GET("/worker/jobs/:id/runs", h.ListWorkerJobRuns)
		protected.GET("/worker/schedule/preview", h.PreviewWorkerSchedule)

		// HTTP-triggered workers (webhook-in). Slugs are the public URL
		// component; secrets when issued sign the request body.
		protected.GET("/worker/triggers", h.ListWorkerTriggers)
		protected.POST("/worker/triggers", h.CreateWorkerTrigger)
		protected.PATCH("/worker/triggers/:id", h.UpdateWorkerTrigger)
		protected.DELETE("/worker/triggers/:id", h.DeleteWorkerTrigger)
		protected.POST("/worker/triggers/:id/secret", h.RotateWorkerTriggerSecret)
		protected.GET("/worker/triggers/:id/calls", h.ListWorkerTriggerCalls)

		protected.GET("/telegram/bots", h.ListTelegramBots)
		protected.POST("/telegram/bots", h.CreateTelegramBot)
		protected.PATCH("/telegram/bots/:id", h.UpdateTelegramBot)
		protected.DELETE("/telegram/bots/:id", h.DeleteTelegramBot)
		protected.POST("/telegram/bots/:id/test", h.TestTelegramBot)
		protected.GET("/telegram/bots/:id/commands", h.ListTelegramBotCommands)
		protected.POST("/telegram/bots/:id/commands", h.CreateTelegramBotCommand)
		protected.POST("/telegram/bots/:id/commands/sync", h.SyncTelegramBotCommands)
		protected.PATCH("/telegram/bots/:id/commands/:command_id", h.UpdateTelegramBotCommand)
		protected.DELETE("/telegram/bots/:id/commands/:command_id", h.DeleteTelegramBotCommand)
		protected.POST("/telegram/bots/:id/setup", h.SetupTelegramBot)
		protected.POST("/telegram/bots/:id/webhook", h.SetTelegramWebhook)
		protected.GET("/telegram/monitor", h.TelegramMonitor)
		protected.GET("/telegram/alerts", h.TelegramAlerts)

		protected.GET("/ping/targets", h.ListPingTargets)
		protected.POST("/ping/targets", h.CreatePingTarget)
		protected.PATCH("/ping/targets/:id", h.UpdatePingTarget)
		protected.DELETE("/ping/targets/:id", h.DeletePingTarget)
		protected.GET("/ping/targets/:id/results", h.GetPingResults)
		protected.POST("/ping/targets/:id/check", h.CheckPingTarget)
		protected.GET("/ping/targets/:id/chart", h.GetPingChartData)

		protected.POST("/ping/targets/:id/sources", h.CreatePingSource)
		protected.DELETE("/ping/sources/:sid", h.DeletePingSource)

		// Theme engine
		protected.GET("/themes", func(c *gin.Context) {
			themes, err := themeEngine.ListInstalled()
			if err != nil {
				c.JSON(500, gin.H{"error": err.Error()})
				return
			}
			c.JSON(200, gin.H{"themes": themes})
		})
		protected.POST("/themes/install", themeEngine.Install)
		protected.POST("/themes/activate", themeEngine.Activate)
		protected.DELETE("/themes", themeEngine.DeleteTheme)
		protected.GET("/themes/:id/options", func(c *gin.Context) {
			themeEngine.GetThemeOptions(c.Param("id"), c)
		})
		protected.POST("/themes/:id/options", func(c *gin.Context) {
			themeEngine.SaveThemeOptions(c.Param("id"), c)
		})
	}

	r.GET("/ws/agent", h.WSAgent)
	r.GET("/ws/public", h.WSPublic)

	rpcGroup := r.Group("/api/v1/rpc")
	rpcGroup.Use(h.RequireJSONRPCToken())
	rpcGroup.Use(middleware.RateLimitByToken(300, 60))
	rpcGroup.POST("/", h.HandleJSONRPCFallback)
	rpcGroup.GET("/methods", h.RPCMethods)

	r.NoRoute(h.RequireJSONRPCToken(), middleware.RateLimitByToken(300, 60), h.HandleJSONRPCFallback)

	return h
}
