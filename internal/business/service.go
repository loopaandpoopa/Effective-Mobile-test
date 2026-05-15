package business

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	bizmodels "effective-mobile-test/internal/business/models"
)

var (
	ErrNotFound      = errors.New("subscription not found")
	ErrInvalidPeriod = errors.New("to must not be before from")
)

const defaultListLimit = 50
const maxListLimit = 200

type SubscriptionProcessor interface {
	Create(ctx context.Context, sub bizmodels.Subscription) (bizmodels.Subscription, error)
	Get(ctx context.Context, id uuid.UUID) (bizmodels.Subscription, error)
	Update(ctx context.Context, id uuid.UUID, sub bizmodels.Subscription) (bizmodels.Subscription, error)
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, limit, offset int) ([]bizmodels.Subscription, error)
	ListOverlapping(ctx context.Context, from, to bizmodels.Period, userID *uuid.UUID, serviceName *string) ([]bizmodels.Subscription, error)
}

type Service struct {
	repo SubscriptionProcessor
}

func NewService(repo SubscriptionProcessor) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, sub bizmodels.Subscription) (bizmodels.Subscription, error) {
	if sub.ID == uuid.Nil {
		sub.ID = uuid.New()
	}
	if sub.CreatedAt.IsZero() {
		sub.CreatedAt = time.Now().UTC()
	}
	return s.repo.Create(ctx, sub)
}

func (s *Service) Get(ctx context.Context, id uuid.UUID) (bizmodels.Subscription, error) {
	return s.repo.Get(ctx, id)
}

func (s *Service) Update(ctx context.Context, id uuid.UUID, sub bizmodels.Subscription) (bizmodels.Subscription, error) {
	return s.repo.Update(ctx, id, sub)
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context, limit, offset int) ([]bizmodels.Subscription, error) {
	if limit <= 0 {
		limit = defaultListLimit
	}
	if limit > maxListLimit {
		limit = maxListLimit
	}
	if offset < 0 {
		offset = 0
	}
	return s.repo.List(ctx, limit, offset)
}

func (s *Service) TotalInPeriod(ctx context.Context, from, to bizmodels.Period, userID *uuid.UUID, serviceName *string) (int64, error) {
	if bizmodels.PeriodBefore(to, from) {
		return 0, ErrInvalidPeriod
	}
	subs, err := s.repo.ListOverlapping(ctx, from, to, userID, serviceName)
	if err != nil {
		return 0, err
	}
	var sum int64
	for _, sub := range subs {
		n := bizmodels.OverlapMonths(&sub.StartMonth, sub.EndMonth, from, to)
		sum += int64(sub.Price) * int64(n)
	}
	return sum, nil
}

