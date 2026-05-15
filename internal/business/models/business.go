package models

import (
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
)

type Period struct {
	Year  int
	Month int
}

type Subscription struct {
	ID          uuid.UUID
	ServiceName string
	Price       int
	UserID      uuid.UUID
	StartMonth  Period
	EndMonth    *Period
	CreatedAt   time.Time
}

func ParsePeriod(s string) (Period, error) {
	t, err := time.Parse("01-2006", s)
	if err != nil {
		return Period{}, fmt.Errorf("expected MM-YYYY, got %q: %w", s, err)
	}
	return Period{Year: t.Year(), Month: int(t.Month())}, nil
}

func FormatPeriod(p Period) string {
	return fmt.Sprintf("%02d-%04d", p.Month, p.Year)
}

func PeriodBefore(a, b Period) bool {
	return a.Year*12+a.Month < b.Year*12+b.Month
}

func OverlapMonths(aStart, aEnd *Period, bStart, bEnd Period) int {
	ord := func(m Period) int {
		return m.Year*12 + m.Month - 1
	}
	as := ord(*aStart)
	var ae int
	if aEnd == nil {
		ae = math.MaxInt
	} else {
		ae = ord(*aEnd)
	}
	bs := ord(bStart)
	be := ord(bEnd)

	lo := max(as, bs)
	hi := min(ae, be)
	if hi < lo {
		return 0
	}
	return hi - lo + 1
}
