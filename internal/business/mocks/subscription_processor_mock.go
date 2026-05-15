package mocks

import (
	context "context"
	models "effective-mobile-test/internal/business/models"
	reflect "reflect"

	uuid "github.com/google/uuid"
	gomock "go.uber.org/mock/gomock"
)

type MockSubscriptionProcessor struct {
	ctrl     *gomock.Controller
	recorder *MockSubscriptionProcessorMockRecorder
	isgomock struct{}
}

type MockSubscriptionProcessorMockRecorder struct {
	mock *MockSubscriptionProcessor
}

func NewMockSubscriptionProcessor(ctrl *gomock.Controller) *MockSubscriptionProcessor {
	mock := &MockSubscriptionProcessor{ctrl: ctrl}
	mock.recorder = &MockSubscriptionProcessorMockRecorder{mock}
	return mock
}

func (m *MockSubscriptionProcessor) EXPECT() *MockSubscriptionProcessorMockRecorder {
	return m.recorder
}

func (m *MockSubscriptionProcessor) Create(ctx context.Context, sub models.Subscription) (models.Subscription, error) {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "Create", ctx, sub)
	ret0, _ := ret[0].(models.Subscription)
	ret1, _ := ret[1].(error)
	return ret0, ret1
}

func (mr *MockSubscriptionProcessorMockRecorder) Create(ctx, sub any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "Create", reflect.TypeOf((*MockSubscriptionProcessor)(nil).Create), ctx, sub)
}

func (m *MockSubscriptionProcessor) Delete(ctx context.Context, id uuid.UUID) error {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "Delete", ctx, id)
	ret0, _ := ret[0].(error)
	return ret0
}

func (mr *MockSubscriptionProcessorMockRecorder) Delete(ctx, id any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "Delete", reflect.TypeOf((*MockSubscriptionProcessor)(nil).Delete), ctx, id)
}

func (m *MockSubscriptionProcessor) Get(ctx context.Context, id uuid.UUID) (models.Subscription, error) {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "Get", ctx, id)
	ret0, _ := ret[0].(models.Subscription)
	ret1, _ := ret[1].(error)
	return ret0, ret1
}

func (mr *MockSubscriptionProcessorMockRecorder) Get(ctx, id any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "Get", reflect.TypeOf((*MockSubscriptionProcessor)(nil).Get), ctx, id)
}

func (m *MockSubscriptionProcessor) List(ctx context.Context, limit, offset int) ([]models.Subscription, error) {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "List", ctx, limit, offset)
	ret0, _ := ret[0].([]models.Subscription)
	ret1, _ := ret[1].(error)
	return ret0, ret1
}

func (mr *MockSubscriptionProcessorMockRecorder) List(ctx, limit, offset any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "List", reflect.TypeOf((*MockSubscriptionProcessor)(nil).List), ctx, limit, offset)
}

func (m *MockSubscriptionProcessor) ListOverlapping(ctx context.Context, from, to models.Period, userID *uuid.UUID, serviceName *string) ([]models.Subscription, error) {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "ListOverlapping", ctx, from, to, userID, serviceName)
	ret0, _ := ret[0].([]models.Subscription)
	ret1, _ := ret[1].(error)
	return ret0, ret1
}

func (mr *MockSubscriptionProcessorMockRecorder) ListOverlapping(ctx, from, to, userID, serviceName any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "ListOverlapping", reflect.TypeOf((*MockSubscriptionProcessor)(nil).ListOverlapping), ctx, from, to, userID, serviceName)
}

func (m *MockSubscriptionProcessor) Update(ctx context.Context, id uuid.UUID, sub models.Subscription) (models.Subscription, error) {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "Update", ctx, id, sub)
	ret0, _ := ret[0].(models.Subscription)
	ret1, _ := ret[1].(error)
	return ret0, ret1
}

func (mr *MockSubscriptionProcessorMockRecorder) Update(ctx, id, sub any) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "Update", reflect.TypeOf((*MockSubscriptionProcessor)(nil).Update), ctx, id, sub)
}
