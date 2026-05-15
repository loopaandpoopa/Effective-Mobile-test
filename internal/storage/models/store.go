package models

import (
	"time"

	"github.com/google/uuid"
)

type SubscriptionRow struct {
	ID          uuid.UUID  `gorm:"column:id;type:uuid;primaryKey"`
	ServiceName string     `gorm:"column:service_name"`
	Price       int        `gorm:"column:price"`
	UserID      uuid.UUID  `gorm:"column:user_id;type:uuid"`
	StartMonth  time.Time  `gorm:"column:start_month;type:date"`
	EndMonth    *time.Time `gorm:"column:end_month;type:date"`
	CreatedAt   time.Time  `gorm:"column:created_at"`
}
