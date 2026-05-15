package storage

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"effective-mobile-test/internal/business"
	bizmodels "effective-mobile-test/internal/business/models"
	stmodels "effective-mobile-test/internal/storage/models"
)

const subscriptionTable = "subscriptions"

type Store struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Create(ctx context.Context, sub bizmodels.Subscription) (bizmodels.Subscription, error) {
	row := toRow(sub)
	if err := s.db.WithContext(ctx).Table(subscriptionTable).Create(&row).Error; err != nil {
		return bizmodels.Subscription{}, err
	}
	return toDomain(row), nil
}

func (s *Store) Get(ctx context.Context, id uuid.UUID) (bizmodels.Subscription, error) {
	var row stmodels.SubscriptionRow
	if err := s.db.WithContext(ctx).Table(subscriptionTable).Where("id = ?", id).First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return bizmodels.Subscription{}, business.ErrNotFound
		}
		return bizmodels.Subscription{}, err
	}
	return toDomain(row), nil
}

func (s *Store) Update(ctx context.Context, id uuid.UUID, sub bizmodels.Subscription) (bizmodels.Subscription, error) {
	row := toRow(sub)
	row.ID = id
	res := s.db.WithContext(ctx).Table(subscriptionTable).Where("id = ?", id).Updates(map[string]any{
		"service_name": row.ServiceName,
		"price":        row.Price,
		"user_id":      row.UserID,
		"start_month":  row.StartMonth,
		"end_month":    row.EndMonth,
	})
	if res.Error != nil {
		if errors.Is(res.Error, gorm.ErrRecordNotFound) {
			return bizmodels.Subscription{}, business.ErrNotFound
		}
		return bizmodels.Subscription{}, res.Error
	}
	if res.RowsAffected == 0 {
		return bizmodels.Subscription{}, business.ErrNotFound
	}
	out, err := s.Get(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return bizmodels.Subscription{}, business.ErrNotFound
		}
		return bizmodels.Subscription{}, err
	}
	return out, nil
}

func (s *Store) Delete(ctx context.Context, id uuid.UUID) error {
	res := s.db.WithContext(ctx).Table(subscriptionTable).Where("id = ?", id).Delete(&stmodels.SubscriptionRow{})
	if res.Error != nil {
		if errors.Is(res.Error, gorm.ErrRecordNotFound) {
			return business.ErrNotFound
		}
		return res.Error
	}
	if res.RowsAffected == 0 {
		return business.ErrNotFound
	}
	return nil
}

func (s *Store) List(ctx context.Context, limit, offset int) ([]bizmodels.Subscription, error) {
	var rows []stmodels.SubscriptionRow
	if err := s.db.WithContext(ctx).Table(subscriptionTable).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]bizmodels.Subscription, 0, len(rows))
	for _, r := range rows {
		out = append(out, toDomain(r))
	}
	return out, nil
}

func (s *Store) ListOverlapping(ctx context.Context, from, to bizmodels.Period, userID *uuid.UUID, serviceName *string) ([]bizmodels.Subscription, error) {
	queryStart := time.Date(from.Year, time.Month(from.Month), 1, 0, 0, 0, 0, time.UTC)
	queryEnd := time.Date(to.Year, time.Month(to.Month), 1, 0, 0, 0, 0, time.UTC).AddDate(0, 1, -1)

	q := s.db.WithContext(ctx).Table(subscriptionTable).
		Where("start_month <= ?", queryEnd).
		Where("end_month IS NULL OR end_month >= ?", queryStart)

	if userID != nil {
		q = q.Where("user_id = ?", *userID)
	}
	if serviceName != nil {
		q = q.Where("service_name = ?", *serviceName)
	}

	var rows []stmodels.SubscriptionRow
	if err := q.Order("created_at DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]bizmodels.Subscription, 0, len(rows))
	for _, r := range rows {
		out = append(out, toDomain(r))
	}
	return out, nil
}

func toRow(s bizmodels.Subscription) stmodels.SubscriptionRow {
	row := stmodels.SubscriptionRow{
		ID:          s.ID,
		ServiceName: s.ServiceName,
		Price:       s.Price,
		UserID:      s.UserID,
		StartMonth:  time.Date(s.StartMonth.Year, time.Month(s.StartMonth.Month), 1, 0, 0, 0, 0, time.UTC),
		CreatedAt:   s.CreatedAt,
	}
	if s.EndMonth != nil {
		em := time.Date(s.EndMonth.Year, time.Month(s.EndMonth.Month), 1, 0, 0, 0, 0, time.UTC)
		row.EndMonth = &em
	}
	return row
}

func toDomain(r stmodels.SubscriptionRow) bizmodels.Subscription {
	u0 := r.StartMonth.UTC()
	sub := bizmodels.Subscription{
		ID:          r.ID,
		ServiceName: r.ServiceName,
		Price:       r.Price,
		UserID:      r.UserID,
		StartMonth:  bizmodels.Period{Year: u0.Year(), Month: int(u0.Month())},
		CreatedAt:   r.CreatedAt,
	}
	if r.EndMonth != nil {
		u1 := r.EndMonth.UTC()
		m := bizmodels.Period{Year: u1.Year(), Month: int(u1.Month())}
		sub.EndMonth = &m
	}
	return sub
}
