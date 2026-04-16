package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	middleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type gatewayUsageRepoStub struct {
	service.UsageLogRepository
	listParams   pagination.PaginationParams
	listFilters  usagestats.UsageLogFilters
	dashboard    *usagestats.UserDashboardStats
	modelStats   []usagestats.ModelStat
	recentLogs   []service.UsageLog
	recentResult *pagination.PaginationResult
}

func (s *gatewayUsageRepoStub) GetAPIKeyDashboardStats(ctx context.Context, apiKeyID int64) (*usagestats.UserDashboardStats, error) {
	return s.dashboard, nil
}

func (s *gatewayUsageRepoStub) GetModelStatsWithFilters(ctx context.Context, startTime, endTime time.Time, userID, apiKeyID, accountID, groupID int64, requestType *int16, stream *bool, billingType *int8) ([]usagestats.ModelStat, error) {
	return s.modelStats, nil
}

func (s *gatewayUsageRepoStub) ListWithFilters(ctx context.Context, params pagination.PaginationParams, filters usagestats.UsageLogFilters) ([]service.UsageLog, *pagination.PaginationResult, error) {
	s.listParams = params
	s.listFilters = filters
	return s.recentLogs, s.recentResult, nil
}

type gatewayUsageUserRepoStub struct {
	service.UserRepository
	user *service.User
}

func (s *gatewayUsageUserRepoStub) GetByID(ctx context.Context, id int64) (*service.User, error) {
	return s.user, nil
}

func newGatewayUsageTestRouter(repo *gatewayUsageRepoStub, user *service.User, apiKey *service.APIKey) *gin.Engine {
	gin.SetMode(gin.TestMode)

	usageSvc := service.NewUsageService(repo, nil, nil, nil)
	userSvc := service.NewUserService(&gatewayUsageUserRepoStub{user: user}, nil, nil)
	handler := &GatewayHandler{
		usageService: usageSvc,
		userService:  userSvc,
	}

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyAPIKey), apiKey)
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{
			UserID:      apiKey.UserID,
			Concurrency: 5,
		})
		c.Next()
	})
	router.GET("/v1/usage", handler.Usage)
	return router
}

func TestGatewayUsageIncludesRecentLogsAndPagination(t *testing.T) {
	now := time.Date(2026, 4, 10, 20, 0, 0, 0, time.UTC)
	durationMs := 1234
	repo := &gatewayUsageRepoStub{
		dashboard: &usagestats.UserDashboardStats{
			TodayRequests:     2,
			TodayActualCost:   1.25,
			TotalRequests:     8,
			TotalActualCost:   4.5,
			AverageDurationMs: 432.1,
		},
		modelStats: []usagestats.ModelStat{
			{Model: "gpt-5.4", Requests: 8, ActualCost: 4.5},
		},
		recentLogs: []service.UsageLog{
			{
				ID:             99,
				UserID:         42,
				APIKeyID:       7,
				AccountID:      11,
				RequestID:      "req-123",
				Model:          "gpt-5.4",
				RequestedModel: "gpt-5.4",
				InputTokens:    100,
				OutputTokens:   50,
				TotalCost:      0.75,
				ActualCost:     0.75,
				DurationMs:     &durationMs,
				RequestType:    service.RequestTypeSync,
				CreatedAt:      now,
			},
		},
		recentResult: &pagination.PaginationResult{
			Total:    1,
			Page:     1,
			PageSize: 5,
			Pages:    1,
		},
	}

	user := &service.User{
		ID:      42,
		Balance: 88.5,
		Status:  service.StatusActive,
	}
	apiKey := &service.APIKey{
		ID:         7,
		UserID:     42,
		Key:        "sk-test-key",
		Name:       "Main Key",
		Status:     service.StatusAPIKeyActive,
		CreatedAt:  now.Add(-24 * time.Hour),
		LastUsedAt: &now,
		User:       user,
	}

	router := newGatewayUsageTestRouter(repo, user, apiKey)

	req := httptest.NewRequest(http.MethodGet, "/v1/usage?page=1&page_size=5&start_date=2026-04-01&end_date=2026-04-10", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, int64(42), repo.listFilters.UserID)
	require.Equal(t, int64(7), repo.listFilters.APIKeyID)
	require.NotNil(t, repo.listFilters.StartTime)
	require.NotNil(t, repo.listFilters.EndTime)
	require.Equal(t, 1, repo.listParams.Page)
	require.Equal(t, 5, repo.listParams.PageSize)

	var body struct {
		RecentLogs struct {
			Items []struct {
				ID        int64  `json:"id"`
				RequestID string `json:"request_id"`
				Model     string `json:"model"`
			} `json:"items"`
			Total    int64 `json:"total"`
			Page     int   `json:"page"`
			PageSize int   `json:"page_size"`
			Pages    int   `json:"pages"`
		} `json:"recent_logs"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	require.Len(t, body.RecentLogs.Items, 1)
	require.Equal(t, int64(99), body.RecentLogs.Items[0].ID)
	require.Equal(t, "req-123", body.RecentLogs.Items[0].RequestID)
	require.Equal(t, "gpt-5.4", body.RecentLogs.Items[0].Model)
	require.Equal(t, int64(1), body.RecentLogs.Total)
	require.Equal(t, 1, body.RecentLogs.Page)
	require.Equal(t, 5, body.RecentLogs.PageSize)
	require.Equal(t, 1, body.RecentLogs.Pages)
}
