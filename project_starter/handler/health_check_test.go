package handler_test

import (
	// In-build imports
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	// Internal imports
	"project_starter/routes"

	// External imports

	"common/log"
	commonModel "common/model"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const appHealthCheckURL string = "/api/v1/projectStarter/health"

// A helper function called before testing to initialize dependant packages and setup routes
func InitializeAndSetupRouter(t *testing.T) *http.ServeMux {
	t.Helper() // To mark this as a test helper function

	router := http.NewServeMux()

	routes.RegisterEndpoints(router)
	log.InitializeLogger(&log.LoggerOptions{LogToConsoleOnly: true, Level: "INFO"})

	return router
}

// Unit test health check with success response
func TestHealthCheckWithSuccessResponse(t *testing.T) {
	// Arrange
	var err error

	// TODO: config router for testing
	router := InitializeAndSetupRouter(t)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Act
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, appHealthCheckURL, nil)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code, "unexpected status code")

	// Parsing response body
	var res commonModel.HealthCheckResponse
	err = json.Unmarshal(w.Body.Bytes(), &res)
	require.NoError(t, err, "failed to parse response body")

	assert.Equal(t, "ok", strings.ToLower(res.Status), "unexpected health check status")
}
