// Package routes contains all the routes
package routes

import (
	// In-build imports
	"net/http"
	"project_starter/handler"
	// Internal imports
)

// RegisterEndpoints function to register all the routes to this application.
func RegisterEndpoints(router *http.ServeMux) {
	requestHandler := handler.NewRequestHandler()

	// Router group for v1 APIs
	router.HandleFunc("/api/v1/projectStarter/health", requestHandler.HealthCheck)

}
