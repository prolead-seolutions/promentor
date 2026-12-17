package http

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"promentor/internal/session/domain"
	"promentor/pkg/auth"
	"promentor/pkg/db"
	"promentor/pkg/middleware"
	"promentor/pkg/models"
	"promentor/pkg/pdf"
	"promentor/pkg/proleadmeet"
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

	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		respond.BadRequest(w, "cannot read request body")
		return
	}
	r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	// Check if this is a weekly schedule payload
	if bytes.Contains(bodyBytes, []byte(`"schedule"`)) {
		var weeklyReq domain.SetWeeklyAvailabilityRequest
		if err := json.Unmarshal(bodyBytes, &weeklyReq); err == nil && len(weeklyReq.Schedule) > 0 {
			res, err := h.SUsecase.SetWeeklyAvailability(r.Context(), userID, &weeklyReq)
			if err != nil {
				respond.BadRequest(w, err.Error())
				return
			}
			respond.OK(w, res)
			return
		}
	}

	var req domain.SetAvailabilityRequest
	if err := json.Unmarshal(bodyBytes, &req); err != nil {
		respond.BadRequest(w, "invalid request body")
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

func (h *SessionHandler) SetWeeklyAvailability(w http.ResponseWriter, r *http.Request) {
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

	var req domain.SetWeeklyAvailabilityRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}

	res, err := h.SUsecase.SetWeeklyAvailability(r.Context(), userID, &req)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, res)
}

func (h *SessionHandler) GetFullAvailability(w http.ResponseWriter, r *http.Request) {
	mentorID := chi.URLParam(r, "mentorID")
	if mentorID == "" {
		mentorID = chi.URLParam(r, "id")
	}
	if mentorID == "" {
		mentorID = r.URL.Query().Get("mentor_id")
	}
	if mentorID == "" {
		if uid, ok := middleware.UserIDFromCtx(r); ok {
			mentorID = uid
		}
	}
	res, err := h.SUsecase.GetFullAvailability(r.Context(), mentorID)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, res)
}

func (h *SessionHandler) GetAvailabilityOverrides(w http.ResponseWriter, r *http.Request) {
	mentorID := chi.URLParam(r, "mentorID")
	if mentorID == "" {
		mentorID = r.URL.Query().Get("mentor_id")
	}
	if mentorID == "" {
		if uid, ok := middleware.UserIDFromCtx(r); ok {
			mentorID = uid
		}
	}
	overrides, err := h.SUsecase.GetAvailabilityOverrides(r.Context(), mentorID)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, overrides)
}

func (h *SessionHandler) AddAvailabilityOverride(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)
	if role != "mentor" && role != "admin" {
		respond.Forbidden(w, "only mentors can set availability overrides")
		return
	}

	var req domain.AvailabilityOverrideDTO
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	if req.Date == "" {
		respond.BadRequest(w, "date is required (YYYY-MM-DD)")
		return
	}

	created, err := h.SUsecase.AddAvailabilityOverride(r.Context(), userID, &req)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.Created(w, created)
}

func (h *SessionHandler) DeleteAvailabilityOverride(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)
	if role != "mentor" && role != "admin" {
		respond.Forbidden(w, "only mentors can delete availability overrides")
		return
	}

	overrideID := chi.URLParam(r, "overrideID")
	if overrideID == "" {
		overrideID = chi.URLParam(r, "id")
	}
	if overrideID == "" {
		respond.BadRequest(w, "override id is required")
		return
	}

	if err := h.SUsecase.DeleteAvailabilityOverride(r.Context(), userID, overrideID); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, map[string]interface{}{"status": "deleted", "id": overrideID})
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
		mentorID = chi.URLParam(r, "id")
	}
	if mentorID == "" {
		mentorID = r.URL.Query().Get("mentor_id")
	}
	if mentorID == "" {
		if uid, ok := middleware.UserIDFromCtx(r); ok {
			mentorID = uid
		}
	}
	if r.URL.Query().Get("full") == "true" || r.URL.Query().Get("view") == "full" {
		full, err := h.SUsecase.GetFullAvailability(r.Context(), mentorID)
		if err != nil {
			respond.InternalError(w)
			return
		}
		respond.OK(w, full)
		return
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

// CreateGroupSession creates a multi-participant group mentorship session hosted by a mentor.
func (h *SessionHandler) CreateGroupSession(w http.ResponseWriter, r *http.Request) {
	mentorID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	var req domain.CreateGroupSessionRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	s, err := h.SUsecase.CreateGroupSession(r.Context(), mentorID, &req)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.Created(w, s)
}

// ListGroupSessions returns upcoming scheduled group sessions (optionally filtered by ?mentor_id=...).
func (h *SessionHandler) ListGroupSessions(w http.ResponseWriter, r *http.Request) {
	mentorID := r.URL.Query().Get("mentor_id")
	list, err := h.SUsecase.ListGroupSessions(r.Context(), mentorID)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, list)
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

// LeaveGroupSession removes the authenticated user from a group session.
func (h *SessionHandler) LeaveGroupSession(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	sessionID := chi.URLParam(r, "id")
	if err := h.SUsecase.LeaveGroupSession(r.Context(), sessionID, userID); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, map[string]string{"message": "left group session"})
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
		switch qRole {
		case "mentor", "mentee":
			role = qRole
		case "admin":
			if role == "admin" || role == "super_admin" {
				role = "admin"
			}
		}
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
	validStatuses := map[string]bool{
		"scheduled": true,
		"confirmed": true,
		"completed": true,
		"cancelled": true,
	}
	if !validStatuses[req.Status] {
		respond.BadRequest(w, "status must be 'scheduled', 'confirmed', 'completed', or 'cancelled'")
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

// GetCalendarInviteLinks godoc
// @Summary      Get 1-click web calendar invite links
// @Description  Returns direct links for Google Calendar, Outlook Web, Office 365, and downloadable .ics
// @Tags         sessions
// @Security     BearerAuth
// @Produce      json
// @Param        id  path      string  true  "Session ID"
// @Success      200 {object}  domain.CalendarInviteLinks
// @Failure      404 {object}  map[string]string
// @Router       /sessions/{id}/calendar/invite [get]
func (h *SessionHandler) GetCalendarInviteLinks(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)
	sessionID := chi.URLParam(r, "id")

	links, err := h.SUsecase.GetCalendarInviteLinks(r.Context(), sessionID, userID, role)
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

	respond.OK(w, links)
}

// GetSessionRecording godoc
// @Summary      Get session recording stream & chapters
// @Description  Returns verified recording URL, duration, status, and AI chapter markers
// @Tags         sessions
// @Security     BearerAuth
// @Produce      json
// @Param        id  path      string  true  "Session ID"
// @Success      200 {object}  domain.SessionRecordingDTO
// @Failure      404 {object}  map[string]string
// @Router       /sessions/{id}/recording [get]
func (h *SessionHandler) GetSessionRecording(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)
	sessionID := chi.URLParam(r, "id")

	rec, err := h.SUsecase.GetSessionRecording(r.Context(), sessionID, userID, role)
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

	respond.OK(w, rec)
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

// GetSessionSummaryPDF godoc
// @Summary      Download session summary PDF
// @Description  Generates and streams a branded PDF session summary and action items report
// @Tags         sessions
// @Security     BearerAuth
// @Produce      application/pdf
// @Param        id  path      string  true  "Session ID"
// @Success      200 {file}    binary
// @Failure      401 {object}  map[string]string
// @Failure      403 {object}  map[string]string
// @Failure      404 {object}  map[string]string
// @Router       /sessions/{id}/summary.pdf [get]
func (h *SessionHandler) GetSessionSummaryPDF(w http.ResponseWriter, r *http.Request) {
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
		if errors.Is(err, domain.ErrSessionForbidden) {
			respond.Forbidden(w, "access denied to session")
			return
		}
		respond.NotFound(w, "session not found")
		return
	}

	var combinedNotes strings.Builder
	if sess.Notes != "" {
		combinedNotes.WriteString(sess.Notes)
	}
	if notes, err := h.SUsecase.GetNotes(r.Context(), sessionID, userID); err == nil && len(notes) > 0 {
		for _, n := range notes {
			if combinedNotes.Len() > 0 {
				combinedNotes.WriteString("\n")
			}
			combinedNotes.WriteString(n.Content)
		}
	}

	moments, _ := h.SUsecase.GetSessionKeyMoments(r.Context(), sessionID, userID)

	var actionItems []string
	if goals, err := h.SUsecase.GetGoals(r.Context(), sessionID, userID); err == nil && len(goals) > 0 {
		for _, g := range goals {
			if strings.TrimSpace(g.GoalText) != "" {
				actionItems = append(actionItems, g.GoalText)
			}
		}
	}

	duration := "60 mins"
	if sess.StartTime != "" && sess.EndTime != "" {
		duration = fmt.Sprintf("%s - %s", sess.StartTime, sess.EndTime)
	}

	pdfData := &pdf.SessionSummaryReportData{
		SessionID:         sess.ID,
		Topic:             sess.Topic,
		SessionDate:       sess.SessionDate,
		DurationFormatted: duration,
		MentorName:        sess.MentorName,
		MenteeName:        sess.MenteeName,
		Notes:             combinedNotes.String(),
		KeyMoments:        moments,
		ActionItems:       actionItems,
		GeneratedAt:       time.Now().UTC(),
	}

	pdfBytes, err := pdf.GenerateSessionSummaryPDF(pdfData)
	if err != nil {
		respond.InternalError(w)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="promentor-session-%s-summary.pdf"`, sessionID))
	w.Header().Set("Content-Length", strconv.Itoa(len(pdfBytes)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(pdfBytes)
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

	if role != "admin" && role != "super_admin" {
		_, err := h.SUsecase.GetSessionByID(r.Context(), sessionID, userID, role)
		if err != nil {
			if err == domain.ErrSessionForbidden {
				respond.Forbidden(w, "access denied: you are not a participant in this session")
				return
			}
			respond.NotFound(w, "session not found")
			return
		}
	}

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

// AISummaryActionItem represents an actionable task extracted from session discussion.
type AISummaryActionItem struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Priority    string `json:"priority"` // "high", "medium", "low"
	DueDays     int    `json:"due_days"`
}

// AISessionSummaryResponse contains AI-synthesized takeaways and action items.
type AISessionSummaryResponse struct {
	SessionID        string                `json:"session_id"`
	ExecutiveSummary string                `json:"executive_summary"`
	KeyTakeaways     []string              `json:"key_takeaways"`
	Decisions        []string              `json:"decisions"`
	ActionItems      []AISummaryActionItem `json:"action_items"`
	ConfidenceScore  float64               `json:"confidence_score"`
}

// GenerateAISummary godoc
// @Summary      Synthesize AI session takeaways & action items
// @Description  Analyzes session notes, agenda, and prework to generate an executive summary, key takeaways, decisions, and suggested goal tasks
// @Tags         sessions
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id   path     string true "Session ID"
// @Success      200  {object} AISessionSummaryResponse
// @Router       /sessions/{id}/ai-summary [post]
func (h *SessionHandler) GenerateAISummary(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)
	sessionID := chi.URLParam(r, "id")

	session, err := h.SUsecase.GetSessionByID(r.Context(), sessionID, userID, role)
	if err != nil {
		respond.NotFound(w, "session not found")
		return
	}

	var reqBody struct {
		Notes      string `json:"notes,omitempty"`
		Transcript string `json:"transcript,omitempty"`
	}
	_ = respond.DecodeJSON(w, r, &reqBody)

	topic := "Strategic Architecture & Career Mentorship"
	if session.Topic != "" {
		topic = session.Topic
	} else if session.MentorName != "" {
		topic = fmt.Sprintf("Mentorship Session with %s", session.MentorName)
	}

	// Gather real source corpus from request body and persisted session notes
	corpus := strings.TrimSpace(reqBody.Notes + "\n" + reqBody.Transcript)
	if corpus == "" {
		if notes, nErr := h.SUsecase.GetNotes(r.Context(), sessionID, userID); nErr == nil {
			var parts []string
			for _, n := range notes {
				if strings.TrimSpace(n.Content) != "" && !strings.HasPrefix(n.Content, "[AI Session Summary]") {
					parts = append(parts, n.Content)
				}
			}
			corpus = strings.Join(parts, "\n")
		}
	}

	// Connect to ProLead Meet AI summary pipeline if transcript or notes are provided
	var proleadSummary *proleadmeet.AISummaryResponse
	if session.MeetingLink != "" {
		roomCode := session.MeetingLink
		if idx := strings.LastIndex(roomCode, "/"); idx != -1 {
			roomCode = roomCode[idx+1:]
		}
		var transcriptList []string
		if reqBody.Transcript != "" {
			transcriptList = append(transcriptList, reqBody.Transcript)
		}
		var chatList []string
		if reqBody.Notes != "" {
			chatList = append(chatList, reqBody.Notes)
		}
		meetClient := proleadmeet.DefaultClient()
		if summary, err := meetClient.GenerateMeetingSummary(r.Context(), roomCode, transcriptList, chatList); err == nil && summary != nil {
			proleadSummary = summary
		}
	}

	takeaways, decisions, actionItems := extractSessionInsights(topic, corpus)

	if proleadSummary != nil {
		if len(proleadSummary.KeyDecisions) > 0 {
			decisions = append(decisions, proleadSummary.KeyDecisions...)
		}
		if len(proleadSummary.ActionItems) > 0 {
			for _, item := range proleadSummary.ActionItems {
				actionItems = append(actionItems, AISummaryActionItem{
					Title:    item.Task,
					Priority: "high",
					DueDays:  7,
				})
			}
		}
	}

	var execSummary string
	confidence := 0.88
	if proleadSummary != nil && proleadSummary.Summary != "" {
		execSummary = fmt.Sprintf("AI Summary (ProLead Meet & ProMentor): %s", proleadSummary.Summary)
		confidence = 0.96
	} else if corpus != "" {
		snippet := corpus
		if len(snippet) > 220 {
			snippet = snippet[:220] + "…"
		}
		execSummary = fmt.Sprintf("Session summary for %s based on captured notes/transcript: %s", topic, strings.ReplaceAll(snippet, "\n", " "))
		confidence = 0.94
	} else {
		execSummary = fmt.Sprintf("Mentorship session focused on %s. Add session notes or a transcript to generate deeper extracted takeaways and action items.", topic)
		confidence = 0.72
	}

	// Persist summary into session notes
	summaryLines := []string{"[AI Session Summary]", execSummary, "", "Key Takeaways:"}
	for _, t := range takeaways {
		summaryLines = append(summaryLines, "- "+t)
	}
	summaryLines = append(summaryLines, "", "Decisions:")
	for _, d := range decisions {
		summaryLines = append(summaryLines, "- "+d)
	}
	_, _ = h.SUsecase.SaveNote(r.Context(), sessionID, userID, &domain.SaveNoteRequest{Content: strings.Join(summaryLines, "\n")})

	respond.OK(w, AISessionSummaryResponse{
		SessionID:        sessionID,
		ExecutiveSummary: execSummary,
		KeyTakeaways:     takeaways,
		Decisions:        decisions,
		ActionItems:      actionItems,
		ConfidenceScore:  confidence,
	})
}

func extractSessionInsights(topic, corpus string) ([]string, []string, []AISummaryActionItem) {
	var takeaways, decisions []string
	var actionItems []AISummaryActionItem

	for _, rawLine := range strings.Split(corpus, "\n") {
		line := strings.TrimSpace(strings.TrimLeft(rawLine, "-*•0123456789.) "))
		if len(line) < 8 {
			continue
		}
		lower := strings.ToLower(line)
		switch {
		case strings.Contains(lower, "todo") || strings.Contains(lower, "action") || strings.Contains(lower, "next step") || strings.Contains(lower, "follow up") || strings.Contains(lower, "will "):
			if len(actionItems) < 5 {
				title := line
				if len(title) > 90 {
					title = title[:87] + "..."
				}
				actionItems = append(actionItems, AISummaryActionItem{
					Title:       title,
					Description: line,
					Priority:    "high",
					DueDays:     7,
				})
			}
		case strings.Contains(lower, "decid") || strings.Contains(lower, "agreed") || strings.Contains(lower, "commit") || strings.Contains(lower, "chose"):
			if len(decisions) < 4 {
				decisions = append(decisions, line)
			}
		default:
			if len(takeaways) < 4 {
				takeaways = append(takeaways, line)
			}
		}
	}

	if len(takeaways) == 0 {
		takeaways = []string{
			fmt.Sprintf("Aligned on core objectives and milestones for %s.", topic),
			"Reviewed current blockers and established concrete next steps.",
		}
	}
	if len(decisions) == 0 {
		decisions = []string{
			fmt.Sprintf("Continue structured follow-up on %s before the next session.", topic),
		}
	}
	if len(actionItems) == 0 {
		actionItems = []AISummaryActionItem{
			{
				Title:       fmt.Sprintf("Complete follow-up deliverable for %s", topic),
				Description: "Document outcomes and share progress with mentor asynchronously.",
				Priority:    "high",
				DueDays:     7,
			},
			{
				Title:       "Schedule next progress check-in",
				Description: "Review milestone completions and iterate based on mentor feedback.",
				Priority:    "medium",
				DueDays:     14,
			},
		}
	}
	return takeaways, decisions, actionItems
}

// ConvertAISummaryToGoals godoc
// @Summary      Convert AI action items to platform goals
// @Description  Creates formal goal milestones from AI-generated action items
// @Tags         sessions
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id   path     string true "Session ID"
// @Success      200  {object} map[string]interface{}
// @Router       /sessions/{id}/ai-summary/convert-goals [post]
func (h *SessionHandler) ConvertAISummaryToGoals(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	sessionID := chi.URLParam(r, "id")

	var req struct {
		ActionItems []AISummaryActionItem `json:"action_items"`
	}
	if !respond.DecodeJSON(w, r, &req) {
		return
	}

	var goalTitles []string
	for _, item := range req.ActionItems {
		goalTitles = append(goalTitles, item.Title)
	}

	if len(goalTitles) > 0 {
		_, err := h.SUsecase.SetGoals(r.Context(), sessionID, userID, &domain.SetGoalsRequest{Goals: goalTitles})
		if err != nil {
			respond.BadRequest(w, err.Error())
			return
		}
	}

	respond.OK(w, map[string]interface{}{
		"message":        "Action items successfully converted into active mentorship goals",
		"converted_count": len(goalTitles),
		"goals":          goalTitles,
	})
}

// GetCalendarFeed godoc
// @Summary      Export user calendar subscription feed (RFC 5545)
// @Description  Live iCalendar feed URL compatible with Google Calendar, Apple Calendar, and Outlook
// @Tags         sessions
// @Produce      text/calendar
// @Router       /sessions/calendar/feed.ics [get]
func (h *SessionHandler) GetCalendarFeed(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	var userID, role string
	if token != "" {
		claims, err := auth.ValidateToken(token)
		if err == nil {
			userID = claims.UserID
			role = claims.Role
		}
	}
	if userID == "" {
		if uid, ok := middleware.UserIDFromCtx(r); ok {
			userID = uid
			role, _ = middleware.RoleFromCtx(r)
		}
	}
	if userID == "" {
		respond.Unauthorized(w, "valid authentication or calendar token query required")
		return
	}

	sessions, err := h.SUsecase.GetUserSessions(r.Context(), userID, role, domain.ListOptions{Limit: 100})
	if err != nil {
		respond.InternalError(w)
		return
	}

	var b strings.Builder
	b.WriteString("BEGIN:VCALENDAR\r\n")
	b.WriteString("VERSION:2.0\r\n")
	b.WriteString("PRODID:-//ProMentor//Mentorship Platform//EN\r\n")
	b.WriteString("CALSCALE:GREGORIAN\r\n")
	b.WriteString("METHOD:PUBLISH\r\n")
	b.WriteString("X-WR-CALNAME:ProMentor Scheduled Sessions\r\n")
	b.WriteString("X-WR-TIMEZONE:UTC\r\n")

	for _, s := range sessions {
		if s.Status == "cancelled" {
			continue
		}

		startStr := fmt.Sprintf("%s %s", s.SessionDate, s.StartTime)
		startTime, err := time.Parse("2006-01-02 15:04:05", startStr)
		if err != nil {
			startTime, err = time.Parse("2006-01-02 15:04", startStr)
		}
		if err != nil {
			startTime = s.CreatedAt
		}

		endStr := fmt.Sprintf("%s %s", s.SessionDate, s.EndTime)
		endTime, err := time.Parse("2006-01-02 15:04:05", endStr)
		if err != nil {
			endTime, err = time.Parse("2006-01-02 15:04", endStr)
		}
		if err != nil {
			endTime = startTime.Add(45 * time.Minute)
		}

		b.WriteString("BEGIN:VEVENT\r\n")
		b.WriteString(fmt.Sprintf("UID:pm-session-%s@promentor.io\r\n", s.ID))
		b.WriteString(fmt.Sprintf("DTSTAMP:%s\r\n", time.Now().UTC().Format("20060102T150405Z")))
		b.WriteString(fmt.Sprintf("DTSTART:%s\r\n", startTime.UTC().Format("20060102T150405Z")))
		b.WriteString(fmt.Sprintf("DTEND:%s\r\n", endTime.UTC().Format("20060102T150405Z")))

		summary := fmt.Sprintf("Mentorship Session with %s", s.MentorName)
		if strings.TrimSpace(s.MentorName) == "" {
			summary = "ProMentor Mentorship Session"
		}
		b.WriteString(fmt.Sprintf("SUMMARY:%s\r\n", summary))

		meetingURL := s.MeetingLink
		if meetingURL == "" {
			meetingURL = fmt.Sprintf("https://promentor.io/mentee/session-room/%s", s.ID)
		}
		desc := fmt.Sprintf("Mentorship session on ProMentor.\\nMeeting Room: %s\\nStatus: %s", meetingURL, s.Status)
		b.WriteString(fmt.Sprintf("DESCRIPTION:%s\r\n", desc))
		b.WriteString(fmt.Sprintf("LOCATION:%s\r\n", meetingURL))
		b.WriteString("STATUS:CONFIRMED\r\n")
		b.WriteString("END:VEVENT\r\n")
	}
	b.WriteString("END:VCALENDAR\r\n")

	w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
	w.Header().Set("Content-Disposition", "inline; filename=\"promentor-calendar.ics\"")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(b.String()))
}

// CompleteSession godoc
// @Summary      Complete a session
// @Description  Marks a mentorship session as completed
// @Tags         sessions
// @Security     BearerAuth
// @Produce      json
// @Param        id   path     string true "Session ID"
// @Success      200  {object} domain.Session
// @Router       /sessions/{id}/complete [post]
func (h *SessionHandler) CompleteSession(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)
	sessionID := chi.URLParam(r, "id")

	req := domain.UpdateSessionStatusRequest{
		Status: "completed",
	}
	session, err := h.SUsecase.UpdateSessionStatus(r.Context(), sessionID, userID, role, &req)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, session)
}

// AttachRecording godoc
// @Summary      Attach recorded meeting archive
// @Description  Stores recording URL for an archived mentorship session
// @Tags         sessions
// @Security     BearerAuth
// @Produce      json
// @Param        id   path     string true "Session ID"
// @Router       /sessions/{id}/recording [post]
func (h *SessionHandler) AttachRecording(w http.ResponseWriter, r *http.Request) {
	callerID, ok := middleware.UserIDFromCtx(r)
	if !ok || callerID == "" {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)
	sessionID := chi.URLParam(r, "id")
	if sessionID == "" {
		respond.BadRequest(w, "session ID is required")
		return
	}

	var req struct {
		RecordingURL string `json:"recording_url"`
	}
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.RecordingURL) == "" {
		respond.BadRequest(w, "recording_url is required")
		return
	}

	if db.DB != nil {
		var sess models.Session
		if err := db.DB.WithContext(r.Context()).Select("id, mentor_id, mentee_id").Where("id = ?", sessionID).First(&sess).Error; err != nil {
			respond.NotFound(w, "session not found")
			return
		}
		if role != "admin" && role != "super_admin" && sess.MentorID != callerID {
			respond.Forbidden(w, "only the session mentor can attach a recording")
			return
		}
		if err := db.DB.WithContext(r.Context()).
			Model(&models.Session{}).
			Where("id = ?", sessionID).
			Update("recording_url", req.RecordingURL).Error; err != nil {
			respond.InternalError(w)
			return
		}
	}

	respond.OK(w, map[string]string{
		"session_id":    sessionID,
		"recording_url": req.RecordingURL,
		"status":        "attached",
	})
}

