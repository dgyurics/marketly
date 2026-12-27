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
	baseURL             string
}

func NewOrderService(orderRepo repositories.OrderRepository, userService UserService, notificationService NotificationService, baseURL string) OrderService {
	return &orderService{orderRepo: orderRepo, userService: userService, notificationService: notificationService, baseURL: baseURL}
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
	if *previous.Status == types.OrderDraft && order.PaymentMethod != nil {
		go os.notifyCheckout(*previous.Status, *order)
	} else {
		go os.notifyOrderUpdate(*order)
	}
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

// notifyOrderUpdate sends the customer an order status update.
func (os *orderService) notifyOrderUpdate(order types.Order) {
	// Partial updates without a status don't need a status notification.
	if order.Status == nil {
		return
	}
	data := map[string]string{
		"Status":      string(*order.Status),
		"DetailsLink": fmt.Sprintf("%s/orders/%s", os.baseURL, order.ID),
	}
	if err := os.notificationService.CreateNotification(order.UserID, SubjectOrderUpdate, NotifyOrderUpdate, data); err != nil {
		slog.Error("Error sending order notification: ", "order_id", order.ID, "user_id", order.UserID, "error", err)
	}
}

// notifyCheckout confirms pay-on-delivery checkout to the customer, then alerts admins.
func (os *orderService) notifyCheckout(previousStatus types.OrderStatus, order types.Order) {
	// Partial updates don't contain enough information for a checkout confirmation.
	if order.PaymentMethod == nil || order.Status == nil {
		return
	}
	// Updates to existing orders aren't new checkouts.
	if previousStatus != types.OrderDraft {
		return
	}
	// Stripe checkout sends its confirmation after payment succeeds.
	if *order.PaymentMethod != types.PaymentMethodOnDelivery {
		return
	}

	template := NotifyOrderConf
	if *order.Status == types.OrderRequested {
		template = NotifyOrderRequest
	}
	data := map[string]string{
		"Status":      string(*order.Status),
		"DetailsLink": fmt.Sprintf("%s/orders/%s", os.baseURL, order.ID),
	}
	if err := os.notificationService.CreateNotification(order.UserID, SubjectOrderConf, template, data); err != nil {
		slog.Error("Error sending order notification: ", "order_id", order.ID, "user_id", order.UserID, "error", err)
	}
	os.notifyCheckoutAdmins(order)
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
		"DetailsLink": fmt.Sprintf("%s/admin/orders/%s", os.baseURL, order.ID),
	}
	for _, admin := range admins {
		if err := os.notificationService.CreateNotification(admin.ID, SubjectOrderRecv, NotifyOrderRecv, data); err != nil {
			slog.Error("Error sending order notification: ", "order_id", order.ID, "user_id", admin.ID, "error", err)
		}
	}
}
