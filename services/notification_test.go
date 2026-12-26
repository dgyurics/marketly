package services

import (
	"context"
	"errors"
	"testing"

	"github.com/dgyurics/marketly/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type notificationTestTemplate struct {
	body string
	err  error
}

func (t notificationTestTemplate) RenderHtmlToString(_ HtmlTemplate, _ interface{}) (string, error) {
	return t.body, t.err
}

type notificationTestStore struct {
	NotificationStore
	notification *types.Notification
}

func (s *notificationTestStore) CreateNotification(_ context.Context, notification *types.Notification) error {
	s.notification = notification
	return nil
}

func TestNotify(t *testing.T) {
	store := &notificationTestStore{}
	service := NewNotificationService(nil, notificationTestTemplate{body: "<p>Order received</p>"}, store, "")

	require.NoError(t, service.Notify("2", "Order", NotifyOrderConf, nil))
	require.NotNil(t, store.notification)
	assert.Equal(t, "2", store.notification.RecipientID)
	assert.Equal(t, "Order", store.notification.Subject)
	assert.Equal(t, "<p>Order received</p>", store.notification.Body)

	store.notification = nil
	service = NewNotificationService(nil, notificationTestTemplate{err: errors.New("render failed")}, store, "")
	require.Error(t, service.Notify("2", "Order", NotifyOrderConf, nil))
	assert.Nil(t, store.notification)
}
