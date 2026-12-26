package services

import (
	"context"
	"log/slog"

	"github.com/dgyurics/marketly/types"
)

type NotificationService interface {
	BaseURL() string
	Notify(to, subject string, template HtmlTemplate, data interface{}) error
	SendEmail(to, subject string, template HtmlTemplate, data interface{}) error
}

type notificationService struct {
	emailService      EmailService
	templateService   TemplateService
	notificationStore NotificationStore
	baseURL           string
}

func NewNotificationService(emailService EmailService, templateService TemplateService, notificationStore NotificationStore, baseURL string) NotificationService {
	return &notificationService{
		emailService:      emailService,
		templateService:   templateService,
		notificationStore: notificationStore,
		baseURL:           baseURL,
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
	ctx := systemContext()

	notification := &types.Notification{
		RecipientID: to,
		Type:        types.NotificationKind,
		Subject:     subject,
	}
	if err := s.notificationStore.CreateNotification(ctx, notification); err != nil {
		return err
	}

	body, err := s.templateService.RenderHtmlToString(template, data)
	if err != nil {
		return err
	}

	msg := &types.Message{
		NotificationID: notification.ID,
		Body:           body,
	}

	return s.notificationStore.CreateMessage(ctx, msg)
}

const systemUserID = "1"

func systemContext() context.Context {
	return context.WithValue(context.Background(), UserKey, &types.User{ID: systemUserID, Role: "system"})
}
