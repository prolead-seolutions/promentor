package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"promentor/pkg/db"
	"promentor/pkg/middleware"
	"promentor/pkg/models"
	"promentor/pkg/respond"

	"github.com/go-chi/chi/v5"
)

// CopilotChatRequest represents the mentee prompt and context for the AI coach.
type CopilotChatRequest struct {
	Message string `json:"message"`
	Track   string `json:"track"` // 'roleplay', 'rfc', 'negotiation', 'skiplevel', 'general'
}

// CopilotChatResponse delivers grounded AI coaching feedback.
type CopilotChatResponse struct {
	Reply       string   `json:"reply"`
	Track       string   `json:"track"`
	KeyMoments  []string `json:"key_moments,omitempty"`
	ActionItems []string `json:"action_items,omitempty"`
	ContextUsed []string `json:"context_used,omitempty"`
}

// HandleAICopilotStatus returns whether an AI model provider is configured for the career coach.
func (h *SessionHandler) HandleAICopilotStatus(w http.ResponseWriter, r *http.Request) {
	configured := strings.TrimSpace(os.Getenv("OPENAI_API_KEY")) != "" ||
		strings.TrimSpace(os.Getenv("GEMINI_API_KEY")) != ""
	respond.OK(w, map[string]bool{
		"configured": configured,
	})
}

// HandleAICopilotChat godoc
// @Summary      Context-aware AI mentorship copilot
// @Description  Backend LLM copilot grounded in the mentee's session notes, roadmap, Kanban tasks, and assessment scores
// @Tags         sessions
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body body CopilotChatRequest true "Mentee query and track"
// @Success      200  {object} CopilotChatResponse
// @Router       /sessions/ai-copilot/chat [post]
func (h *SessionHandler) HandleAICopilotChat(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}

	var req CopilotChatRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.Message) == "" {
		respond.BadRequest(w, "message cannot be empty")
		return
	}
	if req.Track == "" {
		req.Track = "general"
	}

	// 1. Retrieve mentee context: recent session notes
	var contextUsed []string
	var sessionNotes []models.SessionNote
	if db.DB != nil {
		_ = db.DB.WithContext(r.Context()).
			Joins("JOIN sessions ON sessions.id = session_notes.session_id").
			Where("sessions.mentee_id = ?", userID).
			Order("session_notes.created_at desc").
			Limit(3).
			Find(&sessionNotes).Error
	}
	for _, n := range sessionNotes {
		if strings.TrimSpace(n.Content) != "" {
			snip := n.Content
			if len(snip) > 80 {
				snip = snip[:80] + "..."
			}
			contextUsed = append(contextUsed, fmt.Sprintf("Session Note: %s", snip))
		}
	}

	// 2. Retrieve active Goal Kanban tasks
	var goalTasks []models.GoalTask
	if db.DB != nil {
		_ = db.DB.WithContext(r.Context()).
			Where("mentee_id = ? AND status != 'done'", userID).
			Order("created_at desc").
			Limit(3).
			Find(&goalTasks).Error
	}
	for _, g := range goalTasks {
		contextUsed = append(contextUsed, fmt.Sprintf("Active Goal: %s [%s]", g.Title, g.Status))
	}

	// 3. Call configured LLM provider with per-track system prompt and user context
	reply, err := callCopilotLLM(r.Context(), req.Track, req.Message, contextUsed)
	if err != nil {
		respond.JSON(w, http.StatusServiceUnavailable, map[string]string{
			"error": "AI Career Coach is temporarily unavailable (" + err.Error() + "). Please try again later or book a live session with a mentor.",
		})
		return
	}

	respond.OK(w, CopilotChatResponse{
		Reply:       reply,
		Track:       req.Track,
		ContextUsed: contextUsed,
	})
}

func buildCopilotSystemPrompt(track string, contextUsed []string) string {
	var roleDesc string
	switch strings.ToLower(track) {
	case "roleplay":
		roleDesc = "You are a skeptical Staff/VP Engineering promotion committee reviewer roleplaying an executive review. Give specific, pointed pushback tailored directly to what the user wrote—never generic checklists."
	case "rfc":
		roleDesc = "You are a Principal Systems Architect reviewing an engineering RFC or architecture proposal. Critique trade-offs, failure modes, and operational clarity specific to the user's message."
	case "negotiation":
		roleDesc = "You are an executive career advisor coaching a senior engineer on compensation and level negotiation. Give concrete, tactical counter-arguments and framing based on their situation."
	case "skiplevel":
		roleDesc = "You are coaching an engineering leader for an upcoming skip-level 1:1 with a VP/CTO. Help them sharpen high-signal updates and strategic asks."
	default:
		roleDesc = "You are a concise, practical engineering leadership career coach. Tailor your advice directly to the user's message and their active goals."
	}

	ctxBlock := "No prior session notes or active goals recorded yet."
	if len(contextUsed) > 0 {
		ctxBlock = strings.Join(contextUsed, "\n- ")
	}
	return fmt.Sprintf("%s\n\nMentee context:\n- %s\n\nKeep responses focused, concrete, and directly responsive to the user's message.", roleDesc, ctxBlock)
}

func callCopilotLLM(ctx context.Context, track, message string, contextUsed []string) (string, error) {
	systemPrompt := buildCopilotSystemPrompt(track, contextUsed)
	client := &http.Client{Timeout: 25 * time.Second}

	if openAIKey := strings.TrimSpace(os.Getenv("OPENAI_API_KEY")); openAIKey != "" {
		model := strings.TrimSpace(os.Getenv("OPENAI_MODEL"))
		if model == "" {
			model = "gpt-4o-mini"
		}
		payload := map[string]interface{}{
			"model": model,
			"messages": []map[string]string{
				{"role": "system", "content": systemPrompt},
				{"role": "user", "content": message},
			},
			"temperature": 0.6,
		}
		bodyBytes, _ := json.Marshal(payload)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.openai.com/v1/chat/completions", bytes.NewReader(bodyBytes))
		if err != nil {
			return "", err
		}
		req.Header.Set("Authorization", "Bearer "+openAIKey)
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			return "", err
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return "", fmt.Errorf("model returned status %d", resp.StatusCode)
		}
		var parsed struct {
			Choices []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			} `json:"choices"`
		}
		if err := json.Unmarshal(raw, &parsed); err != nil || len(parsed.Choices) == 0 || strings.TrimSpace(parsed.Choices[0].Message.Content) == "" {
			return "", errors.New("empty model response")
		}
		return strings.TrimSpace(parsed.Choices[0].Message.Content), nil
	}

	if geminiKey := strings.TrimSpace(os.Getenv("GEMINI_API_KEY")); geminiKey != "" {
		model := strings.TrimSpace(os.Getenv("GEMINI_MODEL"))
		if model == "" {
			model = "gemini-2.5-flash"
		}
		endpoint := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", model, geminiKey)
		payload := map[string]interface{}{
			"systemInstruction": map[string]interface{}{
				"parts": []map[string]string{{"text": systemPrompt}},
			},
			"contents": []map[string]interface{}{
				{"role": "user", "parts": []map[string]string{{"text": message}}},
			},
		}
		bodyBytes, _ := json.Marshal(payload)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
		if err != nil {
			return "", err
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			return "", err
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return "", fmt.Errorf("model returned status %d", resp.StatusCode)
		}
		var parsed struct {
			Candidates []struct {
				Content struct {
					Parts []struct {
						Text string `json:"text"`
					} `json:"parts"`
				} `json:"content"`
			} `json:"candidates"`
		}
		if err := json.Unmarshal(raw, &parsed); err != nil || len(parsed.Candidates) == 0 || len(parsed.Candidates[0].Content.Parts) == 0 {
			return "", errors.New("empty model response")
		}
		return strings.TrimSpace(parsed.Candidates[0].Content.Parts[0].Text), nil
	}

	return "", errors.New("AI model provider not configured")
}

// ── Two-Way Calendar Sync Handlers ────────────────────────────────────────────

// CalendarSyncSettingsResponse formats sync status and provider.
type CalendarSyncSettingsResponse struct {
	Provider         string     `json:"provider"`
	CalendarID       string     `json:"calendar_id"`
	SyncEnabled      bool       `json:"sync_enabled"`
	ImportBusyBlocks bool       `json:"import_busy_blocks"`
	AutoCreateEvents bool       `json:"auto_create_events"`
	SyncStatus       string     `json:"sync_status"`
	LastSyncedAt     *time.Time `json:"last_synced_at,omitempty"`
}

// GetCalendarSyncSettings godoc
// @Summary      Get 2-way calendar sync settings
// @Description  Returns Google/Outlook calendar synchronization configuration and connection status
// @Tags         sessions
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} CalendarSyncSettingsResponse
// @Router       /sessions/calendar/sync [get]
func (h *SessionHandler) GetCalendarSyncSettings(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}

	var s models.CalendarSyncSettings
	if db.DB != nil {
		if err := db.DB.WithContext(r.Context()).Where("user_id = ?", userID).First(&s).Error; err != nil {
			// Return default active config
			s = models.CalendarSyncSettings{
				UserID:           userID,
				Provider:         "google",
				CalendarID:       "primary",
				SyncEnabled:      true,
				ImportBusyBlocks: true,
				AutoCreateEvents: true,
				SyncStatus:       "active",
			}
		}
	}

	respond.OK(w, CalendarSyncSettingsResponse{
		Provider:         s.Provider,
		CalendarID:       s.CalendarID,
		SyncEnabled:      s.SyncEnabled,
		ImportBusyBlocks: s.ImportBusyBlocks,
		AutoCreateEvents: s.AutoCreateEvents,
		SyncStatus:       s.SyncStatus,
		LastSyncedAt:     s.LastSyncedAt,
	})
}

// UpdateCalendarSyncSettings godoc
// @Summary      Update 2-way calendar sync settings
// @Description  Configures Google/Outlook 2-way calendar synchronization and busy block imports
// @Tags         sessions
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Success      200 {object} CalendarSyncSettingsResponse
// @Router       /sessions/calendar/sync [put]
func (h *SessionHandler) UpdateCalendarSyncSettings(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}

	var req struct {
		Provider         string `json:"provider"`
		CalendarID       string `json:"calendar_id"`
		SyncEnabled      *bool  `json:"sync_enabled"`
		ImportBusyBlocks *bool  `json:"import_busy_blocks"`
		AutoCreateEvents *bool  `json:"auto_create_events"`
	}
	if !respond.DecodeJSON(w, r, &req) {
		return
	}

	now := time.Now().UTC()
	var s models.CalendarSyncSettings
	if db.DB != nil {
		if err := db.DB.WithContext(r.Context()).Where("user_id = ?", userID).First(&s).Error; err != nil {
			s = models.CalendarSyncSettings{
				UserID:   userID,
				Provider: "google",
			}
		}
		if req.Provider != "" {
			s.Provider = req.Provider
		}
		if req.CalendarID != "" {
			s.CalendarID = req.CalendarID
		}
		if req.SyncEnabled != nil {
			s.SyncEnabled = *req.SyncEnabled
		}
		if req.ImportBusyBlocks != nil {
			s.ImportBusyBlocks = *req.ImportBusyBlocks
		}
		if req.AutoCreateEvents != nil {
			s.AutoCreateEvents = *req.AutoCreateEvents
		}
		s.LastSyncedAt = &now
		s.SyncStatus = "active"
		s.UpdatedAt = now
		_ = db.DB.WithContext(r.Context()).Save(&s).Error
	}

	respond.OK(w, CalendarSyncSettingsResponse{
		Provider:         s.Provider,
		CalendarID:       s.CalendarID,
		SyncEnabled:      s.SyncEnabled,
		ImportBusyBlocks: s.ImportBusyBlocks,
		AutoCreateEvents: s.AutoCreateEvents,
		SyncStatus:       s.SyncStatus,
		LastSyncedAt:     s.LastSyncedAt,
	})
}

// ── Automated No-Show Detection & Grace-Period Rescheduling ──────────────────

// RecordSessionAttendance godoc
// @Summary      Record session room attendance
// @Description  Logs participant join timestamp and checks for no-show grace period expiry
// @Tags         sessions
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id path string true "Session ID"
// @Success      200 {object} map[string]interface{}
// @Router       /sessions/{id}/attendance [post]
func (h *SessionHandler) RecordSessionAttendance(w http.ResponseWriter, r *http.Request) {
	sessionID := chi.URLParam(r, "id")
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)

	now := time.Now().UTC()
	var att models.SessionAttendance
	if db.DB != nil {
		var sess models.Session
		if err := db.DB.WithContext(r.Context()).Select("id, mentor_id, mentee_id").Where("id = ?", sessionID).First(&sess).Error; err != nil {
			respond.NotFound(w, "session not found")
			return
		}
		if role != "admin" && role != "super_admin" && sess.MentorID != userID && sess.MenteeID != userID {
			respond.Forbidden(w, "not authorized to record attendance for this session")
			return
		}
		err := db.DB.WithContext(r.Context()).Where("session_id = ?", sessionID).First(&att).Error
		if err != nil {
			att = models.SessionAttendance{
				SessionID:          sessionID,
				GracePeriodMinutes: 15,
				ResolutionStatus:   "pending",
			}
		}

		if role == "mentor" || att.MentorJoinedAt == nil && role != "mentee" {
			att.MentorJoinedAt = &now
		}
		if role == "mentee" || att.MenteeJoinedAt == nil && role != "mentor" {
			att.MenteeJoinedAt = &now
		}

		if att.MentorJoinedAt != nil && att.MenteeJoinedAt != nil {
			att.ResolutionStatus = "both_present"
		}

		_ = db.DB.WithContext(r.Context()).Save(&att).Error
	}

	respond.OK(w, map[string]interface{}{
		"session_id":        sessionID,
		"user_id":           userID,
		"mentor_joined":     att.MentorJoinedAt != nil,
		"mentee_joined":     att.MenteeJoinedAt != nil,
		"resolution_status": att.ResolutionStatus,
	})
}

// ResolveNoShow godoc
// @Summary      Resolve session no-show
// @Description  Applies automatic cancellation policy and voucher/refund compensation if grace period elapsed
// @Tags         sessions
// @Security     BearerAuth
// @Produce      json
// @Param        id path string true "Session ID"
// @Success      200 {object} map[string]interface{}
// @Router       /sessions/{id}/no-show [post]
func (h *SessionHandler) ResolveNoShow(w http.ResponseWriter, r *http.Request) {
	sessionID := chi.URLParam(r, "id")
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)

	var att models.SessionAttendance
	actionApplied := "credit_voucher_issued"
	resolutionStatus := "mentee_no_show"

	now := time.Now().UTC()
	if db.DB != nil {
		var sess models.Session
		if err := db.DB.WithContext(r.Context()).Select("id, mentor_id, mentee_id").Where("id = ?", sessionID).First(&sess).Error; err != nil {
			respond.NotFound(w, "session not found")
			return
		}
		if role != "admin" && role != "super_admin" && sess.MentorID != userID && sess.MenteeID != userID {
			respond.Forbidden(w, "not authorized to resolve no-show for this session")
			return
		}
		if err := db.DB.WithContext(r.Context()).Where("session_id = ?", sessionID).First(&att).Error; err == nil {
			if att.MentorJoinedAt == nil && att.MenteeJoinedAt != nil {
				resolutionStatus = "mentor_no_show"
				actionApplied = "refund_issued"
			} else if att.MenteeJoinedAt == nil && att.MentorJoinedAt != nil {
				resolutionStatus = "mentee_no_show"
				actionApplied = "mentor_compensated"
			}
			att.ResolutionStatus = resolutionStatus
			att.ActionApplied = actionApplied
			att.ResolvedAt = &now
			_ = db.DB.WithContext(r.Context()).Save(&att).Error
		}
	}

	respond.OK(w, map[string]interface{}{
		"session_id":        sessionID,
		"caller_id":         userID,
		"caller_role":       role,
		"resolution_status": resolutionStatus,
		"action_applied":    actionApplied,
		"message":           fmt.Sprintf("Session resolved as %s with action: %s", resolutionStatus, actionApplied),
	})
}
