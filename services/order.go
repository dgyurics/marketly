package services

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/dgyurics/marketly/repositories"
	"github.com/dgyurics/marketly/types"
	"github.com/dgyurics/marketly/utilities"
)

type OrderService interface {
	CreateOrder(ctx context.Context, order *types.Order) error
	UpdateOrder(ctx context.Context, order *types.Order) error
	GetOrderByIDAndUser(ctx context.Context, orderID string) (types.Order, error)
	GetOrderByID(ctx context.Context, orderID string) (types.Order, error)
	GetOrderByIDPublic(ctx context.Context, orderID string) (types.Order, error)
	GetOrders(ctx context.Context, page, limit int) ([]types.Order, error)
}

type orderService struct {
	orderRepo           repositories.OrderRepository
	userService         UserService
	notificationService NotificationService
}

func NewOrderService(orderRepo repositories.OrderRepository, userService UserService, notificationService NotificationService) OrderService {
	return &orderService{orderRepo: orderRepo, userService: userService, notificationService: notificationService}
}

func (os *orderService) GetOrders(ctx context.Context, page, limit int) ([]types.Order, error) {
	return os.orderRepo.GetOrders(ctx, page, limit)
}

func (os *orderService) CreateOrder(ctx context.Context, order *types.Order) (err error) {
	order.UserID = getUserID(ctx)
	order.ID, err = utilities.GenerateIDString()
	if err != nil {
		return err
	}

	if err = os.orderRepo.CreateOrder(ctx, order); err != nil {
		slog.Debug("Error creating order", "user_id", order.UserID, "error", err)
		return err
	}

	slog.Info("Order created", "order_id", order.ID, "user_id", order.UserID, "total_amount", order.TotalAmount)
	return nil
}

func (os *orderService) UpdateOrder(ctx context.Context, order *types.Order) error {
	previous, err := os.orderRepo.GetOrderByID(ctx, order.ID)
	if err != nil {
		return err
	}
	if err := os.orderRepo.UpdateOrder(ctx, order); err != nil {
		return err
	}
	os.notifyCheckout(ctx, previous, *order)
	return nil
}

func (os *orderService) GetOrderByID(ctx context.Context, orderID string) (types.Order, error) {
	return os.orderRepo.GetOrderByID(ctx, orderID)
}

func (os *orderService) GetOrderByIDAndUser(ctx context.Context, orderID string) (types.Order, error) {
	return os.orderRepo.GetOrderByIDAndUser(ctx, orderID, getUserID(ctx))
}

func (os *orderService) GetOrderByIDPublic(ctx context.Context, orderID string) (types.Order, error) {
	return os.orderRepo.GetOrderByIDPublic(ctx, orderID)
}

func (os *orderService) notifyCheckout(ctx context.Context, previous types.Order, order types.Order) {
	// Only pay-on-delivery checkout sends notifications here; Stripe waits for payment.
	if previous.Status == nil || *previous.Status != types.OrderDraft || order.PaymentMethod == nil || *order.PaymentMethod != types.PaymentMethodOnDelivery {
		return
	}

	template := NotifyOrderConf
	if *order.Status == types.OrderRequested {
		template = NotifyOrderRequest
	}
	go os.notifyOrder(order.UserID, SubjectOrderConf, template, "orders", order)
	admins, err := os.userService.GetAllAdmins(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to load admins for order notification", "order_id", order.ID, "error", err)
		return
	}
	for _, admin := range admins {
		go os.notifyOrder(admin.ID, SubjectOrderRecv, NotifyOrderRecv, "admin/orders", order)
	}
}

func (os *orderService) notifyOrder(to, subject string, template HtmlTemplate, path string, order types.Order) error {
	data := map[string]string{
		"Status":      string(*order.Status),
		"DetailsLink": fmt.Sprintf("%s/%s/%s", os.notificationService.BaseURL(), path, order.ID),
	}
	if err := os.notificationService.Notify(to, subject, template, data); err != nil {
		slog.Error("Error sending order notification: ", "order_id", order.ID, "user_id", order.UserID, "error", err)
		return err
	}
	return nil
}
