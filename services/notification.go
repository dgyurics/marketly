package services

import (
	"context"
	"log/slog"

	"github.com/dgyurics/marketly/repositories"
	"github.com/dgyurics/marketly/types"
	"github.com/dgyurics/marketly/utilities"
)

type NotificationService interface {
	CreateNotification(ctx context.Context, notification *types.Notification) error
	GetNotificationByID(ctx context.Context, notificationID string) (types.Notification, error)
	GetNotificationByIDAndUser(ctx context.Context, notificationID string) (types.Notification, error)
	GetNotifications(ctx context.Context) ([]types.Notification, error)
	RemoveNotification(ctx context.Context, notificationID string) error
	BaseURL() string
	Notify(to, subject string, template HtmlTemplate, data interface{}) error
	SendEmail(to, subject string, template HtmlTemplate, data interface{}) error
}

type notificationService struct {
	emailService    EmailService
	templateService TemplateService
	repo            repositories.NotificationRepository
	baseURL         string
}

func NewNotificationService(emailService EmailService, templateService TemplateService, repo repositories.NotificationRepository, baseURL string) NotificationService {
	return &notificationService{
		emailService:    emailService,
		templateService: templateService,
		repo:            repo,
		baseURL:         baseURL,
	}
}

func (s *notificationService) BaseURL() string {
	return s.baseURL
}

func (s *notificationService) SendEmail(to, subject string, template HtmlTemplate, data interface{}) error {
	htmlBody, err := s.templateService.RenderHtmlToString(template, data)
	if err != nil {
		slog.Error("Error loading email template: ", "template", template, "error", err)
		return err
	}
	email := &types.Email{
		To:      []string{to},
		Subject: subject,
		Body:    htmlBody,
		IsHTML:  true,
	}
	return s.emailService.Send(email)
}

func (s *notificationService) Notify(to, subject string, template HtmlTemplate, data interface{}) error {
	body, err := s.templateService.RenderHtmlToString(template, data)
	if err != nil {
		return err
	}

	notification := &types.Notification{
		RecipientID: to,
		Subject:     subject,
		Body:        body,
	}
	return s.CreateNotification(context.Background(), notification)
}

func (s *notificationService) CreateNotification(ctx context.Context, notification *types.Notification) error {
	notificationID, err := utilities.GenerateIDString()
	if err != nil {
		return err
	}
	notification.ID = notificationID
	return s.repo.CreateNotification(ctx, notification)
}

func (s *notificationService) RemoveNotification(ctx context.Context, notificationID string) error {
	return s.repo.RemoveNotification(ctx, notificationID, getUserID(ctx))
}

func (s *notificationService) GetNotificationByID(ctx context.Context, notificationID string) (types.Notification, error) {
	return s.repo.GetNotificationByID(ctx, notificationID)
}

func (s *notificationService) GetNotificationByIDAndUser(ctx context.Context, notificationID string) (types.Notification, error) {
	return s.repo.GetNotificationByIDAndUser(ctx, notificationID, getUserID(ctx))
}

func (s *notificationService) GetNotifications(ctx context.Context) ([]types.Notification, error) {
	return s.repo.GetNotifications(ctx, getUserID(ctx))
}
