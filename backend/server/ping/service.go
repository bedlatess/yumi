package ping

import (
	"context"
	"fmt"
	"net"
	"os/exec"
	"regexp"
	"strconv"
	"time"

	"github.com/yumi/server/db"
	"github.com/yumi/server/model"
)

type Service struct {
	db      *db.DB
	emitter EventEmitter
}

// EventEmitter mirrors ws.EventEmitter so the ping service can fire
// ping.up / ping.down events without importing the webhook package.
type EventEmitter interface {
	Publish(eventType string, data map[string]any)
}

func NewService(d *db.DB) *Service {
	return &Service{db: d}
}

// SetEmitter wires up a webhook publisher. Optional; nil emitter is fine.
func (s *Service) SetEmitter(e EventEmitter) {
	s.emitter = e
}

func (s *Service) emit(eventType string, data map[string]any) {
	if s.emitter != nil {
		s.emitter.Publish(eventType, data)
	}
}

func (s *Service) CheckNow(id int64) (*model.PingResult, error) {
	t, err := s.db.GetPingTarget(id)
	if err != nil {
		return nil, err
	}

	prevStatus := t.Status

	latency, checkErr := s.doCheck(t)
	status := "up"
	if checkErr != nil {
		status = "down"
	}
	s.db.UpdatePingTargetStatus(t.ID, status, latency)

	// Use the first source with a real name; fall back to "Default"
	sourceName := "Default"
	sourceID := int64(0)
	if len(t.Sources) > 0 && t.Sources[0].Name != "" {
		sourceName = t.Sources[0].Name
		sourceID = t.Sources[0].ID
	}

	result := &model.PingResult{
		TargetID:   t.ID,
		SourceID:   sourceID,
		SourceName: sourceName,
		Success:    checkErr == nil,
		Latency:    latency,
		Timestamp:  time.Now(),
	}
	if checkErr != nil {
		result.Error = checkErr.Error()
	}
	s.db.InsertPingResult(result)

	// Emit transition events: only when status actually flipped, so subscribers
	// don't see one event per check on a stable target.
	if prevStatus != status {
		eventType := "ping.up"
		if status == "down" {
			eventType = "ping.down"
		}
		s.emit(eventType, map[string]any{
			"target_id":   t.ID,
			"target_name": t.Name,
			"host":        t.Host,
			"port":        t.Port,
			"type":        t.Type,
			"latency":     latency,
			"error":       result.Error,
			"prev_status": prevStatus,
		})
	}

	return result, nil
}

func (s *Service) doCheck(t *model.PingTarget) (float64, error) {
	timeout := t.Timeout
	if timeout <= 0 {
		timeout = 5
	}

	switch t.Type {
	case "tcp":
		return s.tcpPing(t.Host, t.Port, timeout)
	case "icmp":
		return s.icmpPing(t.Host, timeout)
	default:
		return 0, fmt.Errorf("unknown ping type: %s", t.Type)
	}
}

func (s *Service) tcpPing(host string, port int, timeoutSec int) (float64, error) {
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	start := time.Now()
	conn, err := net.DialTimeout("tcp", addr, time.Duration(timeoutSec)*time.Second)
	if err != nil {
		return 0, err
	}
	defer conn.Close()
	return float64(time.Since(start).Microseconds()) / 1000.0, nil
}

var icmpRegex = regexp.MustCompile(`time[=<]\s*(\d+\.?\d*)\s*ms`)

func (s *Service) icmpPing(host string, timeoutSec int) (float64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutSec+2)*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "ping", "-c", "1", "-W", strconv.Itoa(timeoutSec), host)
	output, err := cmd.CombinedOutput()
	if err != nil {
		if len(output) > 0 {
			n := len(output)
			if n > 200 {
				n = 200
			}
			return 0, fmt.Errorf("%s", string(output[:n]))
		}
		return 0, err
	}

	matches := icmpRegex.FindStringSubmatch(string(output))
	if len(matches) >= 2 {
		latency, err := strconv.ParseFloat(matches[1], 64)
		if err != nil {
			return 0, nil
		}
		return latency, nil
	}

	return 0, fmt.Errorf("could not parse ping output")
}
