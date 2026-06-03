package ws

import (
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/yumi/server/db"
	"github.com/yumi/server/model"
)

type AgentConn struct {
	ID        int64
	Hostname  string
	Conn      *websocket.Conn
	Send      chan []byte
	Hub       *Hub
	closeOnce sync.Once
}

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = 30 * time.Second
	maxMessageSize = 64 * 1024
)

type PublicConn struct {
	Conn *websocket.Conn
	Send chan []byte
	Hub  *Hub
}

type Hub struct {
	agents      map[int64]*AgentConn
	publicConns map[*PublicConn]bool
	db          *db.DB
	emitter     EventEmitter
	// pingState tracks the last seen success state per (agent_id, target_id)
	// so we only fire ping.up/ping.down on transitions, not every probe.
	pingState map[pingStateKey]bool
	mu        sync.RWMutex
}

type pingStateKey struct {
	AgentID  int64
	TargetID int64
}

// EventEmitter is the minimal interface ws.Hub needs to publish lifecycle
// events without importing the webhook package directly.
type EventEmitter interface {
	Publish(eventType string, data map[string]any)
}

func NewHub(database *db.DB) *Hub {
	return &Hub{
		agents:      make(map[int64]*AgentConn),
		publicConns: make(map[*PublicConn]bool),
		db:          database,
		pingState:   make(map[pingStateKey]bool),
	}
}

// SetEmitter wires up a webhook publisher. Optional; nil emitter means
// events are silently dropped.
func (h *Hub) SetEmitter(e EventEmitter) {
	h.emitter = e
}

func (h *Hub) emit(eventType string, data map[string]any) {
	if h.emitter != nil {
		h.emitter.Publish(eventType, data)
	}
}

func (h *Hub) AddAgent(ac *AgentConn) {
	var stale *AgentConn
	h.mu.Lock()
	if existing, ok := h.agents[ac.ID]; ok && existing != ac {
		stale = existing
	}
	h.agents[ac.ID] = ac
	h.mu.Unlock()

	if stale != nil {
		stale.close()
	}

	log.Printf("[ws] agent connected: %s (id=%d)", ac.Hostname, ac.ID)
	h.emit("agent.online", map[string]any{
		"agent_id": ac.ID,
		"hostname": ac.Hostname,
	})
	h.SendPingTargets(ac)
}

func (h *Hub) RemoveAgent(ac *AgentConn) {
	removed := false
	h.mu.Lock()
	if current, ok := h.agents[ac.ID]; ok && current == ac {
		delete(h.agents, ac.ID)
		removed = true
	}
	h.mu.Unlock()

	ac.close()
	if !removed {
		return
	}

	log.Printf("[ws] agent disconnected: %s (id=%d)", ac.Hostname, ac.ID)
	h.emit("agent.offline", map[string]any{
		"agent_id": ac.ID,
		"hostname": ac.Hostname,
		"reason":   "disconnect",
	})
	h.BroadcastPublicStatus()
}

func (ac *AgentConn) close() {
	ac.closeOnce.Do(func() {
		close(ac.Send)
		ac.Conn.Close()
	})
}

func (h *Hub) AddPublic(pc *PublicConn) {
	h.mu.Lock()
	h.publicConns[pc] = true
	h.mu.Unlock()
}

func (h *Hub) RemovePublic(pc *PublicConn) {
	h.mu.Lock()
	if _, ok := h.publicConns[pc]; ok {
		delete(h.publicConns, pc)
		close(pc.Send)
	}
	h.mu.Unlock()
}

func (h *Hub) BroadcastPublicStatus() {
	h.mu.RLock()
	if len(h.publicConns) == 0 {
		h.mu.RUnlock()
		return
	}
	h.mu.RUnlock()

	agents, err := h.db.ListAgents()
	if err != nil {
		return
	}

	agentIDs := make([]int64, 0, len(agents))
	for _, a := range agents {
		agentIDs = append(agentIDs, a.ID)
	}
	latestMetrics, err := h.db.GetLatestMetricsForAgents(agentIDs)
	if err != nil {
		return
	}
	latestPings, err := h.db.GetLatestAgentPingsForAgents(agentIDs)
	if err != nil {
		return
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

	msg, _ := json.Marshal(model.WSMessage{
		Type:    "status_update",
		Payload: model.PublicStatus{Agents: pubAgents},
	})

	h.mu.RLock()
	var toRemove []*PublicConn
	for pc := range h.publicConns {
		select {
		case pc.Send <- msg:
		default:
			toRemove = append(toRemove, pc)
		}
	}
	h.mu.RUnlock()

	for _, pc := range toRemove {
		h.RemovePublic(pc)
	}
}

func (h *Hub) BroadcastPingTargets() {
	msg, err := h.pingTargetsMessage()
	if err != nil {
		log.Printf("[ws] failed to build ping target broadcast: %v", err)
		return
	}

	var stale []*AgentConn
	h.mu.RLock()
	for _, ac := range h.agents {
		select {
		case ac.Send <- msg:
		default:
			stale = append(stale, ac)
		}
	}
	h.mu.RUnlock()

	for _, ac := range stale {
		log.Printf("[ws] dropping unresponsive agent during ping target sync: %s (id=%d)", ac.Hostname, ac.ID)
		h.RemoveAgent(ac)
	}
}

func (h *Hub) SendPingTargets(ac *AgentConn) {
	msg, err := h.pingTargetsMessage()
	if err != nil {
		log.Printf("[ws] failed to build ping target sync for agent %d: %v", ac.ID, err)
		return
	}

	select {
	case ac.Send <- msg:
	default:
		log.Printf("[ws] dropping unresponsive agent during initial ping target sync: %s (id=%d)", ac.Hostname, ac.ID)
		h.RemoveAgent(ac)
	}
}

func (h *Hub) pingTargetsMessage() ([]byte, error) {
	brief, err := h.db.ListPingTargetBriefs()
	if err != nil {
		return nil, err
	}

	return json.Marshal(model.WSMessage{
		Type:    model.WSTypePingTargets,
		Payload: model.PingTargetBroadcast{Targets: brief},
	})
}

func (ac *AgentConn) ReadPump() {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[ws] agent ReadPump panic: %v", r)
		}
		ac.Hub.RemoveAgent(ac)
	}()

	ac.Conn.SetReadLimit(maxMessageSize)
	ac.Conn.SetReadDeadline(time.Now().Add(pongWait))
	ac.Conn.SetPongHandler(func(string) error {
		ac.Conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, msgBytes, err := ac.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("[ws] read error: %v", err)
			}
			break
		}

		var msg model.WSMessage
		if err := json.Unmarshal(msgBytes, &msg); err != nil {
			continue
		}

		switch msg.Type {
		case model.WSTypeMetricsPush:
			payloadBytes, _ := json.Marshal(msg.Payload)
			var metric model.Metric
			if err := json.Unmarshal(payloadBytes, &metric); err == nil {
				metric.AgentID = ac.ID
				metric.Timestamp = time.Now()
				ac.Hub.db.InsertMetric(&metric)
				ac.Hub.db.TouchAgent(ac.ID)
				ack, _ := json.Marshal(model.WSMessage{Type: model.WSTypeMetricsAck})
				select {
				case ac.Send <- ack:
				default:
				}
			}

		case model.WSTypePong:
			// heartbeat

		case model.WSTypePingResult:
			payloadBytes, _ := json.Marshal(msg.Payload)
			var report model.PingResultReport
			if err := json.Unmarshal(payloadBytes, &report); err == nil {
				now := time.Now()
				for _, r := range report.Results {
					result := &model.PingResult{
						TargetID:   r.TargetID,
						AgentID:    ac.ID,
						SourceID:   0,
						SourceName: ac.Hostname,
						Success:    r.Success,
						Latency:    r.Latency,
						Error:      r.Error,
						Timestamp:  now,
					}
					ac.Hub.db.InsertPingResult(result)

					// Emit a webhook only on (agent, target) state transitions.
					key := pingStateKey{AgentID: ac.ID, TargetID: r.TargetID}
					ac.Hub.mu.Lock()
					prev, seen := ac.Hub.pingState[key]
					ac.Hub.pingState[key] = r.Success
					ac.Hub.mu.Unlock()
					if !seen || prev != r.Success {
						eventType := "ping.up"
						if !r.Success {
							eventType = "ping.down"
						}
						ac.Hub.emit(eventType, map[string]any{
							"agent_id":  ac.ID,
							"hostname":  ac.Hostname,
							"target_id": r.TargetID,
							"latency":   r.Latency,
							"error":     r.Error,
						})
					}
				}
				ac.Hub.BroadcastPublicStatus()
			}
		}
	}
}

func (ac *AgentConn) WritePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[ws] agent WritePump panic: %v", r)
		}
		ticker.Stop()
		ac.close()
	}()

	for {
		select {
		case message, ok := <-ac.Send:
			ac.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				ac.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := ac.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}

		case <-ticker.C:
			ac.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := ac.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (pc *PublicConn) ReadPump() {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[ws] public ReadPump panic: %v", r)
		}
		pc.Hub.RemovePublic(pc)
		pc.Conn.Close()
	}()

	pc.Conn.SetReadLimit(512)
	pc.Conn.SetReadDeadline(time.Now().Add(pongWait))
	pc.Conn.SetPongHandler(func(string) error {
		pc.Conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, _, err := pc.Conn.ReadMessage()
		if err != nil {
			break
		}
	}
}

func (pc *PublicConn) WritePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[ws] public WritePump panic: %v", r)
		}
		ticker.Stop()
		pc.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-pc.Send:
			pc.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				pc.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := pc.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}

		case <-ticker.C:
			pc.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := pc.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
