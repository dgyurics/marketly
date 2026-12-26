package services

import (
	"context"

	"github.com/dgyurics/marketly/repositories"
	"github.com/dgyurics/marketly/types"
	"github.com/dgyurics/marketly/utilities"
)

type NotificationStore interface {
	CreateNotification(ctx context.Context, notification *types.Notification) error
	CreateMessage(ctx context.Context, message *types.Message) error
	GetNotificationByID(ctx context.Context, notificationID string) (types.Notification, error)
	GetNotificationByIDAndUser(ctx context.Context, notificationID string) (types.Notification, error)
	GetNotifications(ctx context.Context) ([]types.Notification, error)
	RemoveNotification(ctx context.Context, notificationID string) error
}

type notificationStore struct {
	repo repositories.NotificationRepository
}

func NewNotificationStore(repo repositories.NotificationRepository) NotificationStore {
	return &notificationStore{repo: repo}
}

func (s *notificationStore) CreateNotification(ctx context.Context, notification *types.Notification) error {
	notificationID, err := utilities.GenerateIDString()
	if err != nil {
		return err
	}
	notification.ID = notificationID
	return s.repo.CreateNotification(ctx, notification)
}

func (s *notificationStore) CreateMessage(ctx context.Context, message *types.Message) error {
	message.SenderID = getUserID(ctx)
	messageID, err := utilities.GenerateIDString()
	if err != nil {
		return err
	}
	message.ID = messageID
	return s.repo.CreateMessage(ctx, message)
}

func (s *notificationStore) RemoveNotification(ctx context.Context, notificationID string) error {
	return s.repo.RemoveNotification(ctx, notificationID, getUserID(ctx))
}

func (s *notificationStore) GetNotificationByID(ctx context.Context, notificationID string) (types.Notification, error) {
	return s.repo.GetNotificationByID(ctx, notificationID)
}

func (s *notificationStore) GetNotificationByIDAndUser(ctx context.Context, notificationID string) (types.Notification, error) {
	return s.repo.GetNotificationByIDAndUser(ctx, notificationID, getUserID(ctx))
}

func (s *notificationStore) GetNotifications(ctx context.Context) ([]types.Notification, error) {
	return s.repo.GetNotifications(ctx, getUserID(ctx))
}
