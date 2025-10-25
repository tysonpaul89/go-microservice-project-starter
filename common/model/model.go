// Package model contains request, response and error structs
package model

// ErrorResponse is the struct used in response body to send error details
type ErrorResponse struct {
	Code    string `json:"errorCode"`
	Message string `json:"message"`
}

// HealthCheckResponse is the struct used in the response body to send the health check status
type HealthCheckResponse struct {
	Status string `json:"status"`
}
