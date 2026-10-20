package http

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"promentor/internal/session/domain"
	"promentor/pkg/middleware"
	"promentor/pkg/respond"
	"promentor/pkg/sandbox"

	"github.com/go-chi/chi/v5"
)

// SessionHandler handles HTTP requests for the session domain.
type SessionHandler struct {
	SUsecase domain.SessionUsecase
}

func NewSessionHandler(su domain.SessionUsecase) *SessionHandler {
	return &SessionHandler{SUsecase: su}
}

// SetAvailability godoc
// @Summary      Set mentor availability
// @Description  Creates or updates a recurring availability slot for the authenticated mentor
// @Tags         sessions
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      domain.SetAvailabilityRequest  true  "Availability slot"
// @Success      201   {object}  map[string]interface{}
// @Failure      400   {object}  map[string]string
// @Router       /sessions/availability [post]
func parseTimeString(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", nil
	}
	formats := []string{
		"15:04:05",
		"15:04",
		"3:04 PM",
		"03:04 PM",
		"3:04PM",
		"03:04PM",
		"3 PM",
		"3PM",
	}
	for _, f := range formats {
		if t, err := time.Parse(f, s); err == nil {
			return t.Format("15:04"), nil
		}
	}
	return s, errors.New("invalid time format")
}

func (h *SessionHandler) SetAvailability(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)
	if role != "mentor" && role != "admin" {
		respond.Forbidden(w, "only mentors can set availability")
		return
	}

	var req domain.SetAvailabilityRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	if req.DayOfWeek < 0 || req.DayOfWeek > 6 {
		respond.BadRequest(w, "day_of_week must be between 0 (Sunday) and 6 (Saturday)")
		return
	}

	// Deletion / Inactive day
	if (req.Active != nil && !*req.Active) || (len(req.Slots) == 0 && req.StartTime == "" && req.EndTime == "") {
		delReq := domain.SetAvailabilityRequest{DayOfWeek: req.DayOfWeek}
		_, err := h.SUsecase.SetAvailability(r.Context(), userID, &delReq)
		if err != nil {
			respond.BadRequest(w, err.Error())
			return
		}
		respond.OK(w, map[string]interface{}{"status": "cleared", "day_of_week": req.DayOfWeek})
		return
	}

	if len(req.Slots) > 0 {
		var validSlots []domain.AvailabilitySlot
		for _, s := range req.Slots {
			st, err1 := parseTimeString(s.StartTime)
			et, err2 := parseTimeString(s.EndTime)
			if err1 != nil || err2 != nil || st == "" || et == "" || st >= et {
				continue
			}
			validSlots = append(validSlots, domain.AvailabilitySlot{
				StartTime: st,
				EndTime:   et,
			})
		}
		if len(validSlots) == 0 {
			respond.BadRequest(w, "valid start_time and end_time are required (start_time must be before end_time)")
			return
		}
		req.Slots = validSlots
		req.StartTime = validSlots[0].StartTime
		req.EndTime = validSlots[0].EndTime
	} else {
		st, err1 := parseTimeString(req.StartTime)
		et, err2 := parseTimeString(req.EndTime)
		if err1 != nil || err2 != nil || st == "" || et == "" || st >= et {
			respond.BadRequest(w, "valid start_time and end_time are required (start_time must be before end_time)")
			return
		}
		req.StartTime = st
		req.EndTime = et
	}

	a, err := h.SUsecase.SetAvailability(r.Context(), userID, &req)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.Created(w, a)
}

// GetAvailability godoc
// @Summary      Get mentor availability
// @Description  Returns all availability slots for a given mentor
// @Tags         sessions
// @Security     BearerAuth
// @Produce      json
// @Param        mentorID  path      string  true  "Mentor ID"
// @Success      200       {object}  map[string]interface{}
// @Router       /sessions/availability [get]
func (h *SessionHandler) GetAvailability(w http.ResponseWriter, r *http.Request) {
	mentorID := chi.URLParam(r, "mentorID")
	if mentorID == "" {
		mentorID = r.URL.Query().Get("mentor_id")
	}
	if mentorID == "" {
		if uid, ok := middleware.UserIDFromCtx(r); ok {
			mentorID = uid
		}
	}
	availabilities, err := h.SUsecase.GetAvailability(r.Context(), mentorID)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, availabilities)
}

// BookSession godoc
// @Summary      Book a session
// @Description  Creates a new mentoring session booking
// @Tags         sessions
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      domain.BookSessionRequest  true  "Session details"
// @Success      201   {object}  map[string]interface{}
// @Failure      400   {object}  map[string]string
// @Router       /sessions [post]
func (h *SessionHandler) BookSession(w http.ResponseWriter, r *http.Request) {
	menteeID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}

	var req domain.BookSessionRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	if req.MentorID == "" {
		respond.BadRequest(w, "mentor_id is required")
		return
	}
	if req.SessionDate == "" {
		respond.BadRequest(w, "session_date is required (YYYY-MM-DD)")
		return
	}
	if req.StartTime == "" || req.EndTime == "" {
		respond.BadRequest(w, "start_time and end_time are required")
		return
	}

	s, err := h.SUsecase.BookSession(r.Context(), menteeID, "", &req)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.Created(w, s)
}

// BookRecurringSeries godoc
// @Summary      Book a recurring session series
// @Description  Creates a recurring series of sessions with a mentor
// @Tags         sessions
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      domain.BookRecurringRequest  true  "Recurring booking details"
// @Success      201   {object}  map[string]interface{}
// @Failure      400   {object}  map[string]string
// @Router       /sessions/recurring [post]
func (h *SessionHandler) BookRecurringSeries(w http.ResponseWriter, r *http.Request) {
	menteeID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}

	var req domain.BookRecurringRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	if req.MentorID == "" || req.TotalWeeks <= 0 {
		respond.BadRequest(w, "mentor_id and valid total_weeks are required")
		return
	}

	series, sessions, err := h.SUsecase.BookRecurringSeries(r.Context(), menteeID, "", &req)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.Created(w, map[string]interface{}{
		"series":   series,
		"sessions": sessions,
	})
}

// JoinGroupSession godoc
// @Summary      Join a group session
// @Description  Adds the authenticated user as a participant in a group session
// @Tags         sessions
// @Security     BearerAuth
// @Produce      json
// @Param        id  path      string  true  "Session ID"
// @Success      200 {object}  map[string]string
// @Failure      400 {object}  map[string]string
// @Router       /sessions/{id}/join [post]
func (h *SessionHandler) JoinGroupSession(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	sessionID := chi.URLParam(r, "id")
	if err := h.SUsecase.JoinGroupSession(r.Context(), sessionID, userID); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, map[string]string{"message": "successfully joined session"})
}

// GetSessionParticipants godoc
// @Summary      Get session participants
// @Description  Returns all participants in a group session
// @Tags         sessions
// @Security     BearerAuth
// @Produce      json
// @Param        id  path      string  true  "Session ID"
// @Success      200 {object}  map[string]interface{}
// @Router       /sessions/{id}/participants [get]
func (h *SessionHandler) GetSessionParticipants(w http.ResponseWriter, r *http.Request) {
	sessionID := chi.URLParam(r, "id")
	participants, err := h.SUsecase.GetSessionParticipants(r.Context(), sessionID)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, participants)
}

func (h *SessionHandler) GetSessions(w http.ResponseWriter, r *http.Request) {
	h.GetUserSessions(w, r)
}

func (h *SessionHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	h.UpdateSessionStatus(w, r)
}

func (h *SessionHandler) Reschedule(w http.ResponseWriter, r *http.Request) {
	h.RescheduleSession(w, r)
}

// GetSessionByID godoc
// @Summary      Get session by ID
// @Description  Returns details of a specific mentorship session
// @Tags         sessions
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      string true "Session ID"
// @Success      200  {object}  domain.Session
// @Failure      404  {object}  map[string]string
// @Router       /sessions/{id} [get]
func (h *SessionHandler) GetSessionByID(w http.ResponseWriter, r *http.Request) {
	sessionID := chi.URLParam(r, "id")
	if sessionID == "" {
		respond.BadRequest(w, "session ID is required")
		return
	}
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)

	sess, err := h.SUsecase.GetSessionByID(r.Context(), sessionID, userID, role)
	if err != nil {
		if err == domain.ErrSessionForbidden {
			respond.Forbidden(w, "access denied to session")
			return
		}
		respond.NotFound(w, "session not found")
		return
	}
	respond.OK(w, sess)
}

// GetUserSessions godoc
// @Summary      List my sessions
// @Description  Returns paginated sessions for the authenticated user
// @Tags         sessions
// @Security     BearerAuth
// @Produce      json
// @Param        limit   query     int  false  "Page size (default 20)"
// @Param        offset  query     int  false  "Page offset"
// @Success      200     {object}  map[string]interface{}
// @Router       /sessions/my [get]
func (h *SessionHandler) GetUserSessions(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)
	if qRole := r.URL.Query().Get("role"); qRole != "" {
		role = qRole
	}

	limit := 20
	if l := r.URL.Query().Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 {
			limit = v
		}
	}
	offset := 0
	if o := r.URL.Query().Get("offset"); o != "" {
		if v, err := strconv.Atoi(o); err == nil && v >= 0 {
			offset = v
		}
	}

	opts := domain.ListOptions{Limit: limit, Offset: offset}
	sessions, err := h.SUsecase.GetUserSessions(r.Context(), userID, role, opts)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, sessions)
}

// UpdateSessionStatus godoc
// @Summary      Update session status
// @Description  Marks a session as completed or cancelled
// @Tags         sessions
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id    path      string                          true  "Session ID"
// @Param        body  body      domain.UpdateSessionStatusRequest true "Status update"
// @Success      200   {object}  map[string]interface{}
// @Failure      400   {object}  map[string]string
// @Router       /sessions/{id}/status [patch]
func (h *SessionHandler) UpdateSessionStatus(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)
	sessionID := chi.URLParam(r, "id")

	var req domain.UpdateSessionStatusRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	if req.Status != "completed" && req.Status != "cancelled" {
		respond.BadRequest(w, "status must be 'completed' or 'cancelled'")
		return
	}

	updated, err := h.SUsecase.UpdateSessionStatus(r.Context(), sessionID, userID, role, &req)
	if err != nil {
		if errors.Is(err, domain.ErrSessionNotFound) {
			respond.NotFound(w, "session not found")
			return
		}
		if errors.Is(err, domain.ErrSessionForbidden) {
			respond.Forbidden(w, err.Error())
			return
		}
		if errors.Is(err, domain.ErrInvalidStatus) {
			respond.BadRequest(w, err.Error())
			return
		}
		respond.InternalError(w)
		return
	}
	respond.OK(w, updated)
}

// RescheduleSession godoc
// @Summary      Reschedule a session
// @Description  Moves a session to a new date and time
// @Tags         sessions
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id    path      string                          true  "Session ID"
// @Param        body  body      domain.RescheduleSessionRequest true  "New schedule"
// @Success      200   {object}  map[string]interface{}
// @Failure      400   {object}  map[string]string
// @Router       /sessions/{id}/reschedule [post]
func (h *SessionHandler) RescheduleSession(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)
	sessionID := chi.URLParam(r, "id")

	var req domain.RescheduleSessionRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	if req.NewSessionDate == "" || req.NewStartTime == "" || req.NewEndTime == "" {
		respond.BadRequest(w, "new_session_date, new_start_time, and new_end_time are required")
		return
	}

	newSession, err := h.SUsecase.RescheduleSession(r.Context(), sessionID, userID, role, &req)
	if err != nil {
		if errors.Is(err, domain.ErrSessionNotFound) {
			respond.NotFound(w, "session not found")
			return
		}
		if errors.Is(err, domain.ErrSessionForbidden) {
			respond.Forbidden(w, err.Error())
			return
		}
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, newSession)
}

// GetCalendarICS godoc
// @Summary      Export session as ICS
// @Description  Returns an iCalendar (.ics) file for the given session
// @Tags         sessions
// @Security     BearerAuth
// @Produce      text/calendar
// @Param        id  path      string  true  "Session ID"
// @Success      200 {string}  string  "ICS file"
// @Failure      404 {object}  map[string]string
// @Router       /sessions/{id}/calendar.ics [get]
func (h *SessionHandler) GetCalendarICS(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)
	sessionID := chi.URLParam(r, "id")

	ics, err := h.SUsecase.GetCalendarICS(r.Context(), sessionID, userID, role)
	if err != nil {
		if errors.Is(err, domain.ErrSessionNotFound) {
			respond.NotFound(w, "session not found")
			return
		}
		if errors.Is(err, domain.ErrSessionForbidden) {
			respond.Forbidden(w, err.Error())
			return
		}
		respond.InternalError(w)
		return
	}

	w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=session-%s.ics", sessionID))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(ics))
}

// SavePrework godoc
// @Summary      Save session prework
// @Description  Saves prework notes/resources for a session
// @Tags         sessions
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id    path      string                  true  "Session ID"
// @Param        body  body      domain.SavePreworkRequest true  "Prework data"
// @Success      200   {object}  map[string]interface{}
// @Router       /sessions/{id}/prework [post]
func (h *SessionHandler) SavePrework(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	sessionID := chi.URLParam(r, "id")
	var req domain.SavePreworkRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	p, err := h.SUsecase.SavePrework(r.Context(), sessionID, userID, &req)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, p)
}

// GetPrework godoc
// @Summary      Get session prework
// @Description  Returns prework for the given session
// @Tags         sessions
// @Security     BearerAuth
// @Produce      json
// @Param        id  path      string  true  "Session ID"
// @Success      200 {object}  map[string]interface{}
// @Router       /sessions/{id}/prework [get]
func (h *SessionHandler) GetPrework(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	sessionID := chi.URLParam(r, "id")
	p, err := h.SUsecase.GetPrework(r.Context(), sessionID, userID)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, p)
}

// SetGoals godoc
// @Summary      Set session goals
// @Description  Creates or replaces goals for a session
// @Tags         sessions
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id    path      string                true  "Session ID"
// @Param        body  body      domain.SetGoalsRequest true  "Goals list"
// @Success      200   {object}  map[string]interface{}
// @Router       /sessions/{id}/goals [post]
func (h *SessionHandler) SetGoals(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	sessionID := chi.URLParam(r, "id")
	var req domain.SetGoalsRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	goals, err := h.SUsecase.SetGoals(r.Context(), sessionID, userID, &req)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, goals)
}

// GetGoals godoc
// @Summary      Get session goals
// @Description  Returns the goals list for a session
// @Tags         sessions
// @Security     BearerAuth
// @Produce      json
// @Param        id  path      string  true  "Session ID"
// @Success      200 {object}  map[string]interface{}
// @Router       /sessions/{id}/goals [get]
func (h *SessionHandler) GetGoals(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	sessionID := chi.URLParam(r, "id")
	goals, err := h.SUsecase.GetGoals(r.Context(), sessionID, userID)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, goals)
}

// ScoreGoal godoc
// @Summary      Score a session goal
// @Description  Records a score for a specific goal in a session
// @Tags         sessions
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id      path      string                true  "Session ID"
// @Param        goalID  path      string                true  "Goal ID"
// @Param        body    body      domain.ScoreGoalRequest true "Score"
// @Success      200     {object}  map[string]string
// @Router       /sessions/{id}/goals/{goalID}/score [post]
func (h *SessionHandler) ScoreGoal(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)
	sessionID := chi.URLParam(r, "id")
	goalID := chi.URLParam(r, "goalID")

	var req domain.ScoreGoalRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	if err := h.SUsecase.ScoreGoal(r.Context(), sessionID, goalID, userID, role, &req); err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, map[string]string{"message": "goal scored successfully"})
}

// SaveNote godoc
// @Summary      Save session note
// @Description  Creates a new note for a session
// @Tags         sessions
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id    path      string               true  "Session ID"
// @Param        body  body      domain.SaveNoteRequest true  "Note content"
// @Success      201   {object}  map[string]interface{}
// @Router       /sessions/{id}/notes [post]
func (h *SessionHandler) SaveNote(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	sessionID := chi.URLParam(r, "id")
	var req domain.SaveNoteRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	note, err := h.SUsecase.SaveNote(r.Context(), sessionID, userID, &req)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.Created(w, note)
}

// GetNotes godoc
// @Summary      Get session notes
// @Description  Returns all notes for a session
// @Tags         sessions
// @Security     BearerAuth
// @Produce      json
// @Param        id  path      string  true  "Session ID"
// @Success      200 {object}  map[string]interface{}
// @Router       /sessions/{id}/notes [get]
func (h *SessionHandler) GetNotes(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	sessionID := chi.URLParam(r, "id")
	notes, err := h.SUsecase.GetNotes(r.Context(), sessionID, userID)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, notes)
}

// GetSessionKeyMoments godoc
// @Summary      Get key moments
// @Description  Returns AI-extracted key moments from a session (vector-powered)
// @Tags         sessions
// @Security     BearerAuth
// @Produce      json
// @Param        id  path      string  true  "Session ID"
// @Success      200 {object}  map[string]interface{}
// @Router       /sessions/{id}/key-moments [get]
func (h *SessionHandler) GetSessionKeyMoments(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	sessionID := chi.URLParam(r, "id")
	moments, err := h.SUsecase.GetSessionKeyMoments(r.Context(), sessionID, userID)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, map[string]interface{}{
		"session_id":  sessionID,
		"key_moments": moments,
	})
}

// SearchSessionNotes godoc
// @Summary      Semantic search session notes
// @Description  Full-text and vector search across notes for a session
// @Tags         sessions
// @Security     BearerAuth
// @Produce      json
// @Param        id  path      string  true   "Session ID"
// @Param        q   query     string  false  "Search query"
// @Success      200 {object}  map[string]interface{}
// @Router       /sessions/{id}/notes/search [get]
func (h *SessionHandler) SearchSessionNotes(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	sessionID := chi.URLParam(r, "id")
	q := r.URL.Query().Get("q")
	results, err := h.SUsecase.SearchSessionNotes(r.Context(), sessionID, userID, q)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, map[string]interface{}{
		"session_id": sessionID,
		"results":    results,
	})
}

// SetCancellationPolicy godoc
// @Summary      Set cancellation policy
// @Description  Creates or updates the mentor's cancellation and refund policy
// @Tags         sessions
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      domain.SetCancellationPolicyRequest  true  "Policy details"
// @Success      200   {object}  map[string]interface{}
// @Router       /sessions/cancellation-policy [post]
func (h *SessionHandler) SetCancellationPolicy(w http.ResponseWriter, r *http.Request) {
	mentorID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	var req domain.SetCancellationPolicyRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	policy, err := h.SUsecase.SetCancellationPolicy(r.Context(), mentorID, &req)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, policy)
}

// GetCancellationPolicy godoc
// @Summary      Get mentor cancellation policy
// @Description  Returns a mentor's cancellation policy
// @Tags         sessions
// @Security     BearerAuth
// @Produce      json
// @Param        mentorID  path      string  true  "Mentor ID"
// @Success      200       {object}  map[string]interface{}
// @Router       /sessions/cancellation-policy/{mentorID} [get]
func (h *SessionHandler) GetCancellationPolicy(w http.ResponseWriter, r *http.Request) {
	mentorID := chi.URLParam(r, "mentorID")
	policy, err := h.SUsecase.GetCancellationPolicy(r.Context(), mentorID)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, policy)
}

// SubmitQuickFeedback godoc
// @Summary      Submit quick feedback
// @Description  Records an emoji/star quick-feedback after a session
// @Tags         sessions
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id    path      string                       true  "Session ID"
// @Param        body  body      domain.QuickFeedbackRequest  true  "Feedback payload"
// @Success      201   {object}  map[string]string
// @Router       /sessions/{id}/quick-feedback [post]
func (h *SessionHandler) SubmitQuickFeedback(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	sessionID := chi.URLParam(r, "id")
	var req domain.QuickFeedbackRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	if err := h.SUsecase.SubmitQuickFeedback(r.Context(), sessionID, userID, &req); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.Created(w, map[string]string{"message": "feedback submitted"})
}

// GetQuickFeedback godoc
// @Summary      Get quick feedback
// @Description  Returns all quick-feedback entries for a session
// @Tags         sessions
// @Security     BearerAuth
// @Produce      json
// @Param        id  path      string  true  "Session ID"
// @Success      200 {object}  map[string]interface{}
// @Router       /sessions/{id}/quick-feedback [get]
func (h *SessionHandler) GetQuickFeedback(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	sessionID := chi.URLParam(r, "id")
	list, err := h.SUsecase.GetQuickFeedback(r.Context(), sessionID, userID)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, list)
}

// SaveAgenda godoc
// @Summary      Create or update session agenda
// @Description  Creates a structured milestone agenda with timed topics for a mentorship session
// @Tags         sessions
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id   path     string                     true "Session ID"
// @Param        body body     domain.CreateAgendaRequest true "Agenda payload"
// @Success      200  {object} domain.AgendaDTO
// @Router       /sessions/{id}/agenda [post]
func (h *SessionHandler) SaveAgenda(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)
	sessionID := chi.URLParam(r, "id")
	var req domain.CreateAgendaRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	agenda, err := h.SUsecase.SaveAgenda(r.Context(), sessionID, userID, role, &req)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, agenda)
}

// GetAgenda godoc
// @Summary      Get session agenda
// @Description  Returns the structured agenda and milestone progress for a session
// @Tags         sessions
// @Security     BearerAuth
// @Produce      json
// @Param        id  path     string true "Session ID"
// @Success      200 {object} domain.AgendaDTO
// @Router       /sessions/{id}/agenda [get]
func (h *SessionHandler) GetAgenda(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)
	sessionID := chi.URLParam(r, "id")
	agenda, err := h.SUsecase.GetAgenda(r.Context(), sessionID, userID, role)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	if agenda == nil {
		respond.OK(w, map[string]interface{}{"message": "no agenda set for this session"})
		return
	}
	respond.OK(w, agenda)
}

// CompleteAgendaItem godoc
// @Summary      Toggle agenda milestone item
// @Description  Marks a session agenda item as completed or pending
// @Tags         sessions
// @Security     BearerAuth
// @Produce      json
// @Param        id     path     string true "Session ID"
// @Param        itemID path     string true "Agenda Item ID"
// @Param        status query    bool   false "Completed status"
// @Success      200    {object} map[string]string
// @Router       /sessions/{id}/agenda/{itemID}/complete [patch]
func (h *SessionHandler) CompleteAgendaItem(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)
	sessionID := chi.URLParam(r, "id")
	itemID := chi.URLParam(r, "itemID")
	completed := r.URL.Query().Get("status") != "false"
	if err := h.SUsecase.CompleteAgendaItem(r.Context(), sessionID, itemID, userID, role, completed); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, map[string]string{"message": "agenda milestone updated"})
}

// SaveWorkspace godoc
// @Summary      Update collaborative workspace
// @Description  Saves live whiteboard strokes and code sandbox snippets during an active session
// @Tags         sessions
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id   path     string                        true "Session ID"
// @Param        body body     domain.UpdateWorkspaceRequest true "Workspace payload"
// @Success      200  {object} domain.WorkspaceDTO
// @Router       /sessions/{id}/workspace [put]
func (h *SessionHandler) SaveWorkspace(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)
	sessionID := chi.URLParam(r, "id")
	var req domain.UpdateWorkspaceRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	ws, err := h.SUsecase.SaveWorkspace(r.Context(), sessionID, userID, role, &req)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, ws)
}

// GetWorkspace godoc
// @Summary      Get collaborative workspace
// @Description  Returns latest code and whiteboard state for a session
// @Tags         sessions
// @Security     BearerAuth
// @Produce      json
// @Param        id  path     string true "Session ID"
// @Success      200 {object} domain.WorkspaceDTO
// @Router       /sessions/{id}/workspace [get]
func (h *SessionHandler) GetWorkspace(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)
	sessionID := chi.URLParam(r, "id")
	ws, err := h.SUsecase.GetWorkspace(r.Context(), sessionID, userID, role)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, ws)
}

// ExecuteCodeInWorkspace godoc
// @Summary      Execute sandboxed code snippet
// @Description  Runs a code snippet (Go, Python, JavaScript, SQL) in an isolated sandbox with resource bounds
// @Tags         sessions
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id   path     string                   true "Session ID"
// @Param        body body     sandbox.ExecutionRequest true "Execution payload"
// @Success      200  {object} sandbox.ExecutionResult
// @Router       /sessions/{id}/workspace/run [post]
func (h *SessionHandler) ExecuteCodeInWorkspace(w http.ResponseWriter, r *http.Request) {
	var req sandbox.ExecutionRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	res, err := sandbox.Execute(r.Context(), &req)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, res)
}

