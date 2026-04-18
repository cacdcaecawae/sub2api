package dto

import (
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestAPIKeyFromService_MapsExpiredActiveStatus(t *testing.T) {
	expiredAt := time.Now().Add(-time.Hour)
	src := &service.APIKey{
		ID:        1,
		Key:       "sk-test",
		Status:    service.StatusAPIKeyActive,
		ExpiresAt: &expiredAt,
	}

	out := APIKeyFromService(src)
	require.NotNil(t, out)
	require.Equal(t, service.StatusAPIKeyExpired, out.Status)
}

func TestAPIKeyFromService_KeepsStoredNonActiveStatus(t *testing.T) {
	expiredAt := time.Now().Add(-time.Hour)
	src := &service.APIKey{
		ID:        2,
		Key:       "sk-test-2",
		Status:    service.StatusAPIKeyQuotaExhausted,
		ExpiresAt: &expiredAt,
	}

	out := APIKeyFromService(src)
	require.NotNil(t, out)
	require.Equal(t, service.StatusAPIKeyQuotaExhausted, out.Status)
}
