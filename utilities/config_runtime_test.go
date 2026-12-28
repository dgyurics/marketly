package utilities

import (
	"testing"

	"github.com/dgyurics/marketly/types"
)

func TestAppMetadataFrontendSettings(t *testing.T) {
	t.Setenv("STRIPE_PUBLISHABLE_KEY", "pk_test_example")
	t.Setenv("TEST_MODE", "true")
	config := loadAppMetadata(types.PaymentConfig{}, types.ImageTransformConfig{}, types.AssistantConfig{})
	if config.StripePublishableKey != "pk_test_example" || !config.TestMode {
		t.Fatalf("unexpected frontend settings: %+v", config)
	}
}
