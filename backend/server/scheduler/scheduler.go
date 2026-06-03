package scheduler

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/yumi/server/db"
	"github.com/yumi/server/model"
)

// Runner is the script executor injected by main.go. It runs the script
// in the supplied owner-token's KV namespace and returns the script's
// final value plus its captured console output (or an error). Implemented
// by api.RunJSWorkerWithLogs via a thin closure to avoid an import cycle
// (scheduler must not import api).
type Runner func(script string, owner *model.Token, timeoutOverride time.Duration) (interface{}, string, error)

// Scheduler polls the worker_jobs table once per minute and runs whatever
// is due. Concurrency is capped via a semaphore so a misconfigured cron
// (or a thundering herd on `@every 30s`) can't exhaust the goroutine pool.
type Scheduler struct {
	db          *db.DB
	run         Runner
	concurrency chan struct{}
	stopCh      chan struct{}
	stopOnce    sync.Once
	wg          sync.WaitGroup
	instanceID  string // distinguishes scheduler instances under HA
}

const (
	defaultConcurrency = 8
	tickInterval       = 30 * time.Second
	leaseTTL           = 5 * time.Minute // worst-case run; reaped on expiry
)

func New(database *db.DB, runner Runner) *Scheduler {
	return &Scheduler{
		db:          database,
		run:         runner,
		concurrency: make(chan struct{}, defaultConcurrency),
		stopCh:      make(chan struct{}),
		instanceID:  generateInstanceID(),
	}
}

func generateInstanceID() string {
	host, err := os.Hostname()
	if err != nil || host == "" {
		host = "yumi"
	}
	return fmt.Sprintf("%s-%d", host, os.Getpid())
}

// Start launches the polling loop in a goroutine.
func (s *Scheduler) Start() {
	s.wg.Add(1)
	go s.loop()
}

// Stop signals the loop to exit and waits for in-flight runs to finish.
func (s *Scheduler) Stop() {
	s.stopOnce.Do(func() { close(s.stopCh) })
	s.wg.Wait()
}

func (s *Scheduler) loop() {
	defer s.wg.Done()

	// Backfill next_run_at for any jobs missing it (e.g. just-created rows).
	s.tick()

	t := time.NewTicker(tickInterval)
	defer t.Stop()
	for {
		select {
		case <-s.stopCh:
			return
		case <-t.C:
			s.tick()
		}
	}
}

func (s *Scheduler) tick() {
	now := time.Now()
	jobs, err := s.db.ListDueWorkerJobs(now)
	if err != nil {
		log.Printf("[scheduler] list due: %v", err)
		return
	}
	for i := range jobs {
		job := jobs[i]
		// Skip running again if we can't acquire a slot — try next tick.
		select {
		case s.concurrency <- struct{}{}:
		default:
			// Schedule pressure too high right now; the loop will retry.
			continue
		}
		// HA lease: under multi-instance deployments, only one scheduler
		// gets to run any given job. The lease TTL bounds how long a
		// crashed holder can block re-execution.
		got, err := s.db.AcquireWorkerJobLease(job.ID, s.instanceID, leaseTTL)
		if err != nil {
			log.Printf("[scheduler] lease error job=%d: %v", job.ID, err)
			<-s.concurrency
			continue
		}
		if !got {
			<-s.concurrency
			continue
		}
		go func(j model.WorkerJob) {
			defer func() { <-s.concurrency }()
			defer s.db.ReleaseWorkerJobLease(j.ID, s.instanceID)
			s.runOne(j)
		}(job)
	}
}

// RunNow executes a job immediately and stores the result. Used by the
// "run once" admin button in addition to scheduled firings. The lease is
// taken only briefly so an HA peer doesn't race the manual run.
func (s *Scheduler) RunNow(jobID int64) error {
	job, err := s.db.GetWorkerJob(jobID)
	if err != nil {
		return err
	}
	got, err := s.db.AcquireWorkerJobLease(jobID, s.instanceID, leaseTTL)
	if err != nil {
		return err
	}
	if !got {
		return fmt.Errorf("job is currently running on another instance")
	}
	defer s.db.ReleaseWorkerJobLease(jobID, s.instanceID)
	s.runOne(*job)
	return nil
}

func (s *Scheduler) runOne(job model.WorkerJob) {
	sched, parseErr := Parse(job.Schedule)

	// Compute the next firing first so a long-running script doesn't delay
	// the next slot. We refresh after the run completes too (in case the
	// job was edited to a new schedule mid-run).
	now := time.Now()
	next := time.Time{}
	if parseErr == nil && sched != nil {
		next = sched.Next(now)
	}

	if parseErr != nil {
		errMsg := "schedule parse error: " + parseErr.Error()
		_ = s.db.MarkWorkerJobRan(job.ID, now, "error", errMsg, now.Add(time.Hour))
		_ = s.db.InsertWorkerJobRun(&model.WorkerJobRun{
			JobID:     job.ID,
			StartedAt: now,
			Status:    "error",
			Error:     errMsg,
		})
		return
	}

	// Token lookup — a job runs in its owner's KV namespace if known. A
	// missing token row is non-fatal: we run unscoped (legacy global KV).
	var owner *model.Token
	if job.TokenID > 0 {
		if t, err := s.db.GetTokenByID(job.TokenID); err == nil {
			owner = t
		}
	}

	timeout := time.Duration(job.Timeout) * time.Second
	if timeout <= 0 {
		timeout = 0 // signal to runner: use site default
	}

	startedAt := time.Now()
	result, logs, runErr := s.runWithRecover(job.Script, owner, timeout)
	durationMs := time.Since(startedAt).Milliseconds()

	status := "ok"
	errMsg := ""
	if runErr != nil {
		status = "error"
		errMsg = runErr.Error()
		// Distinguish timeout for observability.
		if isTimeout(runErr) {
			status = "timeout"
		}
	}

	resultJSON := ""
	if result != nil {
		if buf, err := json.Marshal(result); err == nil {
			// Cap stored result at 16KB so a chatty job can't blow up DB.
			if len(buf) > 16384 {
				buf = append(buf[:16384], []byte(`..."truncated"`)...)
			}
			resultJSON = string(buf)
		}
	}

	_ = s.db.InsertWorkerJobRun(&model.WorkerJobRun{
		JobID:      job.ID,
		StartedAt:  startedAt,
		DurationMs: durationMs,
		Status:     status,
		Error:      errMsg,
		ResultJSON: resultJSON,
		Logs:       logs,
	})

	// Refresh schedule from DB in case it was edited mid-run.
	if fresh, err := s.db.GetWorkerJob(job.ID); err == nil {
		if sch, perr := Parse(fresh.Schedule); perr == nil && sch != nil {
			next = sch.Next(time.Now())
		}
	}
	if next.IsZero() {
		next = time.Now().Add(time.Hour) // back off broken job
	}
	_ = s.db.MarkWorkerJobRan(job.ID, startedAt, status, errMsg, next)
}

func (s *Scheduler) runWithRecover(script string, owner *model.Token, timeout time.Duration) (result interface{}, logs string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = errString("worker panic: " + sprint(r))
		}
	}()
	// Suspense to allow Stop() to interrupt long jobs cleanly.
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		select {
		case <-s.stopCh:
			cancel()
		case <-ctx.Done():
		}
	}()
	defer cancel()
	return s.run(script, owner, timeout)
}

type errString string

func (e errString) Error() string { return string(e) }

func sprint(v interface{}) string {
	switch x := v.(type) {
	case string:
		return x
	case error:
		return x.Error()
	default:
		return ""
	}
}

func isTimeout(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	for _, needle := range []string{"timeout", "deadline", "interrupted"} {
		if contains(msg, needle) {
			return true
		}
	}
	return false
}

func contains(haystack, needle string) bool {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return true
		}
	}
	return false
}
