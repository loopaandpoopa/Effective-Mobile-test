package business_test

import (
	"context"
	"testing"

	"go.uber.org/mock/gomock"

	business "effective-mobile-test/internal/business"
	bizmodels "effective-mobile-test/internal/business/models"
	"effective-mobile-test/internal/business/mocks"
)

func TestService_List_capsLimitAndDefault(t *testing.T) {
	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)
	repo := mocks.NewMockSubscriptionProcessor(ctrl)
	repo.EXPECT().List(gomock.Any(), 200, 0).Return(nil, nil)
	repo.EXPECT().List(gomock.Any(), 50, 0).Return(nil, nil)
	repo.EXPECT().List(gomock.Any(), 10, 3).Return(nil, nil)

	svc := business.NewService(repo)
	ctx := context.Background()

	if _, err := svc.List(ctx, 500, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.List(ctx, 0, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.List(ctx, 10, 3); err != nil {
		t.Fatal(err)
	}
}

func TestService_TotalInPeriod_invalid(t *testing.T) {
	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)
	repo := mocks.NewMockSubscriptionProcessor(ctrl)

	svc := business.NewService(repo)
	ctx := context.Background()
	from := bizmodels.Period{Year: 2025, Month: 7}
	to := bizmodels.Period{Year: 2025, Month: 6}
	_, err := svc.TotalInPeriod(ctx, from, to, nil, nil)
	if err != business.ErrInvalidPeriod {
		t.Fatalf("want ErrInvalidPeriod, got %v", err)
	}
}

func TestService_TotalInPeriod_sum(t *testing.T) {
	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)
	repo := mocks.NewMockSubscriptionProcessor(ctrl)

	from := bizmodels.Period{Year: 2025, Month: 7}
	to := bizmodels.Period{Year: 2025, Month: 9}
	end := bizmodels.Period{Year: 2025, Month: 9}
	repo.EXPECT().ListOverlapping(gomock.Any(), from, to, nil, nil).Return([]bizmodels.Subscription{
		{Price: 10, StartMonth: from, EndMonth: &end},
	}, nil)

	svc := business.NewService(repo)
	ctx := context.Background()
	sum, err := svc.TotalInPeriod(ctx, from, to, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if sum != 30 {
		t.Fatalf("want 30, got %d", sum)
	}
}
