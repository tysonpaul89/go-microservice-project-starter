package config

import (
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// ReadEnvironmentFile loads environment variables from the given embedded .env data
// Example: var envExample = []byte(`NAME=test`)
//
//	config.ReadEnvironmentFile(envExample)
//	fmt.Print(config.GetEnv("NAME"))
func ReadEnvironmentFile(data []byte) {
	// Parse from []byte
	envMap, err := godotenv.Unmarshal(string(data))
	if err != nil {
		log.Fatalf("Error parsing env data: %v", err)
	}

	// Set parsed variables into environment
	for key, value := range envMap {
		os.Setenv(key, value)
	}
}

// GetEnv gets the given key data by looking it up in application configuration file and environment variables.
// Function will return the given default value if key is not found
// Function searches value first in the configuration file and if not found then in environment variables.
// Example: config.GetEnv("PORT") or config.GetEnv("PORT", ":8080")
func GetEnv(key string, defaultValue ...string) string {
	// Searches in the environment OS variables
	val, ok := os.LookupEnv(key)

	if ok {
		// Searches in the configuration files
		value := strings.TrimSpace(val)

		if len(value) > 0 {
			return value
		}

		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
	}

	return ""
}

// GetEnvInt gets the given environment variable and convert integer type.
// Example: config.GetEnvInt("DB_READ_TIMEOUT", 5)
func GetEnvInt(key string, defaultValue int) int {
	strVal := GetEnv(key)

	val, err := strconv.Atoi(strVal)
	if err != nil {
		return defaultValue
	}

	return val
}

// SetEnv sets the value of the environment variable named by the key. It returns an error, if any.
func SetEnv(key, value string) {
	os.Setenv(key, value)
}

// Unset a given key from the environment variable.
func Unsetenv(key string) error {
	return os.Unsetenv(key)
}
