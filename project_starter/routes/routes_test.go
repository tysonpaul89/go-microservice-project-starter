package routes_test

import (
	// In-build imports

	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"project_starter/routes"
	"testing"
	"time"

	// Internal imports

	// External imports
	commonConstants "common/constants"
	"common/log"
	commonModel "common/model"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Tests if routes.RegisterEndpoints function is working
func TestRegisterEndpoints(t *testing.T) {
	// Arrange
	router := http.NewServeMux()

	routes.RegisterEndpoints(router)
	log.InitializeLogger(&log.LoggerOptions{LogToConsoleOnly: true, Level: "INFO"})

	testURL := "/api/v1/projectStarter/health"
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Act
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, testURL, nil)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assert
	// Checks HTTP response code
	assert.Equal(t, http.StatusOK, w.Code, "unexpected status code")
}

// Unit test health check with success response
func TestRoutesWithUnknownRoute(t *testing.T) {
	// Arrange
	router := http.NewServeMux()

	routes.RegisterEndpoints(router)
	log.InitializeLogger(&log.LoggerOptions{LogToConsoleOnly: true, Level: "INFO"})

	testURL := "/api/v1/projectStarter/health1"
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Act
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, testURL, nil)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code, "unexpected status code")

	// Parsing response body
	var res commonModel.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &res)
	require.NoError(t, err, "failed to parse response body")

	assert.Equal(t, commonConstants.NotFoundError, res.Code)
	assert.Equal(t, "Page not found", res.Message)
}
