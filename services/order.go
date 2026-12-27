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
	go os.notifyOrder(*previous.Status, *order)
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

// notifyOrder sends customer updates or checkout confirmations, then alerts admins on checkout.
func (os *orderService) notifyOrder(previousStatus types.OrderStatus, order types.Order) {
	// Partial updates without a status don't need a status notification.
	if order.Status == nil {
		return
	}
	checkout := previousStatus == types.OrderDraft && order.PaymentMethod != nil
	// Stripe checkout sends its confirmation after payment succeeds.
	if checkout && *order.PaymentMethod != types.PaymentMethodOnDelivery {
		return
	}

	subject, template := SubjectOrderUpdate, NotifyOrderUpdate
	if checkout {
		subject, template = SubjectOrderConf, NotifyOrderConf
		if *order.Status == types.OrderRequested {
			template = NotifyOrderRequest
		}
	}
	data := map[string]string{
		"Status":      string(*order.Status),
		"DetailsLink": fmt.Sprintf("%s/orders/%s", os.notificationService.BaseURL(), order.ID),
	}
	if err := os.notificationService.Notify(order.UserID, subject, template, data); err != nil {
		slog.Error("Error sending order notification: ", "order_id", order.ID, "user_id", order.UserID, "error", err)
	}
	if checkout {
		os.notifyCheckoutAdmins(order)
	}
}

// notifyCheckoutAdmins alerts store admins to a new pay-on-delivery order.
func (os *orderService) notifyCheckoutAdmins(order types.Order) {
	admins, err := os.userService.GetAllAdmins(context.Background())
	if err != nil {
		slog.Error("Failed to load admins for order notification", "order_id", order.ID, "error", err)
		return
	}
	data := map[string]string{
		"Status":      string(*order.Status),
		"DetailsLink": fmt.Sprintf("%s/admin/orders/%s", os.notificationService.BaseURL(), order.ID),
	}
	for _, admin := range admins {
		if err := os.notificationService.Notify(admin.ID, SubjectOrderRecv, NotifyOrderRecv, data); err != nil {
			slog.Error("Error sending order notification: ", "order_id", order.ID, "user_id", admin.ID, "error", err)
		}
	}
}
