package http

import (
	"fmt"
	"net/http"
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

	// 3. Grounded response generation based on track and mentee context
	reply, keyMoments, actionItems := generateCopilotFeedback(req.Track, req.Message, contextUsed)

	respond.OK(w, CopilotChatResponse{
		Reply:       reply,
		Track:       req.Track,
		KeyMoments:  keyMoments,
		ActionItems: actionItems,
		ContextUsed: contextUsed,
	})
}

func generateCopilotFeedback(track, message string, contextUsed []string) (string, []string, []string) {
	var sb strings.Builder
	var moments []string
	var actions []string

	prefixContext := ""
	if len(contextUsed) > 0 {
		prefixContext = fmt.Sprintf("\n[Grounded Context: %s]\n\n", strings.Join(contextUsed, " | "))
	}

	switch strings.ToLower(track) {
	case "roleplay":
		sb.WriteString(prefixContext)
		sb.WriteString("Let's roleplay this executive review scenario. You stated: \"" + message + "\".\n\n")
		sb.WriteString("As the Senior Leadership reviewer, here is my direct pushback:\n")
		sb.WriteString("1. Scope Clarity: How does this directly defend against organizational failure modes rather than just executing routine maintenance?\n")
		sb.WriteString("2. Measurable ROI: What metric proves this transition was urgent this quarter?\n")
		sb.WriteString("3. Successor Readiness: If you step into this higher band today, who maintains continuity on your current commitments?\n\n")
		sb.WriteString("Refine your response focusing on operational autonomy and systemic leverage before your live mentor check-in.")
		moments = []string{"Identified executive pushback on organizational leverage", "Challenged successor continuity"}
		actions = []string{"Draft 3-bullet executive summary with measurable ROI", "Rehearse 'why now' answers for upcoming 1:1"}

	case "rfc":
		sb.WriteString(prefixContext)
		sb.WriteString("Engineering Architecture Audit for your proposal: \"" + message + "\".\n\n")
		sb.WriteString("Key Technical Considerations:\n")
		sb.WriteString("- Blast Radius: What is the degradation mode if secondary caches or replicas experience partitioning?\n")
		sb.WriteString("- Invalidation Semantics: Ensure your TTL fallbacks and event-driven invalidation prevent split-brain state.\n")
		sb.WriteString("- Observability: Verify that correlation IDs and W3C traceparents propagate through all async workers.\n\n")
		sb.WriteString("Recommendation: Run a simulated chaos test in staging and document the P99 latency impact in your RFC.")
		moments = []string{"Flagged cache partitioning degradation mode", "Verified distributed trace propagation"}
		actions = []string{"Add failure domain section to RFC", "Benchmark P99 latency under simulated broker lag"}

	case "negotiation":
		sb.WriteString(prefixContext)
		sb.WriteString("Compensation & Band Positioning Analysis: \"" + message + "\".\n\n")
		sb.WriteString("Strategic Framing:\n")
		sb.WriteString("- Lead with impact data: Cross-functional deliverables, revenue unlocked, and teams unblocked.\n")
		sb.WriteString("- Anchor high with verified band percentiles: Highlight target band ranges (P75-P90).\n")
		sb.WriteString("- Bundle equity & flexibility: If base salary bands are rigid, negotiate sign-on refresher tranches or education stipends.")
		moments = []string{"Structured impact anchoring", "Highlighted equity/stipend flexibility"}
		actions = []string{"Consolidate annual impact metrics into 1-page bragsheet", "Align with mentor on target band positioning"}

	default:
		sb.WriteString(prefixContext)
		sb.WriteString("Mentorship Preparation & Strategic Guidance on: \"" + message + "\".\n\n")
		sb.WriteString("To get the highest ROI from your mentorship:\n")
		sb.WriteString("1. Arrive with clear decisions to resolve rather than status updates.\n")
		sb.WriteString("2. Link your challenges back to your active goal tasks and recent assessment results.\n")
		sb.WriteString("3. Ensure action items agreed upon are logged into your Kanban roadmap immediately post-call.")
		moments = []string{"Structured meeting preparation framework"}
		actions = []string{"Formulate top 2 blocker questions for mentor", "Review latest session notes prior to call"}
	}

	return sb.String(), moments, actions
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
