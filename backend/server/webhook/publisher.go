// Package webhook delivers Yumi events to third-party HTTP endpoints with
// HMAC-SHA256 signing and bounded retry/back-off. It runs an in-process
// worker pool; the publisher buffers events so emit sites (DB inserts,
// websocket close handlers) never block on outbound IO.
package webhook

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/yumi/server/db"
	"github.com/yumi/server/model"
)

// Event describes an outbound webhook event.
type Event struct {
	ID        string         `json:"id"`         // unique per event, used as Idempotency-Key
	Type      string         `json:"type"`       // e.g. "agent.offline"
	OccuredAt time.Time      `json:"occured_at"` // event time
	Data      map[string]any `json:"data"`       // event payload
}

// Publisher fans events out to all matching subscriptions.
//
// Single instance per server, started during boot. Send via Publish; events
// are queued in a bounded channel, so excessive event rates drop oldest
// events instead of blocking core code paths.
type Publisher struct {
	db       *db.DB
	queue    chan Event
	client   *http.Client
	wg       sync.WaitGroup
	stopped  chan struct{}
	stopOnce sync.Once
}

const (
	queueSize       = 1024
	workerCount     = 4
	deliveryTimeout = 10 * time.Second
	maxAttempts     = 3
)

// NewPublisher constructs a Publisher and immediately starts its workers.
func NewPublisher(database *db.DB) *Publisher {
	p := &Publisher{
		db:      database,
		queue:   make(chan Event, queueSize),
		client:  &http.Client{Timeout: deliveryTimeout},
		stopped: make(chan struct{}),
	}
	for i := 0; i < workerCount; i++ {
		p.wg.Add(1)
		go p.worker()
	}
	return p
}

// Publish enqueues an event. Non-blocking; if the queue is full, the event
// is dropped and a warning is logged. Callers may emit at any rate.
func (p *Publisher) Publish(eventType string, data map[string]any) {
	if p == nil {
		return
	}
	ev := Event{
		ID:        randomEventID(),
		Type:      eventType,
		OccuredAt: time.Now().UTC(),
		Data:      data,
	}
	select {
	case p.queue <- ev:
	default:
		log.Printf("[webhook] publish queue full, dropping event type=%s", eventType)
	}
}

// Stop drains the queue and waits for workers to exit.
func (p *Publisher) Stop() {
	if p == nil {
		return
	}
	p.stopOnce.Do(func() {
		close(p.stopped)
		close(p.queue)
	})
	p.wg.Wait()
}

func (p *Publisher) worker() {
	defer p.wg.Done()
	for ev := range p.queue {
		p.dispatch(ev)
	}
}

func (p *Publisher) dispatch(ev Event) {
	subs, err := p.db.ListEnabledWebhooksForEvent(ev.Type)
	if err != nil {
		log.Printf("[webhook] list subscriptions: %v", err)
		return
	}
	if len(subs) == 0 {
		return
	}
	body, err := json.Marshal(ev)
	if err != nil {
		return
	}
	for i := range subs {
		sub := subs[i]
		go p.deliver(sub, ev, body)
	}
}

func (p *Publisher) deliver(sub model.WebhookSubscription, ev Event, body []byte) {
	var lastStatus int
	var lastErr string
	attempts := 0

	signature := signBody(sub.Secret, body)

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		attempts = attempt
		select {
		case <-p.stopped:
			return
		default:
		}

		ctx, cancel := context.WithTimeout(context.Background(), deliveryTimeout)
		req, err := http.NewRequestWithContext(ctx, "POST", sub.URL, bytes.NewReader(body))
		if err != nil {
			cancel()
			lastErr = err.Error()
			break // bad URL — retry won't help
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", "Yumi-Webhook/1.0")
		req.Header.Set("X-Yumi-Event", ev.Type)
		req.Header.Set("X-Yumi-Event-Id", ev.ID)
		req.Header.Set("X-Yumi-Delivery-Attempt", fmt.Sprintf("%d", attempt))
		req.Header.Set("X-Yumi-Signature", "sha256="+signature)

		resp, err := p.client.Do(req)
		cancel()
		if err != nil {
			lastStatus = 0
			lastErr = err.Error()
		} else {
			lastStatus = resp.StatusCode
			// Drain to allow connection reuse, then close.
			io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
			resp.Body.Close()
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				lastErr = ""
				break
			}
			lastErr = "HTTP " + strings.TrimSpace(resp.Status)
			// Don't retry 4xx (except 408/429) — caller is at fault.
			if resp.StatusCode >= 400 && resp.StatusCode < 500 && resp.StatusCode != 408 && resp.StatusCode != 429 {
				break
			}
		}
		// Exponential back-off: 500ms, 1500ms, 4500ms.
		if attempt < maxAttempts {
			backoff := time.Duration(500*pow3(attempt-1)) * time.Millisecond
			select {
			case <-time.After(backoff):
			case <-p.stopped:
				return
			}
		}
	}

	if err := p.db.RecordWebhookDelivery(sub.ID, ev.ID, ev.Type, lastStatus, lastErr, attempts); err != nil {
		log.Printf("[webhook] record delivery: %v", err)
	}
}

func pow3(n int) int {
	r := 1
	for i := 0; i < n; i++ {
		r *= 3
	}
	return r
}

func signBody(secret string, body []byte) string {
	if secret == "" {
		return ""
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

func randomEventID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("evt_%d", time.Now().UnixNano())
	}
	return "evt_" + hex.EncodeToString(b)
}

// NewSecret generates a random 32-byte hex secret suitable for HMAC signing.
func NewSecret() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("whsec_%d", time.Now().UnixNano())
	}
	return "whsec_" + hex.EncodeToString(b)
}
