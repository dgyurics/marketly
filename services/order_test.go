package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dgyurics/marketly/types"
	"github.com/stretchr/testify/mock"
)

// mockOrderRepo implements the OrderRepository interface for testing
type mockOrderRepo struct {
	mock.Mock
}

func contextWithUserID(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, UserKey, &types.User{ID: userID})
}

func TestGetOrders_RepoError(t *testing.T) {
	mockRepo := new(mockOrderRepo)
	svc := &orderService{
		orderRepo: mockRepo,
	}

	ctx := contextWithUserID(context.Background(), "user-123")
	mockRepo.On("GetOrders", ctx, 1, 10).Return(nil, errors.New("db error"))

	result, err := svc.GetOrders(ctx, 1, 10)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if result != nil {
		t.Fatalf("expected nil result, got %+v", result)
	}

	mockRepo.AssertExpectations(t)
}

func TestGetOrder_Success(t *testing.T) {
	mockRepo := new(mockOrderRepo)
	svc := &orderService{
		orderRepo: mockRepo,
	}

	userID := "user-123"
	orderID := "order-456"
	expectedOrder := types.Order{
		ID:     orderID,
		UserID: userID,
	}

	ctx := contextWithUserID(context.Background(), userID)
	mockRepo.On("GetOrderByIDAndUser", ctx, orderID, userID).Return(expectedOrder, nil)

	result, err := svc.GetOrderByIDAndUser(ctx, orderID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.ID != expectedOrder.ID {
		t.Errorf("expected order ID %s, got %s", expectedOrder.ID, result.ID)
	}
	if result.UserID != expectedOrder.UserID {
		t.Errorf("expected user ID %s, got %s", expectedOrder.UserID, result.UserID)
	}

	mockRepo.AssertExpectations(t)
}

func (m *mockOrderRepo) GetOrderByID(ctx context.Context, orderID string) (types.Order, error) {
	args := m.Called(ctx, orderID)
	if v := args.Get(0); v != nil {
		return v.(types.Order), args.Error(1)
	}
	return types.Order{}, args.Error(1)
}

func (m *mockOrderRepo) RefundOrder(ctx context.Context, orderID string) error {
	args := m.Called(ctx, orderID)
	return args.Error(0)
}

func (m *mockOrderRepo) UpdateOrder(ctx context.Context, order *types.Order) error {
	args := m.Called(ctx, order)
	return args.Error(0)
}

func (m *mockOrderRepo) GetOrderByIDPublic(ctx context.Context, orderID string) (types.Order, error) {
	args := m.Called(ctx, orderID)
	if v := args.Get(0); v != nil {
		return v.(types.Order), args.Error(1)
	}
	return types.Order{}, args.Error(1)
}

func (m *mockOrderRepo) GetOrderByIDAndUser(ctx context.Context, orderID, userID string) (types.Order, error) {
	args := m.Called(ctx, orderID, userID)
	if v := args.Get(0); v != nil {
		return v.(types.Order), args.Error(1)
	}
	return types.Order{}, args.Error(1)
}

func TestGetOrder_NotFound(t *testing.T) {
	mockRepo := new(mockOrderRepo)
	svc := &orderService{
		orderRepo: mockRepo,
	}

	userID := "user-123"
	orderID := "missing-order"
	ctx := contextWithUserID(context.Background(), userID)

	mockRepo.On("GetOrderByIDAndUser", ctx, orderID, userID).Return(types.Order{}, types.ErrNotFound)

	result, err := svc.GetOrderByIDAndUser(ctx, orderID)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if err != types.ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	if result.ID != "" {
		t.Errorf("expected empty order ID, got %s", result.ID)
	}

	mockRepo.AssertExpectations(t)
}

func (m *mockOrderRepo) GetOrders(ctx context.Context, page, limit int) ([]types.Order, error) {
	args := m.Called(ctx, page, limit)
	if v := args.Get(0); v != nil {
		return v.([]types.Order), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *mockOrderRepo) CreateOrder(ctx context.Context, order *types.Order) error {
	args := m.Called(ctx, order)
	return args.Error(0)
}

type orderTestUsers struct{ UserService }

func (orderTestUsers) GetAllAdmins(context.Context) ([]types.User, error) {
	return []types.User{{ID: "admin"}}, nil
}

type orderTestNotification struct {
	to       string
	template HtmlTemplate
	data     map[string]string
}

type orderTestNotifications struct {
	NotificationService
	sent chan orderTestNotification
}

func (orderTestNotifications) BaseURL() string { return "https://example.com" }

func (n orderTestNotifications) Notify(to, _ string, template HtmlTemplate, data interface{}) error {
	n.sent <- orderTestNotification{to: to, template: template, data: data.(map[string]string)}
	return nil
}

func TestNotifyOrderCreated(t *testing.T) {
	for _, tc := range []struct {
		status   types.OrderStatus
		template HtmlTemplate
	}{
		{types.OrderRequested, NotifyOrderRequest},
		{types.OrderPending, NotifyOrderConf},
		{types.OrderPaid, NotifyOrderConf},
	} {
		t.Run(string(tc.status), func(t *testing.T) {
			notifications := orderTestNotifications{sent: make(chan orderTestNotification, 2)}
			service := &orderService{userService: orderTestUsers{}, notificationService: notifications}
			order := types.Order{ID: "123", UserID: "customer", Status: &tc.status}
			if err := service.NotifyOrderCreated(context.Background(), order); err != nil {
				t.Fatal(err)
			}
			for i := 0; i < 2; i++ {
				select {
				case notification := <-notifications.sent:
					if notification.to == "customer" && (notification.template != tc.template || notification.data["DetailsLink"] != "https://example.com/orders/123") {
						t.Fatalf("unexpected customer notification: %+v", notification)
					}
					if notification.to == "admin" && (notification.template != NotifyOrderRecv || notification.data["DetailsLink"] != "https://example.com/admin/orders/123") {
						t.Fatalf("unexpected admin notification: %+v", notification)
					}
				case <-time.After(time.Second):
					t.Fatal("notification not sent")
				}
			}
		})
	}
}
