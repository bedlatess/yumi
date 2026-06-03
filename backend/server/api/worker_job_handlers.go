package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yumi/server/scheduler"
)

func timeNow() time.Time { return time.Now() }

// scheduler is set by main via Handler.SetScheduler. The api package keeps
// it as an interface so test/mock implementations don't need a real DB.
type SchedulerInterface interface {
	RunNow(jobID int64) error
}

func (h *Handler) SetScheduler(s SchedulerInterface) {
	h.scheduler = s
}

func (h *Handler) ListWorkerJobs(c *gin.Context) {
	jobs, err := h.db.ListWorkerJobs()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list jobs"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"jobs": jobs})
}

func (h *Handler) GetWorkerJob(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	job, err := h.db.GetWorkerJob(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "job not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"job": job})
}

func (h *Handler) CreateWorkerJob(c *gin.Context) {
	var req struct {
		Name     string `json:"name" binding:"required"`
		Schedule string `json:"schedule" binding:"required"`
		Script   string `json:"script" binding:"required"`
		TokenID  int64  `json:"token_id"`
		Enabled  *bool  `json:"enabled"`
		Timeout  int    `json:"timeout"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if _, err := scheduler.Parse(req.Schedule); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid schedule: " + err.Error()})
		return
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	job, err := h.db.CreateWorkerJob(req.Name, req.Schedule, req.Script, req.TokenID, enabled, req.Timeout)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create job"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"job": job})
}

func (h *Handler) UpdateWorkerJob(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req struct {
		Name     string `json:"name" binding:"required"`
		Schedule string `json:"schedule" binding:"required"`
		Script   string `json:"script" binding:"required"`
		Enabled  *bool  `json:"enabled"`
		Timeout  int    `json:"timeout"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if _, err := scheduler.Parse(req.Schedule); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid schedule: " + err.Error()})
		return
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	job, err := h.db.UpdateWorkerJob(id, req.Name, req.Schedule, req.Script, enabled, req.Timeout)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "job not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"job": job})
}

func (h *Handler) DeleteWorkerJob(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.db.DeleteWorkerJob(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func (h *Handler) PauseWorkerJob(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.db.SetWorkerJobEnabled(id, false); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to pause"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "paused"})
}

func (h *Handler) ResumeWorkerJob(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.db.SetWorkerJobEnabled(id, true); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to resume"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "resumed"})
}

func (h *Handler) RunWorkerJobNow(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if h.scheduler == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "scheduler not running"})
		return
	}
	if err := h.scheduler.RunNow(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "queued"})
}

func (h *Handler) ListWorkerJobRuns(c *gin.Context) {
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
	runs, err := h.db.ListWorkerJobRuns(id, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list runs"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"runs": runs})
}

// PreviewWorkerSchedule lets the dashboard validate a schedule string and
// see the next 5 firings before the user creates the job.
func (h *Handler) PreviewWorkerSchedule(c *gin.Context) {
	expr := c.Query("expr")
	if expr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "expr query parameter required"})
		return
	}
	sch, err := scheduler.Parse(expr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	out := make([]string, 0, 5)
	t := timeNow()
	for i := 0; i < 5; i++ {
		t = sch.Next(t)
		if t.IsZero() {
			break
		}
		out = append(out, t.Format("2006-01-02T15:04:05Z07:00"))
	}
	c.JSON(http.StatusOK, gin.H{"expr": expr, "next": out})
}
