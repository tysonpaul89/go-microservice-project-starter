// Package constants contains commonly used constants
package constants

import (
	"common/config"
)

// Env is a used in the code to get the current environment name. ie, DEV or PROD
// This is useful to make IF statement based on the current environment of the application.
var Env string

// This function is called only once when its imported and is used to initialize the global variable
func init() {
	// Check the value passed in the `env` environment variable and sets value in the global Env variable
	// DEV will be set as default environment when `env` is not provided
	Env = config.GetEnv("env", "DEV")
}

const (
	// V1Path constant contains the version path of the API URL
	V1Path string = "/api/v1"
)
