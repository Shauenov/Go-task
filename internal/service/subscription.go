package service

import (
	"context"
	"fmt"
	"time"

	"subscription-service/internal/model"
	"subscription-service/internal/repository"

	"github.com/google/uuid"
)

type SubscriptionService struct {
	repo *repository.SubscriptionRepository
}

func NewSubscriptionService(repo *repository.SubscriptionRepository) *SubscriptionService {
	return &SubscriptionService{repo}
}

func (s *SubscriptionService) Create(ctx context.Context, req model.CreateSubscriptionRequest) (uuid.UUID, error) {
	startDate, err := parseDate(req.StartDate)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid start_date format (expected MM-YYYY): %w", err)
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid user_id: %w", err)
	}

	sub := &model.Subscription{
		ID:          uuid.New(),
		UserID:      userID,
		ServiceName: req.ServiceName,
		Price:       req.Price,
		StartDate:   startDate,
	}

	if err := s.repo.Create(ctx, sub); err != nil {
		return uuid.Nil, err
	}

	return sub.ID, nil
}

func (s *SubscriptionService) Get(ctx context.Context, id uuid.UUID) (*model.Subscription, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *SubscriptionService) List(ctx context.Context, limit, offset int) ([]model.Subscription, error) {
	return s.repo.List(ctx, limit, offset)
}

func (s *SubscriptionService) Update(ctx context.Context, id uuid.UUID, req model.UpdateSubscriptionRequest) error {
	sub, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if req.ServiceName != nil {
		sub.ServiceName = *req.ServiceName
	}
	if req.Price != nil {
		sub.Price = *req.Price
	}
	if req.StartDate != nil {
		date, err := parseDate(*req.StartDate)
		if err != nil {
			return fmt.Errorf("invalid start_date: %w", err)
		}
		sub.StartDate = date
	}
	if req.EndDate != nil {
		date, err := parseDate(*req.EndDate)
		if err != nil {
			return fmt.Errorf("invalid end_date: %w", err)
		}
		sub.EndDate = &date
	}

	return s.repo.Update(ctx, sub)
}

func (s *SubscriptionService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func (s *SubscriptionService) GetTotalCost(ctx context.Context, userIDStr string, periodStartStr, periodEndStr string, serviceName *string, proRate bool) (model.TotalCostResponse, error) {
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return model.TotalCostResponse{}, fmt.Errorf("invalid user_id: %w", err)
	}

	// Parsing period dates. Since the prompt example for start_date is MM-YYYY,
	// but period usually implies exact dates, let's look at the example: 
	// "Query Params: user_id (required), period_start (date), period_end (date)"
	// Implementation: Support YYYY-MM-DD
	pStart, err := time.Parse("2006-01-02", periodStartStr)
	if err != nil {
		return model.TotalCostResponse{}, fmt.Errorf("invalid period_start (expected YYYY-MM-DD): %w", err)
	}
	pEnd, err := time.Parse("2006-01-02", periodEndStr)
	if err != nil {
		return model.TotalCostResponse{}, fmt.Errorf("invalid period_end (expected YYYY-MM-DD): %w", err)
	}

	var total int
	if proRate {
		total, err = s.repo.GetTotalCostProRated(ctx, userID, pStart, pEnd, serviceName)
	} else {
		total, err = s.repo.GetTotalCost(ctx, userID, pStart, pEnd, serviceName)
	}
	
	if err != nil {
		return model.TotalCostResponse{}, err
    }

	return model.TotalCostResponse{
		UserID:     userIDStr,
		TotalSpent: total,
		Currency:   "RUB",
	}, nil
}

// parseDate converts "MM-YYYY" to time.Time (first day of the month)
func parseDate(dateStr string) (time.Time, error) {
	t, err := time.Parse("01-2006", dateStr)
	if err != nil {
		return time.Time{}, err
    }
	return t, nil
}
