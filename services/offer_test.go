package services

import (
	"testing"

	"github.com/dgyurics/marketly/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type offerNotifications struct {
	NotificationService
	to       string
	template HtmlTemplate
	data     interface{}
}

func (n *offerNotifications) BaseURL() string { return "https://example.com" }

func (n *offerNotifications) Notify(to, _ string, template HtmlTemplate, data interface{}) error {
	n.to, n.template, n.data = to, template, data
	return nil
}

func TestNotifyOffer(t *testing.T) {
	for _, tc := range []struct {
		template HtmlTemplate
		link     string
	}{
		{NotifyOfferConf, "https://example.com/offers/123"},
		{NotifyOfferRecv, "https://example.com/admin/offers/123"},
	} {
		notifications := &offerNotifications{}
		service := &offerService{notificationService: notifications}
		offer := types.Offer{ID: "123", Status: types.OfferPending}

		require.NoError(t, service.notifyOffer("456", "subject", tc.template, offer))
		assert.Equal(t, "456", notifications.to)
		assert.Equal(t, tc.template, notifications.template)
		assert.Equal(t, map[string]string{"Status": string(offer.Status), "DetailsLink": tc.link}, notifications.data)
	}
}
