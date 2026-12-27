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
	UpdateOrderAndNotify(ctx context.Context, order *types.Order) error
	ConfirmOrder(ctx context.Context, order *types.Order) error
	NotifyOrderCreated(ctx context.Context, order types.Order) error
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
	return os.orderRepo.UpdateOrder(ctx, order)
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

func (os *orderService) UpdateOrderAndNotify(ctx context.Context, order *types.Order) error {
	if err := os.UpdateOrder(ctx, order); err != nil {
		return err
	}
	go os.notifyOrder(order.UserID, SubjectOrderUpdate, NotifyOrderUpdate, "orders", *order)
	return nil
}

func (os *orderService) ConfirmOrder(ctx context.Context, order *types.Order) error {
	if err := os.UpdateOrder(ctx, order); err != nil {
		return err
	}
	_ = os.NotifyOrderCreated(ctx, *order)
	return nil
}

func (os *orderService) NotifyOrderCreated(ctx context.Context, order types.Order) error {
	template := NotifyOrderConf
	if *order.Status == types.OrderRequested {
		template = NotifyOrderRequest
	}
	go os.notifyOrder(order.UserID, SubjectOrderConf, template, "orders", order)

	admins, err := os.userService.GetAllAdmins(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to load admins for order notification", "order_id", order.ID, "error", err)
		return err
	}
	for _, admin := range admins {
		go os.notifyOrder(admin.ID, SubjectOrderRecv, NotifyOrderRecv, "admin/orders", order)
	}
	return nil
}

func (os *orderService) notifyOrder(to, subject string, template HtmlTemplate, path string, order types.Order) {
	data := map[string]string{
		"Status":      string(*order.Status),
		"DetailsLink": fmt.Sprintf("%s/%s/%s", os.notificationService.BaseURL(), path, order.ID),
	}
	if err := os.notificationService.Notify(to, subject, template, data); err != nil {
		slog.Error("Error sending order notification: ", "order_id", order.ID, "user_id", order.UserID, "error", err)
	}
}
