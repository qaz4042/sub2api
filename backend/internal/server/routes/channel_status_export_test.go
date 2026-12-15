package routes

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestChannelStatusExportRejectsUnconfiguredAndUnauthenticatedRequests(t *testing.T) {
	for _, tc := range []struct {
		name   string
		token  string
		ids    string
		group  string
		status int
	}{
		{name: "disabled", ids: "13", status: http.StatusNotFound},
		{name: "invalid allowlist", token: strings.Repeat("a", 32), ids: "bad", status: http.StatusNotFound},
		{name: "incorrect token", token: strings.Repeat("a", 32), ids: "13", status: http.StatusUnauthorized},
		{name: "group requires token", token: strings.Repeat("a", 32), group: "官网公开", status: http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			router := gin.New()
			RegisterChannelStatusExport(router, &handler.ChannelMonitorUserHandler{}, config.ChannelStatusExportConfig{
				Token: tc.token, MonitorIDs: tc.ids, MonitorGroup: tc.group,
			})
			request := httptest.NewRequest(http.MethodGet, "/api/internal/v1/channel-status", nil)
			request.Header.Set("Authorization", "Bearer "+strings.Repeat("b", 32))
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			require.Equal(t, tc.status, response.Code)
		})
	}
}
