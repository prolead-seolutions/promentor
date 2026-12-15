package repository

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"promentor/internal/session/domain"
	"promentor/pkg/models"
	"promentor/pkg/vector"

	"gorm.io/gorm"
)

type postgresSessionRepository struct {
	db *gorm.DB
}

func NewPostgresSessionRepository(db *gorm.DB) domain.SessionRepository {
	return &postgresSessionRepository{db: db}
}

// SetAvailability upserts availability for a mentor by day_of_week.
func (r *postgresSessionRepository) SetAvailability(ctx context.Context, a *domain.Availability) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("mentor_id = ? AND day_of_week = ?", a.MentorID, a.DayOfWeek).Delete(&models.Availability{}).Error; err != nil {
			return err
		}
		if a.StartTime == "" || a.EndTime == "" {
			return nil
		}
		m := &models.Availability{
			MentorID:  a.MentorID,
			DayOfWeek: a.DayOfWeek,
			StartTime: a.StartTime,
			EndTime:   a.EndTime,
		}
		if err := tx.Create(m).Error; err != nil {
			return err
		}
		a.ID = m.ID
		a.CreatedAt = m.CreatedAt
		a.UpdatedAt = m.UpdatedAt
		return nil
	})
}

// SetDaySlots replaces all availability slots for a specific day_of_week for a mentor.
func (r *postgresSessionRepository) SetDaySlots(ctx context.Context, mentorID string, dayOfWeek int, slots []domain.AvailabilitySlot) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("mentor_id = ? AND day_of_week = ?", mentorID, dayOfWeek).Delete(&models.Availability{}).Error; err != nil {
			return err
		}
		for _, s := range slots {
			if s.StartTime == "" || s.EndTime == "" {
				continue
			}
			m := &models.Availability{
				MentorID:  mentorID,
				DayOfWeek: dayOfWeek,
				StartTime: s.StartTime,
				EndTime:   s.EndTime,
			}
			if err := tx.Create(m).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *postgresSessionRepository) GetAvailability(ctx context.Context, mentorID string) ([]domain.Availability, error) {
	var rows []models.Availability
	err := r.db.WithContext(ctx).
		Where("mentor_id = ?", mentorID).
		Order("day_of_week ASC, start_time ASC").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}

	result := make([]domain.Availability, 0, len(rows))
	for _, m := range rows {
		result = append(result, domain.Availability{
			ID:        m.ID,
			MentorID:  m.MentorID,
			DayOfWeek: m.DayOfWeek,
			StartTime: m.StartTime,
			EndTime:   m.EndTime,
			CreatedAt: m.CreatedAt,
			UpdatedAt: m.UpdatedAt,
		})
	}
	return result, nil
}

func (r *postgresSessionRepository) SetWeeklyAvailability(ctx context.Context, mentorID string, req *domain.SetWeeklyAvailabilityRequest) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Replace availability for days specified in schedule
		for _, day := range req.Schedule {
			if err := tx.Where("mentor_id = ? AND day_of_week = ?", mentorID, day.DayOfWeek).Delete(&models.Availability{}).Error; err != nil {
				return err
			}
			if day.Active && len(day.Slots) > 0 {
				for _, s := range day.Slots {
					if s.StartTime == "" || s.EndTime == "" || s.StartTime >= s.EndTime {
						continue
					}
					m := &models.Availability{
						MentorID:  mentorID,
						DayOfWeek: day.DayOfWeek,
						StartTime: s.StartTime,
						EndTime:   s.EndTime,
					}
					if err := tx.Create(m).Error; err != nil {
						return err
					}
				}
			}
		}

		// Upsert AvailabilitySetting
		var setting models.AvailabilitySetting
		err := tx.Where("mentor_id = ?", mentorID).First(&setting).Error
		isNew := errors.Is(err, gorm.ErrRecordNotFound)

		if req.Timezone != "" {
			setting.Timezone = req.Timezone
		} else if setting.Timezone == "" {
			setting.Timezone = "UTC"
		}
		if req.MinNoticeHours > 0 {
			setting.MinNoticeHours = req.MinNoticeHours
		} else if setting.MinNoticeHours == 0 {
			setting.MinNoticeHours = 24
		}
		if req.BookingWindowWeeks > 0 {
			setting.BookingWindowWeeks = req.BookingWindowWeeks
		} else if setting.BookingWindowWeeks == 0 {
			setting.BookingWindowWeeks = 4
		}
		if req.MaxPerDay > 0 {
			setting.MaxPerDay = req.MaxPerDay
		} else if setting.MaxPerDay == 0 {
			setting.MaxPerDay = 3
		}
		if req.BufferMinutes >= 0 {
			setting.BufferMinutes = req.BufferMinutes
		}
		if req.IsAcceptingMentees != nil {
			setting.IsAcceptingMentees = *req.IsAcceptingMentees
		}

		setting.MentorID = mentorID
		if isNew {
			if err := tx.Create(&setting).Error; err != nil {
				return err
			}
		} else {
			if err := tx.Save(&setting).Error; err != nil {
				return err
			}
		}

		// Sync profile fields
		profileUpdates := map[string]interface{}{}
		if req.Timezone != "" {
			profileUpdates["timezone"] = req.Timezone
		}
		if req.IsAcceptingMentees != nil {
			profileUpdates["is_accepting_mentees"] = *req.IsAcceptingMentees
		}
		if len(profileUpdates) > 0 {
			_ = tx.Model(&models.Profile{}).Where("user_id = ?", mentorID).Updates(profileUpdates).Error
		}

		// Sync cancellation policy notice hours
		if req.MinNoticeHours > 0 {
			var cp models.CancellationPolicy
			if err := tx.Where("mentor_id = ?", mentorID).First(&cp).Error; errors.Is(err, gorm.ErrRecordNotFound) {
				cp = models.CancellationPolicy{
					MentorID:         mentorID,
					NoticeHours:      req.MinNoticeHours,
					RefundPercentage: 100,
				}
				_ = tx.Create(&cp).Error
			} else {
				_ = tx.Model(&cp).Update("notice_hours", req.MinNoticeHours).Error
			}
		}

		return nil
	})
}

func (r *postgresSessionRepository) GetAvailabilitySettings(ctx context.Context, mentorID string) (*domain.AvailabilitySettingDTO, error) {
	var s models.AvailabilitySetting
	err := r.db.WithContext(ctx).Where("mentor_id = ?", mentorID).First(&s).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			tz, _ := r.GetMentorTimezone(ctx, mentorID)
			if tz == "" {
				tz = "UTC"
			}
			return &domain.AvailabilitySettingDTO{
				Timezone:           tz,
				MinNoticeHours:     24,
				BookingWindowWeeks: 4,
				MaxPerDay:          3,
				BufferMinutes:      15,
				IsAcceptingMentees: true,
			}, nil
		}
		return nil, err
	}
	return &domain.AvailabilitySettingDTO{
		Timezone:           s.Timezone,
		MinNoticeHours:     s.MinNoticeHours,
		BookingWindowWeeks: s.BookingWindowWeeks,
		MaxPerDay:          s.MaxPerDay,
		BufferMinutes:      s.BufferMinutes,
		IsAcceptingMentees: s.IsAcceptingMentees,
	}, nil
}

func (r *postgresSessionRepository) GetAvailabilityOverrides(ctx context.Context, mentorID string) ([]domain.AvailabilityOverrideDTO, error) {
	var rows []models.AvailabilityOverride
	err := r.db.WithContext(ctx).
		Where("mentor_id = ?", mentorID).
		Order("date ASC, start_time ASC").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	res := make([]domain.AvailabilityOverrideDTO, 0, len(rows))
	for _, row := range rows {
		res = append(res, domain.AvailabilityOverrideDTO{
			ID:            row.ID,
			MentorID:      row.MentorID,
			Date:          row.Date,
			IsUnavailable: row.IsUnavailable,
			StartTime:     row.StartTime,
			EndTime:       row.EndTime,
			Reason:        row.Reason,
			CreatedAt:     row.CreatedAt,
			UpdatedAt:     row.UpdatedAt,
		})
	}
	return res, nil
}

func (r *postgresSessionRepository) AddAvailabilityOverride(ctx context.Context, mentorID string, override *domain.AvailabilityOverrideDTO) (*domain.AvailabilityOverrideDTO, error) {
	m := &models.AvailabilityOverride{
		MentorID:      mentorID,
		Date:          override.Date,
		IsUnavailable: override.IsUnavailable,
		StartTime:     override.StartTime,
		EndTime:       override.EndTime,
		Reason:        override.Reason,
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return nil, err
	}
	override.ID = m.ID
	override.MentorID = m.MentorID
	override.CreatedAt = m.CreatedAt
	override.UpdatedAt = m.UpdatedAt
	return override, nil
}

func (r *postgresSessionRepository) DeleteAvailabilityOverride(ctx context.Context, mentorID, overrideID string) error {
	return r.db.WithContext(ctx).
		Where("id = ? AND mentor_id = ?", overrideID, mentorID).
		Delete(&models.AvailabilityOverride{}).Error
}

func (r *postgresSessionRepository) GetFullAvailability(ctx context.Context, mentorID string) (*domain.FullAvailabilityResponse, error) {
	slots, err := r.GetAvailability(ctx, mentorID)
	if err != nil {
		return nil, err
	}

	settings, err := r.GetAvailabilitySettings(ctx, mentorID)
	if err != nil || settings == nil {
		settings = &domain.AvailabilitySettingDTO{
			Timezone:           "UTC",
			MinNoticeHours:     24,
			BookingWindowWeeks: 4,
			MaxPerDay:          3,
			BufferMinutes:      15,
			IsAcceptingMentees: true,
		}
	}

	overrides, err := r.GetAvailabilityOverrides(ctx, mentorID)
	if err != nil {
		overrides = []domain.AvailabilityOverrideDTO{}
	}

	schedule := make([]domain.DayScheduleDTO, 7)
	for i := 0; i < 7; i++ {
		schedule[i] = domain.DayScheduleDTO{
			DayOfWeek: i,
			Active:    false,
			Slots:     []domain.AvailabilitySlot{},
		}
	}
	for _, s := range slots {
		if s.DayOfWeek >= 0 && s.DayOfWeek < 7 {
			schedule[s.DayOfWeek].Active = true
			schedule[s.DayOfWeek].Slots = append(schedule[s.DayOfWeek].Slots, domain.AvailabilitySlot{
				StartTime: s.StartTime,
				EndTime:   s.EndTime,
			})
		}
	}

	return &domain.FullAvailabilityResponse{
		Slots:     slots,
		Schedule:  schedule,
		Settings:  *settings,
		Overrides: overrides,
	}, nil
}

func (r *postgresSessionRepository) HasOverlap(ctx context.Context, mentorID, sessionDate, startTime, endTime, excludeSessionID string) (bool, error) {
	var count int64
	q := r.db.WithContext(ctx).Model(&models.Session{}).
		Where("mentor_id = ? AND session_date = ? AND status = 'scheduled'", mentorID, sessionDate)

	if r.db.Dialector != nil && r.db.Dialector.Name() == "postgres" {
		q = q.Where("start_time::time < ?::time AND end_time::time > ?::time", endTime, startTime)
	} else {
		q = q.Where("start_time < ? AND end_time > ?", endTime, startTime)
	}

	if excludeSessionID != "" {
		q = q.Where("id != ?", excludeSessionID)
	}

	err := q.Count(&count).Error
	return count > 0, err
}

func (r *postgresSessionRepository) IsWithinAvailability(ctx context.Context, mentorID string, dayOfWeek int, startTime, endTime string) (bool, error) {
	var count int64
	q := r.db.WithContext(ctx).Model(&models.Availability{}).
		Where("mentor_id = ? AND day_of_week = ?", mentorID, dayOfWeek)

	if r.db.Dialector != nil && r.db.Dialector.Name() == "postgres" {
		q = q.Where("start_time::time <= ?::time AND end_time::time >= ?::time", startTime, endTime)
	} else {
		q = q.Where("start_time <= ? AND end_time >= ?", startTime, endTime)
	}

	err := q.Count(&count).Error
	return count > 0, err
}

func (r *postgresSessionRepository) GetMonthlySessionCount(ctx context.Context, menteeID string, year int, month time.Month) (int64, error) {
	startDate := fmt.Sprintf("%04d-%02d-01", year, int(month))
	lastDay := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
	endDate := fmt.Sprintf("%04d-%02d-%02d", year, int(month), lastDay)

	var count int64
	err := r.db.WithContext(ctx).Model(&models.Session{}).
		Where("mentee_id = ? AND session_date >= ? AND session_date <= ?", menteeID, startDate, endDate).
		Where("status != 'cancelled'").
		Count(&count).Error
	return count, err
}

func (r *postgresSessionRepository) GetMentorTimezone(ctx context.Context, mentorID string) (string, error) {
	var prof models.Profile
	err := r.db.WithContext(ctx).Where("user_id = ?", mentorID).First(&prof).Error
	if err != nil {
		return "UTC", err
	}
	if prof.Timezone == "" {
		return "UTC", nil
	}
	return prof.Timezone, nil
}

func (r *postgresSessionRepository) BookSession(ctx context.Context, s *domain.Session) error {
	capacity := s.Capacity
	if capacity <= 0 {
		capacity = 1
	}
	status := s.Status
	if status == "" {
		if s.IsInstantBook {
			status = "scheduled"
		} else {
			status = "pending"
		}
	}
	bookingStatus := s.BookingStatus
	if bookingStatus == "" {
		if s.IsInstantBook {
			bookingStatus = "confirmed"
		} else {
			bookingStatus = "pending_approval"
		}
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if r.db.Dialector != nil && r.db.Dialector.Name() == "postgres" {
			lockKey := fmt.Sprintf("%s:%s", s.MentorID, s.SessionDate)
			if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtext(?))", lockKey).Error; err != nil {
				return err
			}
		}

		var overlapCount int64
		qOverlap := tx.Model(&models.Session{}).
			Where("mentor_id = ? AND session_date = ? AND status = 'scheduled'", s.MentorID, s.SessionDate)

		if r.db.Dialector != nil && r.db.Dialector.Name() == "postgres" {
			qOverlap = qOverlap.Where("start_time::time < ?::time AND end_time::time > ?::time", s.EndTime, s.StartTime)
		} else {
			qOverlap = qOverlap.Where("start_time < ? AND end_time > ?", s.EndTime, s.StartTime)
		}

		err := qOverlap.Count(&overlapCount).Error
		if err != nil {
			return err
		}
		if overlapCount > 0 {
			return domain.ErrDoubleBooking
		}

		var rescheduledFromID *string
		if s.RescheduledFromID != "" {
			rescheduledFromID = &s.RescheduledFromID
		}
		var recurringGroupID *string
		if s.RecurringGroupID != "" {
			recurringGroupID = &s.RecurringGroupID
		}

		m := &models.Session{
			MenteeID:          s.MenteeID,
			MentorID:          s.MentorID,
			SessionDate:       s.SessionDate,
			StartTime:         s.StartTime,
			EndTime:           s.EndTime,
			Timezone:          s.Timezone,
			MeetingLink:       s.MeetingLink,
			Capacity:          capacity,
			BufferMinutes:     s.BufferMinutes,
			IsRecurring:       s.IsRecurring,
			RecurringGroupID:  recurringGroupID,
			RescheduledFromID: rescheduledFromID,
			Status:            status,
			BookingStatus:     bookingStatus,
			IsInstantBook:     s.IsInstantBook,
			IsIntro:           s.IsIntro,
			IntroRateCents:    s.IntroRateCents,
			Topic:             s.Topic,
			Notes:             s.Notes,
		}
		if err := tx.Create(m).Error; err != nil {
			return err
		}
		s.ID = m.ID
		s.Status = m.Status
		s.BookingStatus = m.BookingStatus
		s.Capacity = m.Capacity
		s.CreatedAt = m.CreatedAt
		s.UpdatedAt = m.UpdatedAt
		return nil
	})
}

func (r *postgresSessionRepository) GetUserSessions(ctx context.Context, userID, role string, opts domain.ListOptions) ([]domain.Session, error) {
	var rows []models.Session

	q := r.db.WithContext(ctx).Order("session_date DESC, start_time DESC").
		Limit(opts.Limit).Offset(opts.Offset)

	switch role {
	case "admin":
		// admins see all
	case "mentor":
		q = q.Where("mentor_id = ?", userID)
	case "mentee":
		q = q.Where("mentee_id = ? OR id IN (SELECT session_id FROM session_participants WHERE user_id = ? AND status != 'cancelled')", userID, userID)
	default:
		q = q.Where("mentee_id = ? OR mentor_id = ? OR id IN (SELECT session_id FROM session_participants WHERE user_id = ? AND status != 'cancelled')", userID, userID, userID)
	}

	if err := q.Find(&rows).Error; err != nil {
		return nil, err
	}

	userIDs := make([]string, 0, len(rows)*2)
	for _, m := range rows {
		if m.MentorID != "" {
			userIDs = append(userIDs, m.MentorID)
		}
		if m.MenteeID != "" {
			userIDs = append(userIDs, m.MenteeID)
		}
	}

	profileMap := make(map[string]models.Profile)
	userMap := make(map[string]models.User)
	if len(userIDs) > 0 {
		var profs []models.Profile
		if err := r.db.WithContext(ctx).Where("user_id IN (?)", userIDs).Find(&profs).Error; err == nil {
			for _, p := range profs {
				profileMap[p.UserID] = p
			}
		}
		var usrs []models.User
		if err := r.db.WithContext(ctx).Where("id IN (?)", userIDs).Find(&usrs).Error; err == nil {
			for _, u := range usrs {
				userMap[u.ID] = u
			}
		}
	}

	result := make([]domain.Session, 0, len(rows))
	for _, m := range rows {
		mentorProf := profileMap[m.MentorID]
		menteeProf := profileMap[m.MenteeID]
		menteeUsr := userMap[m.MenteeID]
		mentorName := strings.TrimSpace(mentorProf.FirstName + " " + mentorProf.LastName)
		if mentorName == "" {
			mentorName = "Mentor"
		}
		menteeName := strings.TrimSpace(menteeProf.FirstName + " " + menteeProf.LastName)
		if menteeName == "" {
			if menteeUsr.Email != "" {
				menteeName = strings.Split(menteeUsr.Email, "@")[0]
			} else {
				menteeName = "Mentee"
			}
		}

		menteeTitle := menteeProf.ExperienceLevel
		if menteeTitle == "" {
			menteeTitle = "Platform Engineer"
		}
		menteeCompany := menteeProf.Industry
		if menteeCompany == "" {
			menteeCompany = "Platform Mentee"
		}
		topic := m.Topic
		if topic == "" {
			topic = "1:1 Mentorship Strategy Session"
		}
		notes := m.Notes
		if notes == "" {
			notes = "Focus on career progression, architectural review, and leadership roadmap."
		}

		rescheduledFromID := ""
		if m.RescheduledFromID != nil {
			rescheduledFromID = *m.RescheduledFromID
		}
		recurringGroupID := ""
		if m.RecurringGroupID != nil {
			recurringGroupID = *m.RecurringGroupID
		}

		result = append(result, domain.Session{
			ID:                 m.ID,
			MenteeID:           m.MenteeID,
			MentorID:           m.MentorID,
			SessionDate:        m.SessionDate,
			StartTime:          m.StartTime,
			EndTime:            m.EndTime,
			Timezone:           m.Timezone,
			Status:             m.Status,
			BookingStatus:      m.BookingStatus,
			IsInstantBook:      m.IsInstantBook,
			IsIntro:            m.IsIntro,
			IntroRateCents:     m.IntroRateCents,
			MeetingLink:        m.MeetingLink,
			RecordingURL:       m.RecordingURL,
			CancellationReason: m.CancellationReason,
			CancelledAt:        m.CancelledAt,
			RefundAmountCents:  m.RefundAmountCents,
			RescheduledFromID:  rescheduledFromID,
			RescheduleReason:   m.RescheduleReason,
			Capacity:           m.Capacity,
			BufferMinutes:      m.BufferMinutes,
			IsRecurring:        m.IsRecurring,
			RecurringGroupID:   recurringGroupID,
			GoalStatus:         m.GoalStatus,
			Topic:              topic,
			Notes:              notes,
			MentorName:         mentorName,
			MentorAvatar:       mentorProf.AvatarURL,
			MentorTitle:        mentorProf.ExperienceLevel,
			MenteeName:         menteeName,
			MenteeAvatar:       menteeProf.AvatarURL,
			MenteeTitle:        menteeTitle,
			MenteeCompany:      menteeCompany,
			MenteeBio:          menteeProf.Bio,
			MenteeEmail:        menteeUsr.Email,
			CreatedAt:          m.CreatedAt,
			UpdatedAt:          m.UpdatedAt,
		})
	}
	return result, nil
}

func (r *postgresSessionRepository) GetSessionByID(ctx context.Context, id string) (*domain.Session, error) {
	var m models.Session
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrSessionNotFound
		}
		return nil, err
	}

	var mentorProf, menteeProf models.Profile
	var menteeUser models.User
	_ = r.db.WithContext(ctx).Where("user_id = ?", m.MentorID).First(&mentorProf).Error
	_ = r.db.WithContext(ctx).Where("user_id = ?", m.MenteeID).First(&menteeProf).Error
	_ = r.db.WithContext(ctx).Where("id = ?", m.MenteeID).First(&menteeUser).Error

	rescheduledFromID := ""
	if m.RescheduledFromID != nil {
		rescheduledFromID = *m.RescheduledFromID
	}
	recurringGroupID := ""
	if m.RecurringGroupID != nil {
		recurringGroupID = *m.RecurringGroupID
	}

	menteeName := strings.TrimSpace(menteeProf.FirstName + " " + menteeProf.LastName)
	if menteeName == "" {
		if menteeUser.Email != "" {
			menteeName = strings.Split(menteeUser.Email, "@")[0]
		} else {
			menteeName = "Mentee"
		}
	}

	mentorName := strings.TrimSpace(mentorProf.FirstName + " " + mentorProf.LastName)
	if mentorName == "" {
		mentorName = "Mentor"
	}

	menteeTitle := menteeProf.ExperienceLevel
	if menteeTitle == "" {
		menteeTitle = "Platform Engineer"
	}

	menteeCompany := menteeProf.Industry
	if menteeCompany == "" {
		menteeCompany = "Platform Mentee"
	}

	topic := m.Topic
	if topic == "" {
		topic = "1:1 Mentorship Strategy Session"
	}
	notes := m.Notes
	if notes == "" {
		notes = "Focus on career progression, architectural review, and leadership roadmap."
	}

	return &domain.Session{
		ID:                 m.ID,
		MenteeID:           m.MenteeID,
		MentorID:           m.MentorID,
		SessionDate:        m.SessionDate,
		StartTime:          m.StartTime,
		EndTime:            m.EndTime,
		Timezone:           m.Timezone,
		Status:             m.Status,
		BookingStatus:      m.BookingStatus,
		IsInstantBook:      m.IsInstantBook,
		IsIntro:            m.IsIntro,
		IntroRateCents:     m.IntroRateCents,
		MeetingLink:        m.MeetingLink,
		RecordingURL:       m.RecordingURL,
		CancellationReason: m.CancellationReason,
		CancelledAt:        m.CancelledAt,
		RefundAmountCents:  m.RefundAmountCents,
		RescheduledFromID:  rescheduledFromID,
		RescheduleReason:   m.RescheduleReason,
		Capacity:           m.Capacity,
		BufferMinutes:      m.BufferMinutes,
		IsRecurring:        m.IsRecurring,
		RecurringGroupID:   recurringGroupID,
		GoalStatus:         m.GoalStatus,
		Topic:              topic,
		Notes:              notes,
		MentorName:         mentorName,
		MentorAvatar:       mentorProf.AvatarURL,
		MentorTitle:        mentorProf.ExperienceLevel,
		MenteeName:         menteeName,
		MenteeAvatar:       menteeProf.AvatarURL,
		MenteeTitle:        menteeTitle,
		MenteeCompany:      menteeCompany,
		MenteeBio:          menteeProf.Bio,
		MenteeEmail:        menteeUser.Email,
		CreatedAt:          m.CreatedAt,
		UpdatedAt:          m.UpdatedAt,
	}, nil
}

func (r *postgresSessionRepository) UpdateSessionStatus(ctx context.Context, id, status, reason string, cancelledAt *time.Time, refundCents int64) error {
	actualStatus := status
	bookingStatus := "confirmed"
	switch status {
	case "scheduled", "confirmed":
		actualStatus = "scheduled"
		bookingStatus = "confirmed"
	case "cancelled":
		actualStatus = "cancelled"
		bookingStatus = "rejected"
	}

	updates := map[string]interface{}{
		"status":         actualStatus,
		"booking_status": bookingStatus,
		"updated_at":     time.Now().UTC(),
	}
	if reason != "" {
		updates["cancellation_reason"] = reason
	}
	if cancelledAt != nil {
		updates["cancelled_at"] = cancelledAt
	}
	if refundCents > 0 {
		updates["refund_amount_cents"] = refundCents
	}
	res := r.db.WithContext(ctx).Model(&models.Session{}).Where("id = ?", id).Updates(updates)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrSessionNotFound
	}
	return nil
}

func (r *postgresSessionRepository) UpdateSessionMeetingLink(ctx context.Context, id, meetingLink string) error {
	return r.db.WithContext(ctx).Model(&models.Session{}).Where("id = ?", id).Update("meeting_link", meetingLink).Error
}

func (r *postgresSessionRepository) RescheduleSession(ctx context.Context, oldSessionID string, newSession *domain.Session) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if r.db.Dialector != nil && r.db.Dialector.Name() == "postgres" {
			lockKey := fmt.Sprintf("%s:%s", newSession.MentorID, newSession.SessionDate)
			if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtext(?))", lockKey).Error; err != nil {
				return err
			}
		}

		var overlapCount int64
		qOverlap := tx.Model(&models.Session{}).
			Where("mentor_id = ? AND session_date = ? AND status = 'scheduled' AND id != ?", newSession.MentorID, newSession.SessionDate, oldSessionID)

		if r.db.Dialector != nil && r.db.Dialector.Name() == "postgres" {
			qOverlap = qOverlap.Where("start_time::time < ?::time AND end_time::time > ?::time", newSession.EndTime, newSession.StartTime)
		} else {
			qOverlap = qOverlap.Where("start_time < ? AND end_time > ?", newSession.EndTime, newSession.StartTime)
		}

		err := qOverlap.Count(&overlapCount).Error
		if err != nil {
			return err
		}
		if overlapCount > 0 {
			return domain.ErrDoubleBooking
		}

		now := time.Now().UTC()
		err = tx.Model(&models.Session{}).Where("id = ?", oldSessionID).
			Updates(map[string]interface{}{
				"status":            "rescheduled",
				"cancelled_at":      now,
				"reschedule_reason": newSession.RescheduleReason,
				"updated_at":        now,
			}).Error
		if err != nil {
			return err
		}

		var oldID *string
		if oldSessionID != "" {
			oldID = &oldSessionID
		}

		m := &models.Session{
			MenteeID:          newSession.MenteeID,
			MentorID:          newSession.MentorID,
			SessionDate:       newSession.SessionDate,
			StartTime:         newSession.StartTime,
			EndTime:           newSession.EndTime,
			Timezone:          newSession.Timezone,
			MeetingLink:       newSession.MeetingLink,
			RescheduledFromID: oldID,
			RescheduleReason:  newSession.RescheduleReason,
			Topic:             newSession.Topic,
			Notes:             newSession.Notes,
			Status:            "scheduled",
		}
		if err := tx.Create(m).Error; err != nil {
			return err
		}
		newSession.ID = m.ID
		newSession.Status = m.Status
		newSession.CreatedAt = m.CreatedAt
		newSession.UpdatedAt = m.UpdatedAt
		return nil
	})
}

// AddParticipant for group sessions
func (r *postgresSessionRepository) AddParticipant(ctx context.Context, p *domain.SessionParticipant) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing models.SessionParticipant
		err := tx.Where("session_id = ? AND user_id = ?", p.SessionID, p.UserID).First(&existing).Error
		if err == nil {
			p.ID = existing.ID
			p.JoinedAt = existing.JoinedAt
			return nil
		}

		var session models.Session
		if err := tx.Where("id = ?", p.SessionID).First(&session).Error; err != nil {
			return err
		}

		if session.Capacity > 0 {
			var currentCount int64
			if err := tx.Model(&models.SessionParticipant{}).Where("session_id = ? AND status != 'cancelled'", p.SessionID).Count(&currentCount).Error; err != nil {
				return err
			}
			if int(currentCount) >= session.Capacity {
				return domain.ErrSessionFull
			}
		}

		m := &models.SessionParticipant{
			SessionID: p.SessionID,
			UserID:    p.UserID,
			Status:    "registered",
			JoinedAt:  time.Now().UTC(),
		}
		if err := tx.Create(m).Error; err != nil {
			return err
		}
		p.ID = m.ID
		p.JoinedAt = m.JoinedAt
		return nil
	})
}

func (r *postgresSessionRepository) DeductPackageCredit(ctx context.Context, userID, mentorID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var credit models.SessionCredit
		err := tx.
			Where("user_id = ? AND mentor_id = ? AND credits_used < credits_total AND (expires_at IS NULL OR expires_at > ?)", userID, mentorID, time.Now().UTC()).
			Order("expires_at ASC").
			First(&credit).Error
		if err != nil {
			return errors.New("no valid package credits available for this mentor")
		}
		res := tx.Model(&models.SessionCredit{}).
			Where("id = ? AND credits_used < credits_total", credit.ID).
			UpdateColumn("credits_used", gorm.Expr("credits_used + 1"))
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return errors.New("no valid package credits available for this mentor")
		}
		return nil
	})
}

func (r *postgresSessionRepository) RemoveParticipant(ctx context.Context, sessionID, userID string) error {
	res := r.db.WithContext(ctx).
		Where("session_id = ? AND user_id = ?", sessionID, userID).
		Delete(&models.SessionParticipant{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("you are not registered in this group session")
	}
	return nil
}

func (r *postgresSessionRepository) GetParticipants(ctx context.Context, sessionID string) ([]domain.SessionParticipant, error) {
	var rows []models.SessionParticipant
	if err := r.db.WithContext(ctx).Where("session_id = ?", sessionID).Find(&rows).Error; err != nil {
		return nil, err
	}
	res := make([]domain.SessionParticipant, len(rows))
	for i, r := range rows {
		res[i] = domain.SessionParticipant{
			ID:        r.ID,
			SessionID: r.SessionID,
			UserID:    r.UserID,
			Status:    r.Status,
			JoinedAt:  r.JoinedAt,
		}
	}
	return res, nil
}

func (r *postgresSessionRepository) ListGroupSessions(ctx context.Context, mentorID string) ([]domain.Session, error) {
	var rows []models.Session
	q := r.db.WithContext(ctx).
		Where("capacity > 1 AND status = 'scheduled'").
		Order("session_date ASC, start_time ASC")
	if mentorID != "" {
		q = q.Where("mentor_id = ?", mentorID)
	}
	if err := q.Find(&rows).Error; err != nil {
		return nil, err
	}

	mentorIDs := make([]string, 0, len(rows))
	sessionIDs := make([]string, 0, len(rows))
	for _, s := range rows {
		if s.MentorID != "" {
			mentorIDs = append(mentorIDs, s.MentorID)
		}
		sessionIDs = append(sessionIDs, s.ID)
	}

	userMap := make(map[string]models.User)
	profileMap := make(map[string]models.Profile)
	countMap := make(map[string]int64)

	if len(mentorIDs) > 0 {
		var usrs []models.User
		if err := r.db.WithContext(ctx).Where("id IN (?)", mentorIDs).Find(&usrs).Error; err == nil {
			for _, u := range usrs {
				userMap[u.ID] = u
			}
		}
		var profs []models.Profile
		if err := r.db.WithContext(ctx).Where("user_id IN (?)", mentorIDs).Find(&profs).Error; err == nil {
			for _, p := range profs {
				profileMap[p.UserID] = p
			}
		}
	}

	if len(sessionIDs) > 0 {
		type countRow struct {
			SessionID string
			Cnt       int64
		}
		var counts []countRow
		if err := r.db.WithContext(ctx).Model(&models.SessionParticipant{}).
			Select("session_id, COUNT(*) as cnt").
			Where("session_id IN (?) AND status != 'cancelled'", sessionIDs).
			Group("session_id").
			Scan(&counts).Error; err == nil {
			for _, c := range counts {
				countMap[c.SessionID] = c.Cnt
			}
		}
	}

	out := make([]domain.Session, len(rows))
	for i, m := range rows {
		u := userMap[m.MentorID]
		p := profileMap[m.MentorID]
		mentorName := strings.TrimSpace(p.FirstName + " " + p.LastName)
		if mentorName == "" && u.Email != "" {
			mentorName = strings.Split(u.Email, "@")[0]
		}
		if mentorName == "" {
			mentorName = "Mentor"
		}
		out[i] = domain.Session{
			ID:               m.ID,
			MenteeID:         m.MenteeID,
			MentorID:         m.MentorID,
			SessionDate:      m.SessionDate,
			StartTime:        m.StartTime,
			EndTime:          m.EndTime,
			Timezone:         m.Timezone,
			Status:           m.Status,
			BookingStatus:    m.BookingStatus,
			MeetingLink:      m.MeetingLink,
			Capacity:         m.Capacity,
			ParticipantCount: countMap[m.ID],
			Topic:            m.Topic,
			Notes:            m.Notes,
			MentorName:       mentorName,
			MentorAvatar:     p.AvatarURL,
			MentorTitle:      p.ExperienceLevel,
			CreatedAt:        m.CreatedAt,
			UpdatedAt:        m.UpdatedAt,
		}
	}
	return out, nil
}

func (r *postgresSessionRepository) GetParticipantCount(ctx context.Context, sessionID string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.SessionParticipant{}).
		Where("session_id = ? AND status != 'cancelled'", sessionID).
		Count(&count).Error
	return count, err
}

func (r *postgresSessionRepository) CreateRecurringSeries(ctx context.Context, rec *domain.RecurringSession) error {
	m := &models.RecurringSession{
		MentorID:    rec.MentorID,
		MenteeID:    rec.MenteeID,
		DayOfWeek:   rec.DayOfWeek,
		StartTime:   rec.StartTime,
		EndTime:     rec.EndTime,
		TotalWeeks:  rec.TotalWeeks,
		CurrentWeek: rec.CurrentWeek,
		Status:      "active",
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	rec.ID = m.ID
	rec.CreatedAt = m.CreatedAt
	return nil
}

func (r *postgresSessionRepository) GetRecurringSeries(ctx context.Context, id string) (*domain.RecurringSession, error) {
	var m models.RecurringSession
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&m).Error; err != nil {
		return nil, err
	}
	return &domain.RecurringSession{
		ID:          m.ID,
		MentorID:    m.MentorID,
		MenteeID:    m.MenteeID,
		DayOfWeek:   m.DayOfWeek,
		StartTime:   m.StartTime,
		EndTime:     m.EndTime,
		TotalWeeks:  m.TotalWeeks,
		CurrentWeek: m.CurrentWeek,
		Status:      m.Status,
		CreatedAt:   m.CreatedAt,
	}, nil
}

func (r *postgresSessionRepository) SavePrework(ctx context.Context, p *domain.SessionPrework) error {
	var existing models.SessionPrework
	err := r.db.WithContext(ctx).Where("session_id = ?", p.SessionID).First(&existing).Error
	now := time.Now().UTC()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			m := &models.SessionPrework{
				SessionID:  p.SessionID,
				AgendaJSON: p.AgendaJSON,
				Notes:      p.Notes,
				Status:     p.Status,
				CreatedAt:  now,
				UpdatedAt:  now,
			}
			if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
				return err
			}
			p.ID = m.ID
			p.CreatedAt = now
			p.UpdatedAt = now
			return nil
		}
		return err
	}
	existing.AgendaJSON = p.AgendaJSON
	existing.Notes = p.Notes
	existing.Status = p.Status
	existing.UpdatedAt = now
	return r.db.WithContext(ctx).Save(&existing).Error
}

func (r *postgresSessionRepository) GetPrework(ctx context.Context, sessionID string) (*domain.SessionPrework, error) {
	var m models.SessionPrework
	if err := r.db.WithContext(ctx).Where("session_id = ?", sessionID).First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &domain.SessionPrework{
				SessionID: sessionID,
				Status:    "draft",
			}, nil
		}
		return nil, err
	}
	return &domain.SessionPrework{
		ID:         m.ID,
		SessionID:  m.SessionID,
		AgendaJSON: m.AgendaJSON,
		Notes:      m.Notes,
		Status:     m.Status,
		CreatedAt:  m.CreatedAt,
		UpdatedAt:  m.UpdatedAt,
	}, nil
}

func (r *postgresSessionRepository) CreateGoal(ctx context.Context, g *domain.SessionGoal) error {
	m := &models.SessionGoal{
		SessionID: g.SessionID,
		GoalText:  g.GoalText,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	g.ID = m.ID
	g.CreatedAt = m.CreatedAt
	return nil
}

func (r *postgresSessionRepository) GetGoals(ctx context.Context, sessionID string) ([]domain.SessionGoal, error) {
	var rows []models.SessionGoal
	if err := r.db.WithContext(ctx).Where("session_id = ?", sessionID).Find(&rows).Error; err != nil {
		return nil, err
	}
	res := make([]domain.SessionGoal, len(rows))
	for i, r := range rows {
		res[i] = domain.SessionGoal{
			ID:          r.ID,
			SessionID:   r.SessionID,
			GoalText:    r.GoalText,
			MenteeScore: r.MenteeScore,
			MentorScore: r.MentorScore,
			CreatedAt:   r.CreatedAt,
		}
	}
	return res, nil
}

func (r *postgresSessionRepository) UpdateGoalScore(ctx context.Context, goalID string, isMentor bool, score int) error {
	col := "mentee_score"
	if isMentor {
		col = "mentor_score"
	}
	return r.db.WithContext(ctx).Model(&models.SessionGoal{}).
		Where("id = ?", goalID).
		Update(col, score).Error
}

func (r *postgresSessionRepository) SaveNote(ctx context.Context, note *domain.SessionNote) error {
	m := &models.SessionNote{
		SessionID: note.SessionID,
		AuthorID:  note.AuthorID,
		Content:   note.Content,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	note.ID = m.ID
	note.CreatedAt = m.CreatedAt

	// Index in vector store locally for semantic search
	vecStr := vector.VectorToString(vector.SimpleEmbedder(note.Content, vector.DefaultVectorDim))
	_ = r.SaveVector(ctx, note.SessionID, note.Content, vecStr)
	return nil
}

func (r *postgresSessionRepository) GetNotes(ctx context.Context, sessionID string) ([]domain.SessionNote, error) {
	var rows []models.SessionNote
	if err := r.db.WithContext(ctx).Where("session_id = ?", sessionID).Order("created_at ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	res := make([]domain.SessionNote, len(rows))
	for i, r := range rows {
		res[i] = domain.SessionNote{
			ID:        r.ID,
			SessionID: r.SessionID,
			AuthorID:  r.AuthorID,
			Content:   r.Content,
			CreatedAt: r.CreatedAt,
		}
	}
	return res, nil
}

func (r *postgresSessionRepository) SaveVector(ctx context.Context, sessionID, chunkText, embeddingVector string) error {
	sv := &models.SessionVector{
		SessionID:       sessionID,
		ChunkText:       chunkText,
		EmbeddingVector: embeddingVector,
		CreatedAt:       time.Now().UTC(),
	}
	return r.db.WithContext(ctx).Create(sv).Error
}

func (r *postgresSessionRepository) SearchVectors(ctx context.Context, sessionID string, queryVec []float64, topK int) ([]string, error) {
	var rows []models.SessionVector
	q := r.db.WithContext(ctx)
	if sessionID != "" {
		q = q.Where("session_id = ?", sessionID)
	}
	if err := q.Find(&rows).Error; err != nil {
		return nil, err
	}

	type Scored struct {
		Text  string
		Score float64
	}
	var scored []Scored
	for _, r := range rows {
		v := vector.StringToVector(r.EmbeddingVector)
		sim := vector.CosineSimilarity(queryVec, v)
		scored = append(scored, Scored{Text: r.ChunkText, Score: sim})
	}

	sort.Slice(scored, func(i, j int) bool {
		return scored[i].Score > scored[j].Score
	})

	if len(scored) > topK {
		scored = scored[:topK]
	}

	results := make([]string, len(scored))
	for i, s := range scored {
		results[i] = s.Text
	}
	return results, nil
}

func (r *postgresSessionRepository) SetCancellationPolicy(ctx context.Context, policy *domain.CancellationPolicy) error {
	var existing models.CancellationPolicy
	err := r.db.WithContext(ctx).Where("mentor_id = ?", policy.MentorID).First(&existing).Error
	now := time.Now().UTC()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			m := &models.CancellationPolicy{
				MentorID:         policy.MentorID,
				NoticeHours:      policy.NoticeHours,
				RefundPercentage: policy.RefundPercentage,
				CreatedAt:        now,
				UpdatedAt:        now,
			}
			if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
				return err
			}
			policy.ID = m.ID
			policy.CreatedAt = now
			return nil
		}
		return err
	}
	existing.NoticeHours = policy.NoticeHours
	existing.RefundPercentage = policy.RefundPercentage
	existing.UpdatedAt = now
	return r.db.WithContext(ctx).Save(&existing).Error
}

func (r *postgresSessionRepository) GetCancellationPolicy(ctx context.Context, mentorID string) (*domain.CancellationPolicy, error) {
	var m models.CancellationPolicy
	if err := r.db.WithContext(ctx).Where("mentor_id = ?", mentorID).First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &domain.CancellationPolicy{
				MentorID:         mentorID,
				NoticeHours:      24,
				RefundPercentage: 100,
			}, nil
		}
		return nil, err
	}
	return &domain.CancellationPolicy{
		ID:               m.ID,
		MentorID:         m.MentorID,
		NoticeHours:      m.NoticeHours,
		RefundPercentage: m.RefundPercentage,
		CreatedAt:        m.CreatedAt,
		UpdatedAt:        m.UpdatedAt,
	}, nil
}

func (r *postgresSessionRepository) SaveQuickFeedback(ctx context.Context, sessionID, userID string, score int) error {
	qf := &models.QuickFeedback{
		SessionID: sessionID,
		UserID:    userID,
		Score:     score,
	}
	return r.db.WithContext(ctx).Where("session_id = ? AND user_id = ?", sessionID, userID).
		Assign(models.QuickFeedback{Score: score}).
		FirstOrCreate(qf).Error
}

func (r *postgresSessionRepository) GetQuickFeedback(ctx context.Context, sessionID string) ([]models.QuickFeedback, error) {
	var list []models.QuickFeedback
	err := r.db.WithContext(ctx).Where("session_id = ?", sessionID).Find(&list).Error
	return list, err
}

func (r *postgresSessionRepository) SaveAgenda(ctx context.Context, sessionID, title string, items []domain.CreateAgendaItemRequest) (*domain.AgendaDTO, error) {
	// Create or find agenda
	var agenda models.SessionAgenda
	err := r.db.WithContext(ctx).Where("session_id = ?", sessionID).First(&agenda).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			agenda = models.SessionAgenda{
				SessionID: sessionID,
				Title:     title,
				CreatedAt: time.Now().UTC(),
			}
			if err := r.db.WithContext(ctx).Create(&agenda).Error; err != nil {
				return nil, err
			}
		} else {
			return nil, err
		}
	} else {
		agenda.Title = title
		_ = r.db.WithContext(ctx).Save(&agenda).Error
		// Clear existing items if re-creating
		_ = r.db.WithContext(ctx).Where("agenda_id = ?", agenda.ID).Delete(&models.SessionAgendaItem{}).Error
	}

	agendaItems := make([]models.SessionAgendaItem, len(items))
	dtoItems := make([]domain.AgendaItemDTO, len(items))
	for i, it := range items {
		dur := it.DurationMins
		if dur <= 0 {
			dur = 10
		}
		agendaItems[i] = models.SessionAgendaItem{
			AgendaID:     agenda.ID,
			Title:        it.Title,
			DurationMins: dur,
			ItemOrder:    i,
			IsCompleted:  false,
			Notes:        it.Notes,
			CreatedAt:    time.Now().UTC(),
		}
	}
	if len(agendaItems) > 0 {
		if err := r.db.WithContext(ctx).Create(&agendaItems).Error; err != nil {
			return nil, err
		}
		for i, it := range agendaItems {
			dtoItems[i] = domain.AgendaItemDTO{
				ID:           it.ID,
				Title:        it.Title,
				DurationMins: it.DurationMins,
				ItemOrder:    it.ItemOrder,
				IsCompleted:  it.IsCompleted,
				Notes:        it.Notes,
			}
		}
	}

	return &domain.AgendaDTO{
		ID:        agenda.ID,
		SessionID: agenda.SessionID,
		Title:     agenda.Title,
		Items:     dtoItems,
	}, nil
}

func (r *postgresSessionRepository) GetAgenda(ctx context.Context, sessionID string) (*domain.AgendaDTO, error) {
	var agenda models.SessionAgenda
	if err := r.db.WithContext(ctx).Preload("Items", func(db *gorm.DB) *gorm.DB {
		return db.Order("item_order ASC")
	}).Where("session_id = ?", sessionID).First(&agenda).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	dtoItems := make([]domain.AgendaItemDTO, len(agenda.Items))
	for i, it := range agenda.Items {
		dtoItems[i] = domain.AgendaItemDTO{
			ID:           it.ID,
			Title:        it.Title,
			DurationMins: it.DurationMins,
			ItemOrder:    it.ItemOrder,
			IsCompleted:  it.IsCompleted,
			Notes:        it.Notes,
		}
	}

	return &domain.AgendaDTO{
		ID:        agenda.ID,
		SessionID: agenda.SessionID,
		Title:     agenda.Title,
		Items:     dtoItems,
	}, nil
}

func (r *postgresSessionRepository) CompleteAgendaItem(ctx context.Context, itemID string, completed bool) error {
	return r.db.WithContext(ctx).Model(&models.SessionAgendaItem{}).
		Where("id = ?", itemID).
		Update("is_completed", completed).Error
}

func (r *postgresSessionRepository) SaveWorkspace(ctx context.Context, sessionID, editorID string, req *domain.UpdateWorkspaceRequest) (*domain.WorkspaceDTO, error) {
	var ws models.SessionWorkspace
	now := time.Now().UTC()
	err := r.db.WithContext(ctx).Where("session_id = ?", sessionID).First(&ws).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ws = models.SessionWorkspace{
				SessionID:       sessionID,
				CodeLanguage:    req.CodeLanguage,
				SourceCode:      req.SourceCode,
				ExecutionOutput: req.ExecutionOutput,
				WhiteboardState: req.WhiteboardState,
				LastEditedBy:    editorID,
				UpdatedAt:       now,
			}
			if err := r.db.WithContext(ctx).Create(&ws).Error; err != nil {
				return nil, err
			}
		} else {
			return nil, err
		}
	} else {
		if req.CodeLanguage != "" {
			ws.CodeLanguage = req.CodeLanguage
		}
		ws.SourceCode = req.SourceCode
		ws.ExecutionOutput = req.ExecutionOutput
		ws.WhiteboardState = req.WhiteboardState
		ws.LastEditedBy = editorID
		ws.UpdatedAt = now
		if err := r.db.WithContext(ctx).Save(&ws).Error; err != nil {
			return nil, err
		}
	}

	return &domain.WorkspaceDTO{
		SessionID:       ws.SessionID,
		CodeLanguage:    ws.CodeLanguage,
		SourceCode:      ws.SourceCode,
		ExecutionOutput: ws.ExecutionOutput,
		WhiteboardState: ws.WhiteboardState,
		LastEditedBy:    ws.LastEditedBy,
		UpdatedAt:       ws.UpdatedAt,
	}, nil
}

func (r *postgresSessionRepository) GetWorkspace(ctx context.Context, sessionID string) (*domain.WorkspaceDTO, error) {
	var ws models.SessionWorkspace
	if err := r.db.WithContext(ctx).Where("session_id = ?", sessionID).First(&ws).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &domain.WorkspaceDTO{
				SessionID:    sessionID,
				CodeLanguage: "golang",
				UpdatedAt:    time.Now().UTC(),
			}, nil
		}
		return nil, err
	}
	return &domain.WorkspaceDTO{
		SessionID:       ws.SessionID,
		CodeLanguage:    ws.CodeLanguage,
		SourceCode:      ws.SourceCode,
		ExecutionOutput: ws.ExecutionOutput,
		WhiteboardState: ws.WhiteboardState,
		LastEditedBy:    ws.LastEditedBy,
		UpdatedAt:       ws.UpdatedAt,
	}, nil
}
