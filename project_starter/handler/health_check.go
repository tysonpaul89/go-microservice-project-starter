// Package handler contains handler functions for the health checks
package handler

import (
	"net/http"

	// In-build imports

	// Internal imports
	commonUtil "common/util"
	// External imports
)

// RequestHandler struct contains functions to do the health checks
type RequestHandler struct {
}

// NewRequestHandler creates a new Handler instance
func NewRequestHandler() *RequestHandler {
	return &RequestHandler{}
}

// HealthCheck checks the application is healthy
func (handler *RequestHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	commonUtil.JSON(w, http.StatusOK, map[string]string{
		"test": "ok",
	})
}
