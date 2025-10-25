// Package constants contains commonly used error codes
package constants

const (
	// ServerError is the constant assigned to the model.ErrorResponse.Code to hint an internal server error
	ServerError = "SERVICE_ERROR"

	// AuthError is the constant assigned to the model.ErrorResponse.Code to hint an authorization error
	AuthError = "AUTHENTICATION_ERROR"

	// RequestTimeout is the constant assigned to the model.ErrorResponse.Code to hint an request timeout error
	// due to a context timeout or request cancellation by client
	RequestTimeout = "REQUEST_TIMEOUT_ERROR"

	// ServiceUnavailable is the constant assigned to the model.ErrorResponse.Code to hint that the
	// service is temporarily unavailable due to connection issues, maintenance, etc.
	ServiceUnavailable = "SERVICE_UNAVAILABLE_ERROR"

	// NotFoundError is the constant assigned to the model.ErrorResponse.Code to hint an 404 not found page
	NotFoundError = "DATA_NOT_FOUND_ERROR"

	// InputValidationError is an error code to hint mandatory field input validation error
	InputValidationError = "INPUT_VALIDATION_ERROR"
)
