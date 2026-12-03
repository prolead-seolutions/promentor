package ws

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"

	"promentor/pkg/cache"
	"promentor/pkg/config"
	"promentor/pkg/logger"
	"promentor/pkg/middleware"
	"promentor/pkg/respond"
)

// SignalingMessage defines peer-to-peer WebRTC connection negotiation payloads.
type SignalingMessage struct {
	Type       string      `json:"type"` // "offer", "answer", "candidate", "join", "leave", "media_state"
	RoomID     string      `json:"room_id"`
	SenderID   string      `json:"sender_id"`
	ReceiverID string      `json:"receiver_id,omitempty"`
	SDP        string      `json:"sdp,omitempty"`
	Candidate  interface{} `json:"candidate,omitempty"`
	MediaState interface{} `json:"media_state,omitempty"`
}

type SignalingClient struct {
	hub    *SignalingHub
	conn   *websocket.Conn
	roomID string
	userID string
	send   chan []byte
}

// SignalingHub orchestrates peer discovery and SDP/ICE packet routing.
type SignalingHub struct {
	rooms      map[string]map[string]*SignalingClient // roomID -> userID -> client
	register   chan *SignalingClient
	unregister chan *SignalingClient
	broadcast  chan *SignalingMessage
	mu         sync.RWMutex
}

var globalSignalingHub *SignalingHub
var onceSignalingHub sync.Once

func GetSignalingHub() *SignalingHub {
	onceSignalingHub.Do(func() {
		globalSignalingHub = &SignalingHub{
			rooms:      make(map[string]map[string]*SignalingClient),
			register:   make(chan *SignalingClient),
			unregister: make(chan *SignalingClient),
			broadcast:  make(chan *SignalingMessage, 256),
		}
		go globalSignalingHub.run()
	})
	return globalSignalingHub
}

func (h *SignalingHub) run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			isNewRoom := false
			if _, ok := h.rooms[client.roomID]; !ok {
				h.rooms[client.roomID] = make(map[string]*SignalingClient)
				isNewRoom = true
			}
			h.rooms[client.roomID][client.userID] = client
			h.mu.Unlock()

			if isNewRoom {
				_ = cache.Default().Subscribe(context.Background(), "webrtc:"+client.roomID, func(ch, payload string) {
					var remoteMsg SignalingMessage
					if err := json.Unmarshal([]byte(payload), &remoteMsg); err == nil {
						h.broadcastFromRemote(remoteMsg.RoomID, remoteMsg.SenderID, []byte(payload))
					}
				})
			}

			// Broadcast user joined to other room participants
			h.broadcastToRoom(client.roomID, client.userID, &SignalingMessage{
				Type:     "user_joined",
				RoomID:   client.roomID,
				SenderID: client.userID,
			})

		case client := <-h.unregister:
			h.mu.Lock()
			if clients, ok := h.rooms[client.roomID]; ok {
				if _, exists := clients[client.userID]; exists {
					delete(clients, client.userID)
					close(client.send)
					if len(clients) == 0 {
						delete(h.rooms, client.roomID)
					}
				}
			}
			h.mu.Unlock()

			h.broadcastToRoom(client.roomID, client.userID, &SignalingMessage{
				Type:     "user_left",
				RoomID:   client.roomID,
				SenderID: client.userID,
			})

		case msg := <-h.broadcast:
			if msg.ReceiverID != "" {
				// Direct peer-to-peer message (e.g. targeted SDP offer/answer)
				h.mu.RLock()
				if clients, ok := h.rooms[msg.RoomID]; ok {
					if target, found := clients[msg.ReceiverID]; found {
						data, err := json.Marshal(msg)
						if err == nil {
							select {
							case target.send <- data:
							default:
							}
						}
					}
				}
				h.mu.RUnlock()
			} else {
				// Broadcast to all room peers except sender
				h.broadcastToRoom(msg.RoomID, msg.SenderID, msg)
			}
		}
	}
}

func (h *SignalingHub) broadcastToRoom(roomID, senderID string, msg *SignalingMessage) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	clients, ok := h.rooms[roomID]
	if !ok {
		return
	}

	data, err := json.Marshal(msg)
	if err != nil {
		return
	}

	for uid, client := range clients {
		if uid != senderID {
			select {
			case client.send <- data:
			default:
			}
		}
	}

	// Multi-node relay: publish message to Redis if available
	if cache.Default().IsRedis() {
		go func(rID string, payload string) {
			_ = cache.Default().Publish(context.Background(), "webrtc:"+rID, payload)
		}(roomID, string(data))
	}
}

func (h *SignalingHub) broadcastFromRemote(roomID, senderID string, data []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	clients, ok := h.rooms[roomID]
	if !ok {
		return
	}

	for uid, client := range clients {
		if uid != senderID {
			select {
			case client.send <- data:
			default:
			}
		}
	}
}

// ServeSignalingWS upgrades WebRTC signaling WebSockets.
func ServeSignalingWS(w http.ResponseWriter, r *http.Request) {
	roomID := chi.URLParam(r, "id")
	if roomID == "" {
		http.Error(w, "missing room/session ID", http.StatusBadRequest)
		return
	}

	userID, ok := middleware.UserIDFromCtx(r)
	if !ok || userID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	role, _ := middleware.RoleFromCtx(r)

	if !isUserInSession(r.Context(), roomID, userID, role) {
		http.Error(w, "forbidden: not a participant of this session", http.StatusForbidden)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		logger.Log.Warn("webrtc signaling websocket upgrade failed", zap.Error(err))
		return
	}

	hub := GetSignalingHub()
	client := &SignalingClient{
		hub:    hub,
		conn:   conn,
		roomID: roomID,
		userID: userID,
		send:   make(chan []byte, 128),
	}

	hub.register <- client

	go client.writePump()
	go client.readPump()
}

func (c *SignalingClient) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(512 * 1024)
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

		var msg SignalingMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			continue
		}

		msg.RoomID = c.roomID
		msg.SenderID = c.userID
		c.hub.broadcast <- &msg
	}
}

func (c *SignalingClient) writePump() {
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

// ICECredentialsResponse returns dynamic STUN/TURN server configurations.
type ICECredentialsResponse struct {
	IceServers []ICEServerConfig `json:"ice_servers"`
}

type ICEServerConfig struct {
	URLs       []string `json:"urls"`
	Username   string   `json:"username,omitempty"`
	Credential string   `json:"credential,omitempty"`
}

// GetICECredentials generates ephemeral TURN credentials using HMAC-SHA1.
func GetICECredentials(w http.ResponseWriter, r *http.Request) {
	secret := config.Get("TURN_SECRET", "promentor-turn-secret-key")
	turnHost := config.Get("TURN_HOST", "turn:turn.promentor.internal:3478")
	stunHost := config.Get("STUN_HOST", "stun:stun.l.google.com:19302")

	expiry := time.Now().Add(24 * time.Hour).Unix()
	username := fmt.Sprintf("%d:promentor-user", expiry)

	mac := hmac.New(sha1.New, []byte(secret))
	mac.Write([]byte(username))
	credential := base64.StdEncoding.EncodeToString(mac.Sum(nil))

	resp := ICECredentialsResponse{
		IceServers: []ICEServerConfig{
			{URLs: []string{stunHost}},
			{
				URLs:       []string{turnHost, fmt.Sprintf("turns:%s:5349", turnHost)},
				Username:   username,
				Credential: credential,
			},
		},
	}

	respond.OK(w, resp)
}
