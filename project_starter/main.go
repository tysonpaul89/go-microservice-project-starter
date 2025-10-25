// Main package, initializes logger, database, config files, web servers, etc.
package main

import (
	// In-build imports
	"context"
	_ "embed"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	// Internal imports
	"common/config"
	commonLog "common/log"
	"project_starter/routes"
	// External imports
)

//go:embed envs/common.env
var commonConfigFile []byte

func main() {
	config.ReadEnvironmentFile(commonConfigFile)

	// Create context that listens for the interrupt signal from the OS.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// ============= Initializing Logger ============
	commonLog.InitializeLogger(&commonLog.LoggerOptions{
		LogToConsoleOnly: true,
		Level:            config.GetEnv("LOG_LEVEL", "INFO"),
	})

	// setting log instance
	log := commonLog.With(
		"env", config.GetEnv("env"),
	)

	log.Info("Started execution of the main function")

	// ============= Initializing Database and Cache ============

	// ============ HTTP configuration ============
	router := http.NewServeMux()

	// basePath := constants.V1Path

	// G-zip compression
	// TODO: middleware for G-zip compression

	// CORS Middleware to allow Frontend and Swagger UI to access backend which uses different domain names.
	// TODO: middleware for CORS

	// Middleware will block requests if db and cache connection is not available
	// TODO: CheckServiceAvailability middleware
	// router.Use(middleware.CheckServiceAvailability(
	// 	[]middleware.RouteDetail{ // Apply the middleware logic only for the given roustarttes
	// 		{Path: basePath + "/projectStarter/health/db", OnDBFailure: true},
	// 		{Path: basePath + "/projectStarter/health/cache", OnCacheFailure: true},
	// 	},
	// 	connManager,
	// ))

	// Middleware to timeout after given duration.
	// TODO: timeout middleware
	requestTimeout := time.Duration(config.GetEnvInt("REQUEST_TIMEOUT", 60)) * time.Second
	// router.Use(middleware.TimeoutMiddleware(&middleware.TimeoutMiddlewareConfig{RequestTimeout: requestTimeout}))

	// TODO: Recovery middleware
	// Recover middleware will intercept any uncaught errors and logs them.
	// IMPORTANT: This Recovery middleware should be placed below TimeoutMiddleware for better panic error logging
	// router.Use(middleware.Recovery())

	// Register all the endpoints and inject the database wrapper into the handlers
	routes.RegisterEndpoints(router)

	// ============ HTTP server configuration ============
	// How long the server waits for a client to send the full request(headers + body).
	readTimeout := time.Duration(config.GetEnvInt("SERVER_READ_TIMEOUT", 5)) * time.Second

	// How long the server waits to send a response to the client.
	// NOTE: Adding extra 100 milliseconds to complete writing response body before timeout response
	writeTimeout := requestTimeout + (100 * time.Millisecond)

	// How long an idle connection(without requests) is kept open.
	idleTimeout := time.Duration(config.GetEnvInt("SERVER_IDLE_TIMEOUT", 60)) * time.Second

	// Wrap the router to provide a custom 404
	// customHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	// 	// Check if router has a handler for this request
	// 	_, pattern := router.Handler(r)
	// 	if pattern == "" {
	// 		// Custom 404 response
	// 		commonUtil.JSON(w,
	// 			http.StatusNotFound,
	// 			commonModel.ErrorResponse{
	// 				Code:    commonConstants.NotFoundError,
	// 				Message: "Page not found",
	// 			})
	// 		return
	// 	}
	// 	// Pass the request to the original router
	// 	router.ServeHTTP(w, r)
	// })

	server := http.Server{
		Addr:         config.GetEnv("APP_PORT", ":8080"), // Gets the port from the environment variable
		Handler:      router,                             // set the default handler
		ReadTimeout:  readTimeout,                        // max time to read request from the client
		WriteTimeout: writeTimeout,                       // max time to write response to the client
		IdleTimeout:  idleTimeout,                        // max time for connections using TCP Keep-Alive

	}

	// Initializing the server in a goroutine so that
	// it won't block the graceful shutdown handling below
	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error(fmt.Sprintf("listen: %s\n", err))
			os.Exit(1)
		}
	}()

	// Listen for the interrupt signal.
	<-ctx.Done()

	// Restore default behavior on the interrupt signal and notify user of shutdown.
	log.Info("shutting down gracefully")

	// The context is used to allow the server run for 20 seconds to finish
	// the request it is currently handling
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer func() {
		cancel()
		os.Exit(1)
	}()
	if err := server.Shutdown(ctx); err != nil {
		log.Error(fmt.Sprintf("Server forced to shutdown: %s", err))
	}

	log.Info("Server exiting")
}
