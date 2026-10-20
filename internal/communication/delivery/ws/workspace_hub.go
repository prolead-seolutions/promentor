package ws

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"

	"promentor/pkg/logger"
	"promentor/pkg/middleware"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  4096,
	WriteBufferSize: 4096,
	CheckOrigin: func(r *http.Request) bool {
		return true // Configured via CORS middleware
	},
}

// WorkspaceMessage defines live multiplayer data packets.
type WorkspaceMessage struct {
	Type      string      `json:"type"` // "cursor_presence", "whiteboard_stroke", "code_patch", "agenda_sync", "chat"
	SessionID string      `json:"session_id"`
	SenderID  string      `json:"sender_id"`
	Payload   interface{} `json:"payload"`
	Timestamp time.Time   `json:"timestamp"`
}

type WorkspaceClient struct {
	hub       *WorkspaceHub
	conn      *websocket.Conn
	sessionID string
	userID    string
	send      chan []byte
}

// WorkspaceHub manages active collaborative session rooms.
type WorkspaceHub struct {
	rooms      map[string]map[*WorkspaceClient]bool
	register   chan *WorkspaceClient
	unregister chan *WorkspaceClient
	broadcast  chan *WorkspaceMessage
	mu         sync.RWMutex
}

var globalWorkspaceHub *WorkspaceHub
var onceWorkspaceHub sync.Once

func GetWorkspaceHub() *WorkspaceHub {
	onceWorkspaceHub.Do(func() {
		globalWorkspaceHub = &WorkspaceHub{
			rooms:      make(map[string]map[*WorkspaceClient]bool),
			register:   make(chan *WorkspaceClient),
			unregister: make(chan *WorkspaceClient),
			broadcast:  make(chan *WorkspaceMessage, 256),
		}
		go globalWorkspaceHub.run()
	})
	return globalWorkspaceHub
}

func (h *WorkspaceHub) run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			if _, ok := h.rooms[client.sessionID]; !ok {
				h.rooms[client.sessionID] = make(map[*WorkspaceClient]bool)
			}
			h.rooms[client.sessionID][client] = true
			h.mu.Unlock()
			logger.Log.Info("client joined workspace room",
				zap.String("sessionID", client.sessionID),
				zap.String("userID", client.userID))

		case client := <-h.unregister:
			h.mu.Lock()
			if clients, ok := h.rooms[client.sessionID]; ok {
				if _, exists := clients[client]; exists {
					delete(clients, client)
					close(client.send)
					if len(clients) == 0 {
						delete(h.rooms, client.sessionID)
					}
				}
			}
			h.mu.Unlock()
			logger.Log.Info("client left workspace room",
				zap.String("sessionID", client.sessionID),
				zap.String("userID", client.userID))

		case msg := <-h.broadcast:
			h.mu.RLock()
			clients, ok := h.rooms[msg.SessionID]
			if ok {
				data, err := json.Marshal(msg)
				if err == nil {
					for c := range clients {
						// Don't echo cursor presence back to sender if desired, or broadcast to all
						select {
						case c.send <- data:
						default:
							close(c.send)
							delete(clients, c)
						}
					}
				}
			}
			h.mu.RUnlock()
		}
	}
}

// ServeWorkspaceWS handles WebSocket upgrades for collaborative sessions.
func ServeWorkspaceWS(w http.ResponseWriter, r *http.Request) {
	sessionID := chi.URLParam(r, "id")
	if sessionID == "" {
		http.Error(w, "missing session ID", http.StatusBadRequest)
		return
	}

	userID, ok := middleware.UserIDFromCtx(r)
	if !ok || userID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		logger.Log.Warn("workspace websocket upgrade failed", zap.Error(err))
		return
	}

	hub := GetWorkspaceHub()
	client := &WorkspaceClient{
		hub:       hub,
		conn:      conn,
		sessionID: sessionID,
		userID:    userID,
		send:      make(chan []byte, 128),
	}

	hub.register <- client

	go client.writePump()
	go client.readPump()
}

func (c *WorkspaceClient) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(1024 * 1024) // 1MB max message
	_ = c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		_ = c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, raw, err := c.conn.ReadMessage()
		if err != nil {
			break
		}

		var msg WorkspaceMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			continue
		}

		msg.SessionID = c.sessionID
		msg.SenderID = c.userID
		msg.Timestamp = time.Now().UTC()

		c.hub.broadcast <- &msg
	}
}

func (c *WorkspaceClient) writePump() {
	ticker := time.NewTicker(25 * time.Second)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			_, _ = w.Write(message)
			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
