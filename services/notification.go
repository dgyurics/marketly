package services

import (
	"context"

	"github.com/dgyurics/marketly/repositories"
	"github.com/dgyurics/marketly/types"
	"github.com/dgyurics/marketly/utilities"
)

type NotificationService interface {
	GetNotificationByID(ctx context.Context, notificationID string) (types.Notification, error)
	GetNotifications(ctx context.Context) ([]types.Notification, error)
	RemoveNotification(ctx context.Context, notificationID string) error
	CreateNotification(to, subject string, template HtmlTemplate, data interface{}) error
}

type notificationService struct {
	templateService TemplateService
	repo            repositories.NotificationRepository
}

func NewNotificationService(templateService TemplateService, repo repositories.NotificationRepository) NotificationService {
	return &notificationService{
		templateService: templateService,
		repo:            repo,
	}
}

func (s *notificationService) CreateNotification(to, subject string, template HtmlTemplate, data interface{}) error {
	body, err := s.templateService.RenderHtmlToString(template, data)
	if err != nil {
		return err
	}

	notificationID, err := utilities.GenerateIDString()
	if err != nil {
		return err
	}
	notification := &types.Notification{
		ID:          notificationID,
		RecipientID: to,
		Subject:     subject,
		Body:        body,
	}
	return s.repo.CreateNotification(context.Background(), notification)
}

func (s *notificationService) RemoveNotification(ctx context.Context, notificationID string) error {
	return s.repo.RemoveNotification(ctx, notificationID, getUserID(ctx))
}

func (s *notificationService) GetNotificationByID(ctx context.Context, notificationID string) (types.Notification, error) {
	return s.repo.GetNotificationByID(ctx, notificationID, getUserID(ctx))
}

func (s *notificationService) GetNotifications(ctx context.Context) ([]types.Notification, error) {
	return s.repo.GetNotifications(ctx, getUserID(ctx))
}
