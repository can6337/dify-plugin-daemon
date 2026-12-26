package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/langgenius/dify-plugin-daemon/internal/types/app"
	"github.com/stretchr/testify/require"
)

func TestEndpointParams(t *testing.T) {
	server := &App{
		endpointHandler: func(ctx *gin.Context, hookID string, maxExecutionTime time.Duration, path string) {
			require.Equal(t, "1111", hookID)
			require.Equal(t, "/v1/chat/completions", path)
			require.Equal(t, 30*time.Second, maxExecutionTime)
			ctx.Status(http.StatusNoContent)
		},
	}
	router := gin.New()
	server.endpointGroup(router.Group("/e"), &app.Config{
		PluginEndpointEnabled:     true,
		PluginMaxExecutionTimeout: 30,
	})

	req := httptest.NewRequest(http.MethodPost, "/e/1111/v1/chat/completions", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	require.Equal(t, http.StatusNoContent, resp.Code)
}
