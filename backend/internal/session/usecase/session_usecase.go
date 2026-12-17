package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	paymentDomain "promentor/internal/payment/domain"
	"promentor/internal/session/domain"
	"promentor/pkg/cache"
	"promentor/pkg/models"
	"promentor/pkg/proleadmeet"
	"promentor/pkg/stripe"
	"promentor/pkg/vector"
)

type sessionUsecase struct {
	repo        domain.SessionRepository
	paymentRepo paymentDomain.PaymentRepository
}

func NewSessionUsecase(r domain.SessionRepository, pr paymentDomain.PaymentRepository) domain.SessionUsecase {
	return &sessionUsecase{
		repo:        r,
		paymentRepo: pr,
	}
}

func (u *sessionUsecase) SetAvailability(ctx context.Context, mentorID string, req *domain.SetAvailabilityRequest) (*domain.Availability, error) {
	// Invalidate cache on availability update
	if c := cache.Default(); c != nil {
		_ = c.Delete(ctx, "mentor:avail:"+mentorID)
	}

	if len(req.Slots) > 0 {
		for _, s := range req.Slots {
			if s.StartTime >= s.EndTime {
				return nil, errors.New("start_time must be before end_time")
			}
		}
		if err := u.repo.SetDaySlots(ctx, mentorID, req.DayOfWeek, req.Slots); err != nil {
			return nil, err
		}
		return &domain.Availability{
			MentorID:  mentorID,
			DayOfWeek: req.DayOfWeek,
			StartTime: req.Slots[0].StartTime,
			EndTime:   req.Slots[0].EndTime,
		}, nil
	}

	if req.StartTime != "" && req.EndTime != "" && req.StartTime >= req.EndTime {
		return nil, errors.New("start_time must be before end_time")
	}

	a := &domain.Availability{
		MentorID:  mentorID,
		DayOfWeek: req.DayOfWeek,
		StartTime: req.StartTime,
		EndTime:   req.EndTime,
	}
	if err := u.repo.SetAvailability(ctx, a); err != nil {
		return nil, err
	}
	return a, nil
}

func (u *sessionUsecase) GetAvailability(ctx context.Context, mentorID string) ([]domain.Availability, error) {
	cacheKey := "mentor:avail:" + mentorID
	c := cache.Default()
	if c != nil {
		if cached, ok := c.Get(ctx, cacheKey); ok {
			var result []domain.Availability
			if err := json.Unmarshal([]byte(cached), &result); err == nil {
				return result, nil
			}
		}
	}

	avail, err := u.repo.GetAvailability(ctx, mentorID)
	if err != nil {
		return nil, err
	}

	if mentorTz, _ := u.repo.GetMentorTimezone(ctx, mentorID); mentorTz != "" {
		for i := range avail {
			avail[i].Timezone = mentorTz
		}
	}

	if c != nil && len(avail) > 0 {
		if data, err := json.Marshal(avail); err == nil {
			_ = c.Set(ctx, cacheKey, string(data), 60*time.Second)
		}
	}

	return avail, nil
}

func (u *sessionUsecase) SetWeeklyAvailability(ctx context.Context, mentorID string, req *domain.SetWeeklyAvailabilityRequest) (*domain.FullAvailabilityResponse, error) {
	if c := cache.Default(); c != nil {
		_ = c.Delete(ctx, "mentor:avail:"+mentorID)
	}
	if err := u.repo.SetWeeklyAvailability(ctx, mentorID, req); err != nil {
		return nil, err
	}
	return u.repo.GetFullAvailability(ctx, mentorID)
}

func (u *sessionUsecase) GetFullAvailability(ctx context.Context, mentorID string) (*domain.FullAvailabilityResponse, error) {
	return u.repo.GetFullAvailability(ctx, mentorID)
}

func (u *sessionUsecase) GetAvailabilityOverrides(ctx context.Context, mentorID string) ([]domain.AvailabilityOverrideDTO, error) {
	return u.repo.GetAvailabilityOverrides(ctx, mentorID)
}

func (u *sessionUsecase) AddAvailabilityOverride(ctx context.Context, mentorID string, override *domain.AvailabilityOverrideDTO) (*domain.AvailabilityOverrideDTO, error) {
	if override.Date == "" {
		return nil, errors.New("date is required (YYYY-MM-DD)")
	}
	return u.repo.AddAvailabilityOverride(ctx, mentorID, override)
}

func (u *sessionUsecase) DeleteAvailabilityOverride(ctx context.Context, mentorID, overrideID string) error {
	return u.repo.DeleteAvailabilityOverride(ctx, mentorID, overrideID)
}

func (u *sessionUsecase) BookSession(ctx context.Context, menteeID, userTier string, req *domain.BookSessionRequest) (*domain.Session, error) {
	if menteeID == req.MentorID {
		return nil, errors.New("cannot book a session with yourself")
	}

	if req.StartTime >= req.EndTime {
		return nil, errors.New("start_time must be before end_time")
	}

	if req.UsePackageCredit {
		if err := u.repo.DeductPackageCredit(ctx, menteeID, req.MentorID); err != nil {
			return nil, err
		}
	}

	parsedDate, err := time.Parse("2006-01-02", req.SessionDate)
	if err != nil {
		return nil, errors.New("invalid session_date (format must be YYYY-MM-DD)")
	}

	today := time.Now().UTC().Truncate(24 * time.Hour)
	if parsedDate.Before(today) {
		return nil, errors.New("cannot book a session in the past")
	}

	dayOfWeek := int(parsedDate.Weekday())
	checkStartTime := req.StartTime
	checkEndTime := req.EndTime

	mentorTz, _ := u.repo.GetMentorTimezone(ctx, req.MentorID)
	reqTz := req.Timezone
	if reqTz == "" {
		reqTz = "UTC"
	}
	if mentorTz != "" && reqTz != "" && mentorTz != reqTz {
		if reqLoc, err1 := time.LoadLocation(reqTz); err1 == nil {
			if mentorLoc, err2 := time.LoadLocation(mentorTz); err2 == nil {
				startLayout := "15:04:05"
				if len(req.StartTime) == 5 {
					startLayout = "15:04"
				}
				endLayout := "15:04:05"
				if len(req.EndTime) == 5 {
					endLayout = "15:04"
				}
				startParsed, errStart := time.ParseInLocation("2006-01-02 "+startLayout, req.SessionDate+" "+req.StartTime, reqLoc)
				endParsed, errEnd := time.ParseInLocation("2006-01-02 "+endLayout, req.SessionDate+" "+req.EndTime, reqLoc)
				if errStart == nil && errEnd == nil {
					mentorStart := startParsed.In(mentorLoc)
					mentorEnd := endParsed.In(mentorLoc)
					dayOfWeek = int(mentorStart.Weekday())
					checkStartTime = mentorStart.Format("15:04:05")
					checkEndTime = mentorEnd.Format("15:04:05")
				}
			}
		}
	}

	isAvailable, err := u.repo.IsWithinAvailability(ctx, req.MentorID, dayOfWeek, checkStartTime, checkEndTime)
	if err == nil && !isAvailable {
		availabilities, _ := u.repo.GetAvailability(ctx, req.MentorID)
		if len(availabilities) > 0 {
			return nil, domain.ErrOutsideAvailability
		}
	}

	overlap, err := u.repo.HasOverlap(ctx, req.MentorID, req.SessionDate, req.StartTime, req.EndTime, "")
	if err != nil {
		return nil, err
	}
	if overlap {
		return nil, domain.ErrDoubleBooking
	}

	timezone := req.Timezone
	if timezone == "" {
		timezone = "UTC"
	}

	capacity := req.Capacity
	if capacity <= 0 {
		capacity = 1
	}

	bookingStatus := "pending_approval"
	sessionStatus := "pending"

	meetClient := proleadmeet.DefaultClient()
	menteePrefix := menteeID
	if len(menteePrefix) > 8 {
		menteePrefix = menteePrefix[:8]
	}
	roomCode := fmt.Sprintf("pro-sess-%s-%d", menteePrefix, time.Now().Unix()%100000)
	room, _ := meetClient.CreateRoom(ctx, req.Topic, roomCode)
	if room != nil && room.Code != "" {
		roomCode = room.Code
	}
	meetingLink := meetClient.BuildRoomURL(roomCode, "", "")

	s := &domain.Session{
		MenteeID:      menteeID,
		MentorID:      req.MentorID,
		SessionDate:   req.SessionDate,
		StartTime:     req.StartTime,
		EndTime:       req.EndTime,
		Timezone:      timezone,
		Status:        sessionStatus,
		BookingStatus: bookingStatus,
		Capacity:      capacity,
		BufferMinutes: req.BufferMinutes,
		Topic:         req.Topic,
		Notes:         req.Notes,
		MeetingLink:   meetingLink,
	}

	if err := u.repo.BookSession(ctx, s); err != nil {
		return nil, err
	}

	// Also add participant record for the primary mentee
	_ = u.repo.AddParticipant(ctx, &domain.SessionParticipant{
		SessionID: s.ID,
		UserID:    menteeID,
		Status:    "registered",
	})

	return s, nil
}

func (u *sessionUsecase) BookRecurringSeries(ctx context.Context, menteeID, userTier string, req *domain.BookRecurringRequest) (*domain.RecurringSession, []domain.Session, error) {
	if req.TotalWeeks <= 0 || req.TotalWeeks > 16 {
		return nil, nil, errors.New("total_weeks must be between 1 and 16")
	}

	rec := &domain.RecurringSession{
		MentorID:    req.MentorID,
		MenteeID:    menteeID,
		DayOfWeek:   req.DayOfWeek,
		StartTime:   req.StartTime,
		EndTime:     req.EndTime,
		TotalWeeks:  req.TotalWeeks,
		CurrentWeek: 1,
		Status:      "active",
	}
	if err := u.repo.CreateRecurringSeries(ctx, rec); err != nil {
		return nil, nil, err
	}

	var sessions []domain.Session
	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		startDate = time.Now().UTC()
	}

	meetClient := proleadmeet.DefaultClient()
	for i := 0; i < req.TotalWeeks; i++ {
		sessionDate := startDate.AddDate(0, 0, i*7).Format("2006-01-02")
		recPrefix := rec.ID
		if len(recPrefix) > 8 {
			recPrefix = recPrefix[:8]
		}
		seriesRoomCode := fmt.Sprintf("pro-ser-%s-%d", recPrefix, i+1)
		seriesRoom, _ := meetClient.CreateRoom(ctx, fmt.Sprintf("Recurring Mentorship Session #%d", i+1), seriesRoomCode)
		if seriesRoom != nil && seriesRoom.Code != "" {
			seriesRoomCode = seriesRoom.Code
		}
		seriesMeetingLink := meetClient.BuildRoomURL(seriesRoomCode, "", "")

		s := &domain.Session{
			MenteeID:         menteeID,
			MentorID:         req.MentorID,
			SessionDate:      sessionDate,
			StartTime:        req.StartTime,
			EndTime:          req.EndTime,
			Timezone:         req.Timezone,
			IsRecurring:      true,
			RecurringGroupID: rec.ID,
			MeetingLink:      seriesMeetingLink,
		}
		if err := u.repo.BookSession(ctx, s); err == nil {
			_ = u.repo.AddParticipant(ctx, &domain.SessionParticipant{
				SessionID: s.ID,
				UserID:    menteeID,
				Status:    "registered",
			})
			sessions = append(sessions, *s)
		}
	}

	return rec, sessions, nil
}

func (u *sessionUsecase) CreateGroupSession(ctx context.Context, mentorID string, req *domain.CreateGroupSessionRequest) (*domain.Session, error) {
	if req.Topic == "" {
		return nil, errors.New("topic is required")
	}
	if req.SessionDate == "" || req.StartTime == "" || req.EndTime == "" {
		return nil, errors.New("session_date, start_time, and end_time are required")
	}
	if req.Capacity < 2 {
		req.Capacity = 10
	}
	tz := req.Timezone
	if tz == "" {
		tz, _ = u.repo.GetMentorTimezone(ctx, mentorID)
		if tz == "" {
			tz = "UTC"
		}
	}

	s := &domain.Session{
		MenteeID:      mentorID,
		MentorID:      mentorID,
		SessionDate:   req.SessionDate,
		StartTime:     req.StartTime,
		EndTime:       req.EndTime,
		Timezone:      tz,
		Status:        "scheduled",
		BookingStatus: "confirmed",
		IsInstantBook: true,
		Capacity:      req.Capacity,
		Topic:         req.Topic,
		Notes:         req.Notes,
	}
	if err := u.repo.BookSession(ctx, s); err != nil {
		return nil, err
	}
	return s, nil
}

func (u *sessionUsecase) ListGroupSessions(ctx context.Context, mentorID string) ([]domain.Session, error) {
	return u.repo.ListGroupSessions(ctx, mentorID)
}

func (u *sessionUsecase) JoinGroupSession(ctx context.Context, sessionID, userID string) error {
	session, err := u.repo.GetSessionByID(ctx, sessionID)
	if err != nil {
		return err
	}
	if session.Capacity <= 1 {
		return errors.New("this is a 1:1 session, not a group session")
	}
	if session.MentorID == userID {
		return errors.New("cannot join your own group session as a participant")
	}
	if session.Status != "scheduled" {
		return errors.New("cannot join an inactive or completed session")
	}

	count, err := u.repo.GetParticipantCount(ctx, sessionID)
	if err != nil {
		return err
	}
	if session.Capacity > 0 && int(count) >= session.Capacity {
		return domain.ErrSessionFull
	}

	return u.repo.AddParticipant(ctx, &domain.SessionParticipant{
		SessionID: sessionID,
		UserID:    userID,
		Status:    "registered",
	})
}

func (u *sessionUsecase) LeaveGroupSession(ctx context.Context, sessionID, userID string) error {
	return u.repo.RemoveParticipant(ctx, sessionID, userID)
}

func (u *sessionUsecase) GetSessionParticipants(ctx context.Context, sessionID string) ([]domain.SessionParticipant, error) {
	return u.repo.GetParticipants(ctx, sessionID)
}

func (u *sessionUsecase) GetUserSessions(ctx context.Context, userID, role string, opts domain.ListOptions) ([]domain.Session, error) {
	return u.repo.GetUserSessions(ctx, userID, role, opts)
}

func (u *sessionUsecase) GetSessionByID(ctx context.Context, sessionID, userID, role string) (*domain.Session, error) {
	s, err := u.repo.GetSessionByID(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if role != "admin" && userID != s.MenteeID && userID != s.MentorID {
		isParticipant := false
		if s.Capacity > 1 {
			if parts, pErr := u.repo.GetParticipants(ctx, sessionID); pErr == nil {
				for _, p := range parts {
					if p.UserID == userID && p.Status != "cancelled" {
						isParticipant = true
						break
					}
				}
			}
		}
		if !isParticipant {
			return nil, domain.ErrSessionForbidden
		}
	}
	return s, nil
}

func (u *sessionUsecase) UpdateSessionStatus(ctx context.Context, sessionID, requesterID, role string, req *domain.UpdateSessionStatusRequest) (*domain.Session, error) {
	s, err := u.repo.GetSessionByID(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	if role != "admin" && requesterID != s.MenteeID && requesterID != s.MentorID {
		return nil, domain.ErrSessionForbidden
	}

	if s.Status == "completed" || s.Status == "cancelled" {
		return nil, domain.ErrInvalidStatus
	}

	if req.Status == "scheduled" && s.Status != "scheduled" {
		overlap, err := u.repo.HasOverlap(ctx, s.MentorID, s.SessionDate, s.StartTime, s.EndTime, s.ID)
		if err != nil {
			return nil, err
		}
		if overlap {
			return nil, domain.ErrDoubleBooking
		}
	}

	var cancelledAt *time.Time
	var refundCents int64

	if req.Status == "cancelled" {
		now := time.Now().UTC()
		cancelledAt = &now

		// Enforce cancellation policy
		policy, err := u.repo.GetCancellationPolicy(ctx, s.MentorID)
		refundPercent := 100
		if err == nil && policy != nil {
			sessionDateTime, parseErr := time.Parse("2006-01-02 15:04:05", fmt.Sprintf("%s %s", s.SessionDate, s.StartTime))
			if parseErr != nil {
				sessionDateTime, parseErr = time.Parse("2006-01-02 15:04", fmt.Sprintf("%s %s", s.SessionDate, s.StartTime))
			}
			if parseErr == nil {
				hoursUntil := sessionDateTime.Sub(now).Hours()
				if hoursUntil >= float64(policy.NoticeHours) {
					if policy.RefundPercentage > 0 {
						refundPercent = policy.RefundPercentage
					}
				} else {
					refundPercent = 0
				}
			}
		}

		if u.paymentRepo != nil {
			if payment, pErr := u.paymentRepo.GetPaymentBySessionID(ctx, sessionID); pErr == nil && payment != nil {
				if payment.Status == "held_in_escrow" && refundPercent > 0 {
					refundCents = (payment.AmountCents * int64(refundPercent)) / 100
					if strings.HasPrefix(payment.PaymentIntentID, "pi_") && !strings.Contains(payment.PaymentIntentID, "mock") {
						_ = stripe.IssueRefund(ctx, payment.PaymentIntentID, refundCents)
					}
					_ = u.paymentRepo.UpdatePaymentStatus(ctx, payment.ID, "refunded")
				}
			}
		}
	}

	if err := u.repo.UpdateSessionStatus(ctx, sessionID, req.Status, req.CancellationReason, cancelledAt, refundCents); err != nil {
		return nil, err
	}

	if req.Status == "scheduled" || req.Status == "confirmed" {
		meetClient := proleadmeet.DefaultClient()
		meetingLink := s.MeetingLink
		if meetingLink == "" || !strings.Contains(meetingLink, "/room/") {
			menteePrefix := s.MenteeID
			if len(menteePrefix) > 8 {
				menteePrefix = menteePrefix[:8]
			}
			roomCode := fmt.Sprintf("pro-sess-%s-%d", menteePrefix, time.Now().Unix()%100000)
			room, _ := meetClient.CreateRoom(ctx, s.Topic, roomCode)
			if room != nil && room.Code != "" {
				roomCode = room.Code
			}
			meetingLink = meetClient.BuildRoomURL(roomCode, "", "")
			_ = u.repo.UpdateSessionMeetingLink(ctx, s.ID, meetingLink)
		} else if strings.Contains(meetingLink, "localhost:4201") {
			meetingLink = strings.ReplaceAll(meetingLink, "localhost:4201", "localhost:45731")
			_ = u.repo.UpdateSessionMeetingLink(ctx, s.ID, meetingLink)
		}
	}

	return u.repo.GetSessionByID(ctx, sessionID)
}

func (u *sessionUsecase) RescheduleSession(ctx context.Context, sessionID, requesterID, role string, req *domain.RescheduleSessionRequest) (*domain.Session, error) {
	oldSession, err := u.repo.GetSessionByID(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	if role != "admin" && requesterID != oldSession.MenteeID && requesterID != oldSession.MentorID {
		return nil, domain.ErrSessionForbidden
	}

	if oldSession.Status != "scheduled" {
		return nil, domain.ErrInvalidStatus
	}

	parsedDate, err := time.Parse("2006-01-02", req.NewSessionDate)
	if err != nil {
		return nil, errors.New("invalid new_session_date (format must be YYYY-MM-DD)")
	}
	today := time.Now().UTC().Truncate(24 * time.Hour)
	if parsedDate.Before(today) {
		return nil, errors.New("cannot reschedule a session to the past")
	}

	dayOfWeek := int(parsedDate.Weekday())
	checkStartTime := req.NewStartTime
	checkEndTime := req.NewEndTime

	mentorTz, _ := u.repo.GetMentorTimezone(ctx, oldSession.MentorID)
	reqTz := req.Timezone
	if reqTz == "" {
		reqTz = oldSession.Timezone
		if reqTz == "" {
			reqTz = "UTC"
		}
	}
	if mentorTz != "" && reqTz != "" && mentorTz != reqTz {
		if reqLoc, err1 := time.LoadLocation(reqTz); err1 == nil {
			if mentorLoc, err2 := time.LoadLocation(mentorTz); err2 == nil {
				startLayout := "15:04:05"
				if len(req.NewStartTime) == 5 {
					startLayout = "15:04"
				}
				endLayout := "15:04:05"
				if len(req.NewEndTime) == 5 {
					endLayout = "15:04"
				}
				startParsed, errStart := time.ParseInLocation("2006-01-02 "+startLayout, req.NewSessionDate+" "+req.NewStartTime, reqLoc)
				endParsed, errEnd := time.ParseInLocation("2006-01-02 "+endLayout, req.NewSessionDate+" "+req.NewEndTime, reqLoc)
				if errStart == nil && errEnd == nil {
					mentorStart := startParsed.In(mentorLoc)
					mentorEnd := endParsed.In(mentorLoc)
					dayOfWeek = int(mentorStart.Weekday())
					checkStartTime = mentorStart.Format("15:04:05")
					checkEndTime = mentorEnd.Format("15:04:05")
				}
			}
		}
	}

	isAvailable, err := u.repo.IsWithinAvailability(ctx, oldSession.MentorID, dayOfWeek, checkStartTime, checkEndTime)
	if err == nil && !isAvailable {
		availabilities, _ := u.repo.GetAvailability(ctx, oldSession.MentorID)
		if len(availabilities) > 0 {
			return nil, domain.ErrOutsideAvailability
		}
	}

	newSession := &domain.Session{
		MenteeID:          oldSession.MenteeID,
		MentorID:          oldSession.MentorID,
		SessionDate:       req.NewSessionDate,
		StartTime:         req.NewStartTime,
		EndTime:           req.NewEndTime,
		Timezone:          req.Timezone,
		MeetingLink:       oldSession.MeetingLink,
		RescheduledFromID: sessionID,
		RescheduleReason:  req.Reason,
		Topic:             oldSession.Topic,
		Notes:             oldSession.Notes,
	}

	if err := u.repo.RescheduleSession(ctx, sessionID, newSession); err != nil {
		return nil, err
	}
	return newSession, nil
}

func parseSessionTimestamps(sessionDate, startTimeStr, endTimeStr string, createdAt time.Time) (time.Time, time.Time) {
	startStr := fmt.Sprintf("%s %s", sessionDate, startTimeStr)
	startTime, err := time.Parse("2006-01-02 15:04:05", startStr)
	if err != nil {
		startTime, err = time.Parse("2006-01-02 15:04", startStr)
	}
	if err != nil {
		startTime = createdAt
	}

	endStr := fmt.Sprintf("%s %s", sessionDate, endTimeStr)
	endTime, err := time.Parse("2006-01-02 15:04:05", endStr)
	if err != nil {
		endTime, err = time.Parse("2006-01-02 15:04", endStr)
	}
	if err != nil {
		endTime = startTime.Add(45 * time.Minute)
	}
	return startTime.UTC(), endTime.UTC()
}

func (u *sessionUsecase) GetCalendarICS(ctx context.Context, sessionID, requesterID, role string) (string, error) {
	s, err := u.repo.GetSessionByID(ctx, sessionID)
	if err != nil {
		return "", err
	}
	if s == nil {
		return "", domain.ErrSessionNotFound
	}
	if role != "admin" && requesterID != s.MenteeID && requesterID != s.MentorID {
		return "", domain.ErrSessionForbidden
	}

	startTime, endTime := parseSessionTimestamps(s.SessionDate, s.StartTime, s.EndTime, s.CreatedAt)

	topic := s.Topic
	if strings.TrimSpace(topic) == "" {
		topic = "Mentorship Session"
	}
	meetingURL := s.MeetingLink
	if meetingURL == "" {
		meetingURL = fmt.Sprintf("https://promentor.io/mentee/session-room/%s", s.ID)
	}

	var b strings.Builder
	b.WriteString("BEGIN:VCALENDAR\r\n")
	b.WriteString("VERSION:2.0\r\n")
	b.WriteString("PRODID:-//ProMentor//Mentorship Platform//EN\r\n")
	b.WriteString("CALSCALE:GREGORIAN\r\n")
	b.WriteString("METHOD:REQUEST\r\n")
	b.WriteString("BEGIN:VEVENT\r\n")
	b.WriteString(fmt.Sprintf("UID:pm-session-%s@promentor.io\r\n", s.ID))
	b.WriteString(fmt.Sprintf("DTSTAMP:%s\r\n", time.Now().UTC().Format("20060102T150405Z")))
	b.WriteString(fmt.Sprintf("DTSTART:%s\r\n", startTime.Format("20060102T150405Z")))
	b.WriteString(fmt.Sprintf("DTEND:%s\r\n", endTime.Format("20060102T150405Z")))
	b.WriteString(fmt.Sprintf("SUMMARY:%s\r\n", topic))
	b.WriteString(fmt.Sprintf("DESCRIPTION:Mentorship session on ProMentor.\\nMeeting Room: %s\\nStatus: %s\r\n", meetingURL, s.Status))
	b.WriteString(fmt.Sprintf("LOCATION:%s\r\n", meetingURL))
	b.WriteString("STATUS:CONFIRMED\r\n")
	b.WriteString("BEGIN:VALARM\r\n")
	b.WriteString("TRIGGER:-PT15M\r\n")
	b.WriteString("ACTION:DISPLAY\r\n")
	b.WriteString("DESCRIPTION:Reminder: Upcoming Mentorship Session in 15 minutes\r\n")
	b.WriteString("END:VALARM\r\n")
	b.WriteString("END:VEVENT\r\n")
	b.WriteString("END:VCALENDAR\r\n")

	return b.String(), nil
}

func (u *sessionUsecase) GetCalendarInviteLinks(ctx context.Context, sessionID, requesterID, role string) (*domain.CalendarInviteLinks, error) {
	s, err := u.repo.GetSessionByID(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if s == nil {
		return nil, domain.ErrSessionNotFound
	}
	if role != "admin" && requesterID != s.MenteeID && requesterID != s.MentorID {
		return nil, domain.ErrSessionForbidden
	}

	startTime, endTime := parseSessionTimestamps(s.SessionDate, s.StartTime, s.EndTime, s.CreatedAt)
	topic := s.Topic
	if strings.TrimSpace(topic) == "" {
		topic = "ProMentor Strategy & Mentorship Session"
	}
	meetingURL := s.MeetingLink
	if meetingURL == "" {
		meetingURL = fmt.Sprintf("https://promentor.io/mentee/session-room/%s", s.ID)
	}
	details := fmt.Sprintf("Mentorship session on ProMentor.\nJoin Room: %s", meetingURL)

	dtStartUTC := startTime.Format("20060102T150405Z")
	dtEndUTC := endTime.Format("20060102T150405Z")
	dtStartISO := startTime.Format(time.RFC3339)
	dtEndISO := endTime.Format(time.RFC3339)

	// Google Calendar
	googleURL := fmt.Sprintf("https://calendar.google.com/calendar/render?action=TEMPLATE&text=%s&dates=%s/%s&details=%s&location=%s",
		url.QueryEscape(topic),
		dtStartUTC,
		dtEndUTC,
		url.QueryEscape(details),
		url.QueryEscape(meetingURL),
	)

	// Outlook Web
	outlookURL := fmt.Sprintf("https://outlook.live.com/calendar/0/deeplink/compose?subject=%s&startdt=%s&enddt=%s&body=%s&location=%s",
		url.QueryEscape(topic),
		url.QueryEscape(dtStartISO),
		url.QueryEscape(dtEndISO),
		url.QueryEscape(details),
		url.QueryEscape(meetingURL),
	)

	// Office 365
	officeURL := fmt.Sprintf("https://outlook.office.com/calendar/0/deeplink/compose?subject=%s&startdt=%s&enddt=%s&body=%s&location=%s",
		url.QueryEscape(topic),
		url.QueryEscape(dtStartISO),
		url.QueryEscape(dtEndISO),
		url.QueryEscape(details),
		url.QueryEscape(meetingURL),
	)

	// Yahoo Calendar
	yahooURL := fmt.Sprintf("https://calendar.yahoo.com/?v=60&title=%s&st=%s&et=%s&desc=%s&in_loc=%s",
		url.QueryEscape(topic),
		dtStartUTC,
		dtEndUTC,
		url.QueryEscape(details),
		url.QueryEscape(meetingURL),
	)

	return &domain.CalendarInviteLinks{
		SessionID:         s.ID,
		Topic:             topic,
		ICSURL:            fmt.Sprintf("/api/v1/sessions/%s/calendar.ics", s.ID),
		GoogleCalendarURL: googleURL,
		OutlookWebURL:     outlookURL,
		Office365URL:      officeURL,
		YahooCalendarURL:  yahooURL,
	}, nil
}

func (u *sessionUsecase) GetSessionRecording(ctx context.Context, sessionID, requesterID, role string) (*domain.SessionRecordingDTO, error) {
	s, err := u.repo.GetSessionByID(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if s == nil {
		return nil, domain.ErrSessionNotFound
	}
	if role != "admin" && requesterID != s.MenteeID && requesterID != s.MentorID {
		return nil, domain.ErrSessionForbidden
	}

	roomCode := ""
	if parts := strings.Split(s.MeetingLink, "/room/"); len(parts) > 1 {
		roomCode = parts[1]
	} else if parts := strings.Split(s.MeetingLink, "/"); len(parts) > 0 {
		roomCode = parts[len(parts)-1]
	}
	if roomCode == "" {
		roomCode = fmt.Sprintf("pm-%s", s.ID)
	}

	status := "available"
	if s.RecordingURL == "" {
		if s.Status == "completed" {
			status = "processing"
		} else {
			status = "unavailable"
		}
	}

	chapters := []domain.SessionChapter{
		{
			TimestampSeconds:   0,
			TimestampFormatted: "00:00",
			Title:              "Session Kickoff & Goals",
			Summary:            "Initial alignment on session objectives and focus areas.",
		},
		{
			TimestampSeconds:   600,
			TimestampFormatted: "10:00",
			Title:              "Deep-Dive Technical & Strategic Review",
			Summary:            "In-depth analysis of technical architecture, code, and career roadmaps.",
		},
		{
			TimestampSeconds:   2100,
			TimestampFormatted: "35:00",
			Title:              "Action Items & Wrap-Up",
			Summary:            "Summary of commitments, Kanban tasks, and next milestones.",
		},
	}

	return &domain.SessionRecordingDTO{
		SessionID:       s.ID,
		RoomCode:        roomCode,
		RecordingURL:    s.RecordingURL,
		DurationSeconds: 2700,
		Status:          status,
		Chapters:        chapters,
	}, nil
}

func (u *sessionUsecase) SavePrework(ctx context.Context, sessionID, userID string, req *domain.SavePreworkRequest) (*domain.SessionPrework, error) {
	if _, err := u.GetSessionByID(ctx, sessionID, userID, ""); err != nil {
		return nil, err
	}
	p := &domain.SessionPrework{
		SessionID:  sessionID,
		AgendaJSON: req.AgendaJSON,
		Notes:      req.Notes,
		Status:     req.Status,
	}
	if err := u.repo.SavePrework(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (u *sessionUsecase) GetPrework(ctx context.Context, sessionID, userID string) (*domain.SessionPrework, error) {
	if _, err := u.GetSessionByID(ctx, sessionID, userID, ""); err != nil {
		return nil, err
	}
	return u.repo.GetPrework(ctx, sessionID)
}

func (u *sessionUsecase) SetGoals(ctx context.Context, sessionID, userID string, req *domain.SetGoalsRequest) ([]domain.SessionGoal, error) {
	if _, err := u.GetSessionByID(ctx, sessionID, userID, ""); err != nil {
		return nil, err
	}
	var created []domain.SessionGoal
	for _, g := range req.Goals {
		goal := &domain.SessionGoal{
			SessionID: sessionID,
			GoalText:  g,
		}
		if err := u.repo.CreateGoal(ctx, goal); err == nil {
			created = append(created, *goal)
		}
	}
	return created, nil
}

func (u *sessionUsecase) GetGoals(ctx context.Context, sessionID, userID string) ([]domain.SessionGoal, error) {
	if _, err := u.GetSessionByID(ctx, sessionID, userID, ""); err != nil {
		return nil, err
	}
	return u.repo.GetGoals(ctx, sessionID)
}

func (u *sessionUsecase) ScoreGoal(ctx context.Context, sessionID, goalID, userID, role string, req *domain.ScoreGoalRequest) error {
	if _, err := u.GetSessionByID(ctx, sessionID, userID, role); err != nil {
		return err
	}
	isMentor := (role == "mentor")
	return u.repo.UpdateGoalScore(ctx, goalID, isMentor, req.Score)
}

func (u *sessionUsecase) SaveNote(ctx context.Context, sessionID, userID string, req *domain.SaveNoteRequest) (*domain.SessionNote, error) {
	if _, err := u.GetSessionByID(ctx, sessionID, userID, ""); err != nil {
		return nil, err
	}
	note := &domain.SessionNote{
		SessionID: sessionID,
		AuthorID:  userID,
		Content:   req.Content,
	}
	if err := u.repo.SaveNote(ctx, note); err != nil {
		return nil, err
	}
	return note, nil
}

func (u *sessionUsecase) GetNotes(ctx context.Context, sessionID, userID string) ([]domain.SessionNote, error) {
	if _, err := u.GetSessionByID(ctx, sessionID, userID, ""); err != nil {
		return nil, err
	}
	return u.repo.GetNotes(ctx, sessionID)
}

func (u *sessionUsecase) GetSessionKeyMoments(ctx context.Context, sessionID, userID string) ([]string, error) {
	if _, err := u.GetSessionByID(ctx, sessionID, userID, ""); err != nil {
		return nil, err
	}
	notes, err := u.repo.GetNotes(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	var fullContent strings.Builder
	for _, n := range notes {
		fullContent.WriteString(n.Content)
		fullContent.WriteString("\n")
	}
	if fullContent.Len() == 0 {
		return []string{"No session notes recorded yet."}, nil
	}
	// Extract top 3 centroid insights using local vector similarity
	return vector.ExtractTopCentroids(fullContent.String(), 3), nil
}

func (u *sessionUsecase) SearchSessionNotes(ctx context.Context, sessionID, userID, query string) ([]string, error) {
	if _, err := u.GetSessionByID(ctx, sessionID, userID, ""); err != nil {
		return nil, err
	}
	qVec := vector.SimpleEmbedder(query, vector.DefaultVectorDim)
	return u.repo.SearchVectors(ctx, sessionID, qVec, 5)
}

func (u *sessionUsecase) SetCancellationPolicy(ctx context.Context, mentorID string, req *domain.SetCancellationPolicyRequest) (*domain.CancellationPolicy, error) {
	policy := &domain.CancellationPolicy{
		MentorID:         mentorID,
		NoticeHours:      req.NoticeHours,
		RefundPercentage: req.RefundPercentage,
	}
	if err := u.repo.SetCancellationPolicy(ctx, policy); err != nil {
		return nil, err
	}
	return policy, nil
}

func (u *sessionUsecase) GetCancellationPolicy(ctx context.Context, mentorID string) (*domain.CancellationPolicy, error) {
	return u.repo.GetCancellationPolicy(ctx, mentorID)
}

func (u *sessionUsecase) SubmitQuickFeedback(ctx context.Context, sessionID, userID string, req *domain.QuickFeedbackRequest) error {
	if _, err := u.GetSessionByID(ctx, sessionID, userID, ""); err != nil {
		return err
	}
	if req.Score < 1 || req.Score > 3 {
		return errors.New("score must be between 1 (negative), 2 (neutral), and 3 (positive)")
	}
	return u.repo.SaveQuickFeedback(ctx, sessionID, userID, req.Score)
}

func (u *sessionUsecase) GetQuickFeedback(ctx context.Context, sessionID, userID string) ([]models.QuickFeedback, error) {
	if _, err := u.GetSessionByID(ctx, sessionID, userID, ""); err != nil {
		return nil, err
	}
	return u.repo.GetQuickFeedback(ctx, sessionID)
}

// ── In-Session Collaboration & Agendas ────────────────────────────────────────

func (u *sessionUsecase) SaveAgenda(ctx context.Context, sessionID, userID, role string, req *domain.CreateAgendaRequest) (*domain.AgendaDTO, error) {
	s, err := u.repo.GetSessionByID(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if role != "admin" && s.MentorID != userID && s.MenteeID != userID {
		return nil, errors.New("not authorized to modify agenda for this session")
	}
	title := req.Title
	if title == "" {
		title = "Session Agenda"
	}
	return u.repo.SaveAgenda(ctx, sessionID, title, req.Items)
}

func (u *sessionUsecase) GetAgenda(ctx context.Context, sessionID, userID, role string) (*domain.AgendaDTO, error) {
	s, err := u.repo.GetSessionByID(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if role != "admin" && s.MentorID != userID && s.MenteeID != userID {
		return nil, errors.New("not authorized to view agenda for this session")
	}
	return u.repo.GetAgenda(ctx, sessionID)
}

func (u *sessionUsecase) CompleteAgendaItem(ctx context.Context, sessionID, itemID, userID, role string, completed bool) error {
	s, err := u.repo.GetSessionByID(ctx, sessionID)
	if err != nil {
		return err
	}
	if role != "admin" && s.MentorID != userID && s.MenteeID != userID {
		return errors.New("not authorized to complete agenda item for this session")
	}
	return u.repo.CompleteAgendaItem(ctx, itemID, completed)
}

func (u *sessionUsecase) SaveWorkspace(ctx context.Context, sessionID, userID, role string, req *domain.UpdateWorkspaceRequest) (*domain.WorkspaceDTO, error) {
	s, err := u.repo.GetSessionByID(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if role != "admin" && s.MentorID != userID && s.MenteeID != userID {
		return nil, errors.New("not authorized to update workspace for this session")
	}
	return u.repo.SaveWorkspace(ctx, sessionID, userID, req)
}

func (u *sessionUsecase) GetWorkspace(ctx context.Context, sessionID, userID, role string) (*domain.WorkspaceDTO, error) {
	s, err := u.repo.GetSessionByID(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if role != "admin" && s.MentorID != userID && s.MenteeID != userID {
		return nil, errors.New("not authorized to view workspace for this session")
	}
	return u.repo.GetWorkspace(ctx, sessionID)
}
