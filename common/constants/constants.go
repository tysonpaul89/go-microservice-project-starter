package constants

import (
	"time"

	"common/config"
)

var (
	// Environment is the constant used in IF statements to compare the application environment
	Environment = struct {
		DEV, UAT, PREF, PROD string
	}{
		DEV:  "DEV",
		UAT:  "UAT",
		PREF: "PREF",
		PROD: "PROD",
	}
)

// DefaultTimeout is used to set timeout for contexts.
// This is the maximum time that a given process with context can take to finish its task
// This is mainly used to set timeout for the cache and database queries.
var DefaultTimeout time.Duration = time.Duration(config.GetEnvInt("DEFAULT_QUERY_TIMEOUT", 30)) * time.Second

// DefaultTimeoutExt same as DefaultTimeout but have more time
var DefaultTimeoutExt time.Duration = time.Duration(config.GetEnvInt("DEFAULT_QUERY_TIMEOUT_EXT", 60)) * time.Second
