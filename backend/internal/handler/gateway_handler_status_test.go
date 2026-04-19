package handler

import (
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestEffectiveAPIKeyStatus_ExpiredActiveKey(t *testing.T) {
	expiredAt := time.Now().Add(-time.Hour)
	apiKey := &service.APIKey{
		Status:    service.StatusAPIKeyActive,
		ExpiresAt: &expiredAt,
	}

	require.Equal(t, service.StatusAPIKeyExpired, effectiveAPIKeyStatus(apiKey))
}

func TestEffectiveAPIKeyStatus_KeepsStoredStatus(t *testing.T) {
	expiredAt := time.Now().Add(-time.Hour)
	apiKey := &service.APIKey{
		Status:    service.StatusAPIKeyQuotaExhausted,
		ExpiresAt: &expiredAt,
	}

	require.Equal(t, service.StatusAPIKeyQuotaExhausted, effectiveAPIKeyStatus(apiKey))
}
