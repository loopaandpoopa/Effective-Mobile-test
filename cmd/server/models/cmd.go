package models

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	bizdom "effective-mobile-test/internal/business/models"
)

var (
	ErrServiceNameRequired = errors.New("service_name is required")
	ErrPriceNegative       = errors.New("price must be non-negative")
	ErrInvalidUserID       = errors.New("invalid user_id")
	ErrEndBeforeStart      = errors.New("end_date must not be before start_date")
)

type SubscriptionDTO struct {
	ID          string  `json:"id,omitempty"`
	ServiceName string  `json:"service_name"`
	Price       int     `json:"price"`
	UserID      string  `json:"user_id"`
	StartDate   string  `json:"start_date"`
	EndDate     *string `json:"end_date,omitempty"`
	CreatedAt   string  `json:"created_at,omitempty"`
}

type TotalResponse struct {
	Total int64 `json:"total"`
}

func SubToDTO(s bizdom.Subscription) SubscriptionDTO {
	d := SubscriptionDTO{
		ID:          s.ID.String(),
		ServiceName: s.ServiceName,
		Price:       s.Price,
		UserID:      s.UserID.String(),
		StartDate:   bizdom.FormatPeriod(s.StartMonth),
		CreatedAt:   s.CreatedAt.UTC().Format(time.RFC3339Nano),
	}
	if s.EndMonth != nil {
		es := bizdom.FormatPeriod(*s.EndMonth)
		d.EndDate = &es
	}
	return d
}

func DtoToSub(d SubscriptionDTO, id uuid.UUID) (bizdom.Subscription, error) {
	serviceName := strings.TrimSpace(d.ServiceName)
	if serviceName == "" {
		return bizdom.Subscription{}, ErrServiceNameRequired
	}
	if d.Price < 0 {
		return bizdom.Subscription{}, ErrPriceNegative
	}

	uid, err := uuid.Parse(strings.TrimSpace(d.UserID))
	if err != nil {
		return bizdom.Subscription{}, ErrInvalidUserID
	}

	sm, err := bizdom.ParsePeriod(strings.TrimSpace(d.StartDate))
	if err != nil {
		return bizdom.Subscription{}, err
	}

	var em *bizdom.Period
	if d.EndDate != nil {
		if endRaw := strings.TrimSpace(*d.EndDate); endRaw != "" {
			m, err := bizdom.ParsePeriod(endRaw)
			if err != nil {
				return bizdom.Subscription{}, err
			}
			em = &m
		}
	}

	if em != nil && bizdom.PeriodBefore(*em, sm) {
		return bizdom.Subscription{}, ErrEndBeforeStart
	}

	return bizdom.Subscription{
		ID:          id,
		ServiceName: serviceName,
		Price:       d.Price,
		UserID:      uid,
		StartMonth:  sm,
		EndMonth:    em,
	}, nil
}
