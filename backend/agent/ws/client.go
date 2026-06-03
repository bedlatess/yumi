package ws

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/yumi/agent/collector"
	"github.com/yumi/agent/networkprobe"
)

type pingTarget struct {
	ID       int64  `json:"id"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Type     string `json:"type"`
	Interval int    `json:"interval"`
	Timeout  int    `json:"timeout"`
}

// ServerConn represents a connection to one upstream server
type ServerConn struct {
	ServerURL      string
	Token          string
	AgentName      string
	conn           *websocket.Conn
	mu             sync.Mutex
	writeMu        sync.Mutex
	disconnectedCh chan struct{}
	stopCh         chan struct{}
	stopOnce       sync.Once
	reconnect      time.Duration
	agentID        int64
	pingTargets    []pingTarget
}

// Client manages connections to multiple servers
type Client struct {
	servers      []*ServerConn
	collector    *collector.Collector
	interval     time.Duration
	agentName    string
	stopCh       chan struct{}
	startOnce    sync.Once
	stopOnce     sync.Once
	networkMu    sync.RWMutex
	networkStats networkprobe.Result
}

func NewClient(serverURLs []string, token string, agentName string, intervalSec int, col *collector.Collector) *Client {
	c := &Client{
		collector: col,
		interval:  time.Duration(intervalSec) * time.Second,
		agentName: agentName,
		stopCh:    make(chan struct{}),
	}
	for _, sURL := range serverURLs {
		c.servers = append(c.servers, &ServerConn{
			ServerURL:      sURL,
			Token:          token,
			AgentName:      agentName,
			disconnectedCh: make(chan struct{}),
			stopCh:         make(chan struct{}),
			reconnect:      time.Second,
		})
	}
	return c
}

func (c *Client) Start() {
	c.startOnce.Do(func() {
		for _, s := range c.servers {
			go s.run()
		}
		go c.refreshNetworkStats()
		go c.broadcastLoop()
	})
}

func (c *Client) Stop() {
	c.stopOnce.Do(func() {
		close(c.stopCh)
		for _, s := range c.servers {
			s.stop()
		}
	})
}

func (s *ServerConn) run() {
	for {
		select {
		case <-s.stopCh:
			return
		default:
		}

		if err := s.connect(); err != nil {
			log.Printf("[agent] connect to %s failed: %v", s.ServerURL, err)
			if !s.waitReconnect() {
				return
			}
			continue
		}

		log.Printf("[agent] connected to server: %s", s.ServerURL)
		s.reconnect = time.Second

		select {
		case <-s.stopCh:
			s.disconnect()
			return
		case <-s.disconnected():
		}

		if !s.waitReconnect() {
			return
		}
	}
}

func (s *ServerConn) stop() {
	s.stopOnce.Do(func() {
		close(s.stopCh)
		s.disconnect()
	})
}

func (s *ServerConn) connect() error {
	u, err := parseURL(s.ServerURL, s.Token)
	if err != nil {
		return err
	}

	conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		return err
	}

	hello := map[string]interface{}{
		"type": "agent_hello",
		"payload": map[string]string{
			"uuid":     getOrCreateUUID(),
			"name":     s.AgentName,
			"hostname": getHostname(),
			"os":       getOS(),
			"arch":     getArch(),
			"version":  "1.0.0",
			"country":  "",
			"region":   "",
		},
	}
	if err := conn.WriteJSON(hello); err != nil {
		conn.Close()
		return err
	}

	conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	_, msgBytes, err := conn.ReadMessage()
	if err != nil {
		conn.Close()
		return err
	}

	var resp map[string]interface{}
	json.Unmarshal(msgBytes, &resp)
	if t, ok := resp["type"].(string); !ok || t != "auth_ok" {
		conn.Close()
		return nil
	}
	agentID := int64(0)
	if payload, ok := resp["payload"].(map[string]interface{}); ok {
		switch v := payload["agent_id"].(type) {
		case float64:
			agentID = int64(v)
		case int64:
			agentID = v
		case string:
			agentID, _ = strconv.ParseInt(v, 10, 64)
		}
	}

	conn.SetReadDeadline(time.Time{})

	s.mu.Lock()
	s.conn = conn
	s.agentID = agentID
	s.disconnectedCh = make(chan struct{})
	s.mu.Unlock()

	go s.reader()
	go s.pingLoop()

	return nil
}

func (s *ServerConn) reader() {
	for {
		s.mu.Lock()
		conn := s.conn
		s.mu.Unlock()
		if conn == nil {
			return
		}
		_, msgBytes, err := conn.ReadMessage()
		if err != nil {
			s.disconnect()
			return
		}

		var msg map[string]interface{}
		if err := json.Unmarshal(msgBytes, &msg); err != nil {
			continue
		}

		msgType, _ := msg["type"].(string)
		if msgType == "ping_targets" {
			s.handlePingTargets(msg)
		}
	}
}

func (s *ServerConn) handlePingTargets(msg map[string]interface{}) {
	payload, ok := msg["payload"].(map[string]interface{})
	if !ok {
		return
	}
	targetsRaw, ok := payload["targets"].([]interface{})
	if !ok {
		return
	}

	var targets []pingTarget
	data, _ := json.Marshal(targetsRaw)
	json.Unmarshal(data, &targets)

	s.mu.Lock()
	s.pingTargets = targets
	s.mu.Unlock()
}

func (c *Client) refreshNetworkStats() {
	stats := networkprobe.ProbeServerURLs(c.serverURLs(), time.Second)
	c.networkMu.Lock()
	c.networkStats = stats
	c.networkMu.Unlock()
}

func (c *Client) latestNetworkStats() networkprobe.Result {
	c.networkMu.RLock()
	defer c.networkMu.RUnlock()
	return c.networkStats
}

func (c *Client) serverURLs() []string {
	urls := make([]string, 0, len(c.servers))
	for _, s := range c.servers {
		urls = append(urls, s.ServerURL)
	}
	return urls
}

func (c *Client) broadcastLoop() {
	interval := c.interval
	if interval <= 0 {
		interval = 5 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			metrics, err := c.collector.Collect()
			if err != nil {
				log.Printf("[agent] collect error: %v", err)
				continue
			}

			go c.refreshNetworkStats()

			payload := map[string]interface{}{
				"type": "metrics_push",
				"payload": map[string]interface{}{
					"cpu_percent":    metrics.CPUPercent,
					"memory_total":   metrics.MemoryTotal,
					"memory_used":    metrics.MemoryUsed,
					"memory_percent": metrics.MemoryPercent,
					"disk_total":     metrics.DiskTotal,
					"disk_used":      metrics.DiskUsed,
					"disk_percent":   metrics.DiskPercent,
					"network_rx":     metrics.NetworkRx,
					"network_tx":     metrics.NetworkTx,
					"uptime":         metrics.Uptime,
					"load_1":         metrics.Load1,
					"load_5":         metrics.Load5,
					"load_15":        metrics.Load15,
					"network":        c.latestNetworkStats(),
				},
			}

			for _, s := range c.servers {
				go s.Send(payload)
			}
		case <-c.stopCh:
			return
		}
	}
}

func (s *ServerConn) pingLoop() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.mu.Lock()
			targets := append([]pingTarget(nil), s.pingTargets...)
			conn := s.conn
			s.mu.Unlock()
			if conn == nil {
				return
			}
			if len(targets) > 0 {
				s.executePings(targets)
			}
		case <-s.stopCh:
			return
		}
	}
}

func (s *ServerConn) Send(payload map[string]interface{}) {
	s.mu.Lock()
	conn := s.conn
	s.mu.Unlock()
	if conn == nil {
		return
	}

	if !s.writeMu.TryLock() {
		log.Printf("[agent] skip report to %s: previous write still running", s.ServerURL)
		return
	}
	defer s.writeMu.Unlock()

	conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	if err := conn.WriteJSON(payload); err != nil {
		log.Printf("[agent] Failed to report to %s: %v", s.ServerURL, err)
		s.disconnect()
		return
	}
}

func (s *ServerConn) executePings(targets []pingTarget) {
	type pingResult struct {
		NodeID   int64   `json:"node_id,omitempty"`
		AgentID  int64   `json:"agent_id,omitempty"`
		TargetID int64   `json:"target_id"`
		Success  bool    `json:"success"`
		Latency  float64 `json:"latency"`
		Error    string  `json:"error,omitempty"`
	}

	s.mu.Lock()
	agentID := s.agentID
	s.mu.Unlock()

	var results []pingResult

	for _, t := range targets {
		latency, err := checkTarget(t)
		if err != nil {
			results = append(results, pingResult{
				NodeID:   agentID,
				AgentID:  agentID,
				TargetID: t.ID,
				Success:  false,
				Error:    err.Error(),
			})
			continue
		}
		results = append(results, pingResult{
			NodeID:   agentID,
			AgentID:  agentID,
			TargetID: t.ID,
			Success:  true,
			Latency:  latency,
		})
	}

	report := map[string]interface{}{
		"type": "ping_result",
		"payload": map[string]interface{}{
			"node_id":  agentID,
			"agent_id": agentID,
			"results":  results,
		},
	}

	s.Send(report)
}

var icmpRegex = regexp.MustCompile(`time[=<]\s*(\d+\.?\d*)\s*ms`)

func checkTarget(t pingTarget) (float64, error) {
	timeout := t.Timeout
	if timeout <= 0 {
		timeout = 5
	}
	if t.Type == "icmp" {
		return icmpPing(t.Host, timeout)
	}
	return tcpPing(t.Host, t.Port, timeout)
}

func tcpPing(host string, port int, timeoutSec int) (float64, error) {
	if port <= 0 {
		port = 80
	}
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	start := time.Now()
	conn, err := net.DialTimeout("tcp", addr, time.Duration(timeoutSec)*time.Second)
	if err != nil {
		return 0, err
	}
	conn.Close()
	return float64(time.Since(start).Microseconds()) / 1000.0, nil
}

func icmpPing(host string, timeoutSec int) (float64, error) {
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
			return 0, err
		}
		return latency, nil
	}
	return 0, fmt.Errorf("could not parse ping output")
}

func (s *ServerConn) disconnected() <-chan struct{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.disconnectedCh
}

func (s *ServerConn) disconnect() {
	s.mu.Lock()
	conn := s.conn
	ch := s.disconnectedCh
	s.conn = nil
	s.mu.Unlock()

	if conn != nil {
		_ = conn.Close()
	}

	select {
	case <-ch:
	default:
		close(ch)
	}
}

func (s *ServerConn) waitReconnect() bool {
	select {
	case <-s.stopCh:
		return false
	case <-time.After(s.reconnect):
	}
	s.reconnect *= 2
	if s.reconnect > 60*time.Second {
		s.reconnect = 60 * time.Second
	}
	return true
}

func parseURL(serverURL string, token string) (*url.URL, error) {
	parsed, err := url.Parse(serverURL)
	if err != nil {
		return nil, err
	}
	q := parsed.Query()
	q.Set("token", token)
	parsed.RawQuery = q.Encode()
	return parsed, nil
}

func getHostname() string {
	h, _ := os.Hostname()
	return h
}

func getOS() string {
	return runtime.GOOS
}

func getArch() string {
	return runtime.GOARCH
}

func uuidFile() string {
	ex, err := os.Executable()
	if err != nil {
		return "yumi-agent.uuid"
	}
	return filepath.Join(filepath.Dir(ex), "yumi-agent.uuid")
}

func getOrCreateUUID() string {
	fpath := uuidFile()
	data, err := os.ReadFile(fpath)
	if err == nil && len(data) >= 16 {
		return hex.EncodeToString(data[:16])
	}
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return hex.EncodeToString([]byte(fmt.Sprintf("%d", time.Now().UnixNano())))
	}
	_ = os.WriteFile(fpath, b, 0644)
	return hex.EncodeToString(b)
}
