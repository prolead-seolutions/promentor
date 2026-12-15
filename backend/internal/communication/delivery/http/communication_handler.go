package http

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"promentor/internal/communication/domain"
	"promentor/pkg/auth"
	"promentor/pkg/config"
	"promentor/pkg/db"
	"promentor/pkg/logger"
	"promentor/pkg/metrics"
	"promentor/pkg/middleware"
	"promentor/pkg/models"
	"promentor/pkg/respond"
	"promentor/pkg/storage"

	"github.com/go-chi/chi/v5"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

// client wraps a WebSocket connection with a serialized write channel.
type client struct {
	conn   *websocket.Conn
	send   chan interface{}
	cancel context.CancelFunc
}

type CommunicationHandler struct {
	MUsecase domain.CommunicationUsecase
	clients  map[string]*client
	mu       sync.RWMutex
}

func NewCommunicationHandler(cu domain.CommunicationUsecase) *CommunicationHandler {
	return &CommunicationHandler{
		MUsecase: cu,
		clients:  make(map[string]*client),
	}
}

// GetHistory godoc
// @Summary      Get message history
// @Description  Returns paginated direct message conversation history with a peer
// @Tags         communication
// @Security     BearerAuth
// @Produce      json
// @Param        peerID path      string  true  "Peer user ID"
// @Param        limit  query     integer false "Pagination limit"
// @Param        offset query     integer false "Pagination offset"
// @Success      200    {object}  respond.StandardResponse{data=[]domain.Message}
// @Failure      401    {object}  respond.StandardResponse
// @Failure      500    {object}  respond.StandardResponse
// @Router       /messages/{peerID} [get]
func (h *CommunicationHandler) GetHistory(w http.ResponseWriter, r *http.Request) {
	peerID := chi.URLParam(r, "peerID")
	if peerID == "" {
		peerID = r.URL.Query().Get("peer_id")
		if peerID == "" {
			peerID = r.URL.Query().Get("peerId")
		}
	}
	if peerID == "" {
		respond.BadRequest(w, "peerID is required")
		return
	}

	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}

	limit := 50
	offset := 0
	if l := r.URL.Query().Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 && v <= 200 {
			limit = v
		}
	}
	if o := r.URL.Query().Get("offset"); o != "" {
		if v, err := strconv.Atoi(o); err == nil && v >= 0 {
			offset = v
		}
	}

	messages, err := h.MUsecase.GetConversation(r.Context(), userID, peerID, limit, offset)
	if err != nil {
		logger.Log.Error("failed to fetch history", zap.Error(err))
		respond.InternalError(w)
		return
	}

	respond.OK(w, messages)
}

// SearchHistory godoc
// @Summary      Search message history
// @Description  Full-text search inside chat messages with a peer
// @Tags         communication
// @Security     BearerAuth
// @Produce      json
// @Param        peerID path      string true "Peer user ID"
// @Param        q      query     string true "Search query string"
// @Success      200    {object}  respond.StandardResponse
// @Failure      401    {object}  respond.StandardResponse
// @Failure      500    {object}  respond.StandardResponse
// @Router       /messages/{peerID}/search [get]
func (h *CommunicationHandler) SearchHistory(w http.ResponseWriter, r *http.Request) {
	peerID := chi.URLParam(r, "peerID")
	if peerID == "" {
		peerID = r.URL.Query().Get("peer_id")
		if peerID == "" {
			peerID = r.URL.Query().Get("peerId")
		}
	}
	if peerID == "" {
		respond.BadRequest(w, "peerID is required")
		return
	}

	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}

	q := r.URL.Query().Get("q")
	if q == "" {
		q = r.URL.Query().Get("query")
	}

	messages, err := h.MUsecase.SearchConversation(r.Context(), userID, peerID, q)
	if err != nil {
		logger.Log.Error("failed to search messages", zap.Error(err))
		respond.InternalError(w)
		return
	}

	respond.OK(w, map[string]interface{}{
		"query":    q,
		"messages": messages,
		"total":    len(messages),
	})
}

// MarkAsRead godoc
// @Summary      Mark conversation as read
// @Description  Updates unread message status for messages sent by peer
// @Tags         communication
// @Security     BearerAuth
// @Produce      json
// @Param        peerID path      string true "Peer user ID"
// @Success      200    {object}  respond.StandardResponse
// @Failure      401    {object}  respond.StandardResponse
// @Failure      500    {object}  respond.StandardResponse
// @Router       /messages/{peerID}/read [post]
func (h *CommunicationHandler) MarkAsRead(w http.ResponseWriter, r *http.Request) {
	peerID := chi.URLParam(r, "peerID")
	if peerID == "" {
		peerID = r.URL.Query().Get("peer_id")
		if peerID == "" {
			peerID = r.URL.Query().Get("peerId")
		}
	}
	if peerID == "" {
		var req struct {
			PeerID      string `json:"peerId"`
			PeerIDSnake string `json:"peer_id"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		peerID = req.PeerID
		if peerID == "" {
			peerID = req.PeerIDSnake
		}
	}

	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}

	if err := h.MUsecase.MarkMessagesAsRead(r.Context(), userID, peerID); err != nil {
		logger.Log.Error("failed to mark messages as read", zap.Error(err))
		respond.InternalError(w)
		return
	}

	respond.OK(w, map[string]string{"message": "messages marked as read"})
}

// SendMessage godoc
// @Summary      Send direct message
// @Description  Sends a direct message to a peer over REST
// @Tags         communication
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body domain.SendMessageRequest true "Message payload"
// @Success      201     {object} domain.Message
// @Router       /messages [post]
func (h *CommunicationHandler) SendMessage(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}

	var req struct {
		PeerID     string `json:"peerId"`
		ReceiverID string `json:"receiver_id"`
		Content    string `json:"content"`
	}
	if !respond.DecodeJSON(w, r, &req) {
		return
	}

	receiverID := req.PeerID
	if receiverID == "" {
		receiverID = req.ReceiverID
	}
	if receiverID == "" || req.Content == "" {
		respond.BadRequest(w, "peerId and content are required")
		return
	}

	domainReq := domain.SendMessageRequest{
		ReceiverID: receiverID,
		Content:    req.Content,
	}

	msg, err := h.MUsecase.SendMessage(r.Context(), userID, &domainReq)
	if err != nil {
		logger.Log.Error("failed to send message", zap.Error(err))
		respond.InternalError(w)
		return
	}

	h.mu.RLock()
	if recipient, ok := h.clients[receiverID]; ok {
		select {
		case recipient.send <- msg:
		default:
		}
	}
	h.mu.RUnlock()

	respond.Created(w, msg)
}

// AddReaction godoc
// @Summary      Add emoji reaction to message
// @Description  Appends an emoji reaction to a chat message
// @Tags         communication
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        messageID path      string                      true "Message ID"
// @Param        request   body      domain.ReactMessageRequest  true "Reaction payload"
// @Success      200       {object}  respond.StandardResponse
// @Failure      400       {object}  respond.StandardResponse
// @Failure      401       {object}  respond.StandardResponse
// @Failure      500       {object}  respond.StandardResponse
// @Router       /messages/reactions/{messageID} [post]
func (h *CommunicationHandler) AddReaction(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	messageID := chi.URLParam(r, "messageID")
	var req domain.ReactMessageRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	if err := h.MUsecase.AddReaction(r.Context(), messageID, userID, req.Emoji); err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, map[string]string{"message": "reaction added"})
}

// RemoveReaction godoc
// @Summary      Remove emoji reaction
// @Description  Removes a user's emoji reaction from a message
// @Tags         communication
// @Security     BearerAuth
// @Produce      json
// @Param        messageID path     string true "Message ID"
// @Param        emoji     path     string true "Emoji string"
// @Success      200       {object} respond.StandardResponse
// @Failure      401       {object} respond.StandardResponse
// @Failure      500       {object} respond.StandardResponse
// @Router       /messages/reactions/{messageID}/{emoji} [delete]
func (h *CommunicationHandler) RemoveReaction(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	messageID := chi.URLParam(r, "messageID")
	emoji := chi.URLParam(r, "emoji")
	if err := h.MUsecase.RemoveReaction(r.Context(), messageID, userID, emoji); err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, map[string]string{"message": "reaction removed"})
}

// GenerateVideoRoom godoc
// @Summary      Generate video room credentials
// @Description  Generates WebRTC / LiveKit video room tokens for a live mentorship session
// @Tags         communication
// @Security     BearerAuth
// @Produce      json
// @Param        sessionID path     string true "Session ID"
// @Success      200       {object} respond.StandardResponse{data=domain.VideoRoomCredentials}
// @Failure      400       {object} respond.StandardResponse
// @Failure      401       {object} respond.StandardResponse
// @Failure      500       {object} respond.StandardResponse
// @Router       /video/room/{sessionID} [get]
func (h *CommunicationHandler) GenerateVideoRoom(w http.ResponseWriter, r *http.Request) {
	sessionID := chi.URLParam(r, "sessionID")
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}

	if sessionID == "" {
		respond.BadRequest(w, "sessionID is required")
		return
	}

	creds, err := h.MUsecase.GenerateVideoRoom(r.Context(), sessionID, userID)
	if err != nil {
		respond.InternalError(w)
		return
	}

	respond.OK(w, creds)
}

// GetVideoCallDuration godoc
// @Summary      Get time spent on video call
// @Description  Returns real-time or historical duration and participant attendance metrics for a video call via ProLead Meet
// @Tags         communication
// @Security     BearerAuth
// @Produce      json
// @Param        sessionID path     string true "Session ID"
// @Success      200       {object} domain.VideoCallMetrics
// @Failure      400       {object} respond.StandardResponse
// @Failure      401       {object} respond.StandardResponse
// @Failure      500       {object} respond.StandardResponse
// @Router       /video/room/{sessionID}/duration [get]
func (h *CommunicationHandler) GetVideoCallDuration(w http.ResponseWriter, r *http.Request) {
	sessionID := chi.URLParam(r, "sessionID")
	if sessionID == "" {
		sessionID = chi.URLParam(r, "id")
	}
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}

	if sessionID == "" {
		respond.BadRequest(w, "sessionID is required")
		return
	}

	metrics, err := h.MUsecase.GetVideoCallMetrics(r.Context(), sessionID, userID)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}

	respond.OK(w, metrics)
}

var blockedMIMETypes = map[string]bool{
	"application/x-executable": true,
	"application/x-msdownload": true,
	"application/x-sh":         true,
	"application/x-bat":        true,
	"text/javascript":          true,
	"application/javascript":   true,
	"text/html":                true,
	"application/x-httpd-php":  true,
}

var allowedExtensions = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".gif":  true,
	".pdf":  true,
	".doc":  true,
	".docx": true,
	".txt":  true,
	".zip":  true,
	".csv":  true,
	".webm": true,
	".mp3":  true,
	".m4a":  true,
	".wav":  true,
	".ogg":  true,
}

// UploadAttachment godoc
// @Summary      Upload file or audio attachment
// @Description  Uploads a direct message attachment file or voice note (up to 25MB)
// @Tags         communication
// @Security     BearerAuth
// @Accept       multipart/form-data
// @Produce      json
// @Param        file formData file true "File to upload"
// @Success      201  {object} respond.StandardResponse
// @Failure      400  {object} respond.StandardResponse
// @Failure      401  {object} respond.StandardResponse
// @Failure      500  {object} respond.StandardResponse
// @Router       /messages/attachments [post]
func (h *CommunicationHandler) UploadAttachment(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}

	// 25 MB limit for voice/media
	if err := r.ParseMultipartForm(25 << 20); err != nil {
		respond.BadRequest(w, "file too large (maximum 25MB)")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		file, header, err = r.FormFile("attachment")
	}
	if err != nil {
		respond.BadRequest(w, "file or attachment is required")
		return
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if !allowedExtensions[ext] {
		respond.BadRequest(w, fmt.Sprintf("file extension '%s' is not allowed", ext))
		return
	}

	buffer := make([]byte, 512)
	n, err := file.Read(buffer)
	if err != nil && err != io.EOF {
		respond.InternalError(w)
		return
	}
	mimeType := http.DetectContentType(buffer[:n])
	if blockedMIMETypes[mimeType] {
		respond.BadRequest(w, fmt.Sprintf("file type '%s' is blocked for security reasons", mimeType))
		return
	}
	if _, err := file.Seek(0, 0); err != nil {
		respond.InternalError(w)
		return
	}

	safeFileName := fmt.Sprintf("%s_%d%s", userID, time.Now().UnixNano(), ext)
	fileURL, err := storage.Default().Save(r.Context(), safeFileName, file, mimeType)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.Created(w, map[string]interface{}{
		"attachment_url":  fileURL,
		"attachment_type": mimeType,
		"filename":        header.Filename,
		"size_bytes":      header.Size,
	})
}

// ServeFile godoc
// @Summary      Download / view attachment
// @Description  Streams uploaded attachment file
// @Tags         communication
// @Produce      octet-stream
// @Param        filename path string true "Filename"
// @Success      200      {file} file
// @Failure      400      {object} respond.StandardResponse
// @Failure      404      {object} respond.StandardResponse
// @Router       /uploads/{filename} [get]
func (h *CommunicationHandler) ServeFile(w http.ResponseWriter, r *http.Request) {
	filename := chi.URLParam(r, "filename")
	if filename == "" || strings.Contains(filename, "..") || strings.Contains(filename, "/") || strings.Contains(filename, "\\") {
		respond.BadRequest(w, "invalid filename")
		return
	}

	// Non-avatar uploads are private attachments and require authentication
	if !strings.HasPrefix(filename, "avatar_") {
		tokenStr := ""
		authHeader := r.Header.Get("Authorization")
		if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
			tokenStr = strings.TrimPrefix(authHeader, "Bearer ")
		} else if qToken := r.URL.Query().Get("token"); qToken != "" {
			tokenStr = qToken
		} else if cookie, err := r.Cookie("token"); err == nil && cookie.Value != "" {
			tokenStr = cookie.Value
		}

		if tokenStr == "" {
			respond.Unauthorized(w, "authentication required to access private attachments")
			return
		}
		claims, err := auth.ValidateToken(tokenStr)
		if err != nil || claims == nil {
			respond.Unauthorized(w, "invalid or expired token")
			return
		}
		if auth.IsTokenRevoked(r.Context(), tokenStr) {
			respond.Unauthorized(w, "token has been revoked")
			return
		}
		if db.DB != nil {
			var u models.User
			if err := db.DB.WithContext(r.Context()).Select("is_active").Where("id = ?", claims.UserID).First(&u).Error; err == nil && !u.IsActive {
				respond.Unauthorized(w, "account is deactivated or suspended")
				return
			}
		}

		if claims.Role != "admin" && claims.Role != "super_admin" {
			isUploader := strings.HasPrefix(filename, claims.UserID+"_") || strings.HasPrefix(filename, "id_verify_"+claims.UserID+"_")
			if !isUploader && !h.isAttachmentAuthorized(r.Context(), filename, claims.UserID) {
				respond.Forbidden(w, "access denied: you are not authorized to view this attachment")
				return
			}
		}
	}

	uploadDir := config.Get("UPLOAD_DIR", "./uploads")
	filePath := filepath.Join(uploadDir, filepath.Clean(filename))
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		respond.NotFound(w, "file not found")
		return
	}

	// Prevent XSS & MIME-confusion on served uploads
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'")
	w.Header().Set("Content-Disposition", fmt.Sprintf("inline; filename=%q", filepath.Base(filename)))

	http.ServeFile(w, r, filePath)
}

func (h *CommunicationHandler) isAttachmentAuthorized(ctx context.Context, filename, userID string) bool {
	if db.DB == nil {
		return false
	}
	var count int64
	err := db.DB.WithContext(ctx).Model(&models.Message{}).
		Where("attachment_url LIKE ? AND (sender_id = ? OR receiver_id = ?)", "%"+filename, userID, userID).
		Count(&count).Error
	return err == nil && count > 0
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		if origin == "" {
			return true // Non-browser / CLI client
		}

		rawOrigins := config.Get("ALLOWED_ORIGINS", "")
		if rawOrigins == "*" || rawOrigins == "" {
			env := strings.ToLower(config.Get("APP_ENV", "development"))
			return env == "development" || env == "test" || env == ""
		}

		for _, allowed := range strings.Split(rawOrigins, ",") {
			if strings.TrimSpace(allowed) == origin {
				return true
			}
		}

		singleAllowed := config.Get("ALLOWED_ORIGIN", "")
		if singleAllowed != "" && singleAllowed == origin {
			return true
		}

		logger.Log.Warn("rejected WebSocket connection from unapproved origin", zap.String("origin", origin))
		return false
	},
}

type WSEvent struct {
	Type           string `json:"type"` // "message", "typing", "seen", "reaction"
	ReceiverID     string `json:"receiver_id"`
	Content        string `json:"content,omitempty"`
	AttachmentURL  string `json:"attachment_url,omitempty"`
	AttachmentType string `json:"attachment_type,omitempty"`
	MessageID      string `json:"message_id,omitempty"`
	Emoji          string `json:"emoji,omitempty"`
	IsTyping       bool   `json:"is_typing,omitempty"`
}

func (h *CommunicationHandler) ServeWS(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		logger.Log.Error("WebSocket upgrade failed", zap.Error(err))
		return
	}

	metrics.IncActiveWebSockets()

	ctx, cancel := context.WithCancel(r.Context())
	c := &client{
		conn:   conn,
		send:   make(chan interface{}, 32),
		cancel: cancel,
	}

	h.mu.Lock()
	if old, exists := h.clients[userID]; exists {
		old.cancel()
		close(old.send)
	}
	h.clients[userID] = c
	h.mu.Unlock()

	defer func() {
		metrics.DecActiveWebSockets()
		h.mu.Lock()
		if h.clients[userID] == c {
			delete(h.clients, userID)
		}
		h.mu.Unlock()
		cancel()
		conn.WriteMessage(
			websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""),
		)
		conn.Close()
	}()

	// Writer goroutine
	go func() {
		for {
			select {
			case msg, open := <-c.send:
				if !open {
					return
				}
				if err := conn.WriteJSON(msg); err != nil {
					logger.Log.Warn("WebSocket write error", zap.String("userID", userID), zap.Error(err))
					cancel()
					return
				}
			case <-ctx.Done():
				return
			}
		}
	}()

	// Reader loop
	for {
		_, rawMsg, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				logger.Log.Warn("WebSocket closed unexpectedly", zap.String("userID", userID), zap.Error(err))
			}
			break
		}

		var event WSEvent
		if err := json.Unmarshal(rawMsg, &event); err != nil {
			continue
		}

		switch event.Type {
		case "typing":
			// Broadcast typing indicator to receiver
			h.mu.RLock()
			receiver, online := h.clients[event.ReceiverID]
			h.mu.RUnlock()
			if online {
				select {
				case receiver.send <- map[string]interface{}{
					"type":      "typing",
					"sender_id": userID,
					"is_typing": event.IsTyping,
				}:
				default:
				}
			}

		case "seen":
			// Mark messages as read and notify sender
			_ = h.MUsecase.MarkMessagesAsRead(ctx, userID, event.ReceiverID)
			h.mu.RLock()
			receiver, online := h.clients[event.ReceiverID]
			h.mu.RUnlock()
			if online {
				select {
				case receiver.send <- map[string]interface{}{
					"type":        "seen",
					"reader_id":   userID,
					"seen_at":     time.Now().UTC(),
				}:
				default:
				}
			}

		default:
			// Standard chat message
			if event.ReceiverID == "" || (event.Content == "" && event.AttachmentURL == "") {
				continue
			}
			req := domain.SendMessageRequest{
				ReceiverID:     event.ReceiverID,
				Content:        event.Content,
				AttachmentURL:  event.AttachmentURL,
				AttachmentType: event.AttachmentType,
			}
			msg, err := h.MUsecase.SendMessage(ctx, userID, &req)
			if err != nil {
				logger.Log.Error("failed to save WS message", zap.Error(err))
				continue
			}

			h.mu.RLock()
			receiver, online := h.clients[event.ReceiverID]
			h.mu.RUnlock()
			if online {
				select {
				case receiver.send <- msg:
				default:
					logger.Log.Warn("receiver send buffer full, dropping message", zap.String("receiverID", event.ReceiverID))
				}
			}

			select {
			case c.send <- msg:
			default:
			}
		}
	}
}
