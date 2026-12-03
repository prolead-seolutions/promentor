package usecase

import (
	"context"
	"errors"

	"promentor/internal/review/domain"
	sessionDomain "promentor/internal/session/domain"
	"promentor/pkg/sanitize"
	"promentor/pkg/vector"
)

type reviewUsecase struct {
	repo        domain.ReviewRepository
	sessionRepo sessionDomain.SessionRepository
}

func NewReviewUsecase(r domain.ReviewRepository, sr sessionDomain.SessionRepository) domain.ReviewUsecase {
	return &reviewUsecase{
		repo:        r,
		sessionRepo: sr,
	}
}

func (u *reviewUsecase) SubmitReview(ctx context.Context, reviewerID string, req *domain.CreateReviewRequest) (*domain.Review, error) {
	if req.Rating < 1 || req.Rating > 5 {
		return nil, errors.New("rating must be between 1 and 5")
	}

	session, err := u.sessionRepo.GetSessionByID(ctx, req.SessionID)
	if err != nil {
		return nil, err
	}
	if session.Status != "completed" {
		return nil, domain.ErrUncompletedSession
	}

	if session.MenteeID != reviewerID && session.MentorID != reviewerID {
		return nil, domain.ErrInvalidParticipant
	}
	targetRevieweeID := session.MentorID
	if reviewerID == session.MentorID {
		targetRevieweeID = session.MenteeID
	}
	if req.RevieweeID != "" && req.RevieweeID != targetRevieweeID {
		return nil, errors.New("reviewee_id does not match the counterparty participant of this session")
	}

	hasReviewed, err := u.repo.HasReviewedSession(ctx, req.SessionID, reviewerID)
	if err == nil && hasReviewed {
		return nil, domain.ErrDuplicateReview
	}

	cleanComment := sanitize.HTML(req.Comment)

	rev := &domain.Review{
		SessionID:           req.SessionID,
		ReviewerID:          reviewerID,
		RevieweeID:          targetRevieweeID,
		Rating:              req.Rating,
		RatingCommunication: req.RatingCommunication,
		RatingExpertise:     req.RatingExpertise,
		RatingPreparedness:  req.RatingPreparedness,
		RatingValue:         req.RatingValue,
		Comment:             cleanComment,
		VideoTestimonialURL: req.VideoTestimonialURL,
		IsVerified:          true,
	}

	if err := u.repo.CreateReview(ctx, rev); err != nil {
		return nil, err
	}

	return rev, nil
}

func (u *reviewUsecase) ReplyReview(ctx context.Context, reviewID, mentorID string, req *domain.ReplyReviewRequest) (*domain.Review, error) {
	cleanReply := sanitize.HTML(req.Reply)
	if cleanReply == "" {
		return nil, errors.New("reply text cannot be empty")
	}

	rev, err := u.repo.GetReviewByID(ctx, reviewID)
	if err != nil {
		return nil, err
	}

	if rev.RevieweeID != mentorID {
		return nil, domain.ErrMentorReplyForbidden
	}

	if rev.MentorReply != "" {
		return nil, errors.New("a reply has already been submitted for this review")
	}

	if err := u.repo.AddMentorReply(ctx, reviewID, cleanReply); err != nil {
		return nil, err
	}

	rev.MentorReply = cleanReply
	return rev, nil
}

func (u *reviewUsecase) GetUserReviews(ctx context.Context, userID string, limit, offset int) ([]domain.Review, error) {
	return u.repo.GetReviewsByUser(ctx, userID, limit, offset)
}

func (u *reviewUsecase) GetSessionReview(ctx context.Context, sessionID, reviewerID string) (*domain.Review, error) {
	return u.repo.GetReviewBySession(ctx, sessionID, reviewerID)
}

func (u *reviewUsecase) FlagReview(ctx context.Context, id, reason string) error {
	if reason == "" {
		return errors.New("reason is required to flag a review")
	}
	return u.repo.FlagReview(ctx, id, reason)
}

func (u *reviewUsecase) SuggestReplyTemplates(ctx context.Context, reviewID string) ([]domain.ResponseTemplate, error) {
	rev, err := u.repo.GetReviewByID(ctx, reviewID)
	if err != nil {
		return nil, err
	}

	text := rev.Comment
	if text == "" {
		text = "great helpful insightful mentorship session"
	}
	qVec := vector.SimpleEmbedder(text, vector.DefaultVectorDim)
	return u.repo.GetSuggestedTemplates(ctx, qVec, 3)
}
