// Package util contains helper functions for truncate string, remove duplicates, etc
package util

import (
	// In-build imports
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"time"

	// Internal imports
	"common/constants"
	"common/model"
	// External imports
)

// TruncateString truncate given string to the given length
//
//	Example:
//	  TruncateString("three", 3) // Output: thr
func TruncateString(str string, length int) string {
	if length <= 0 {
		return ""
	}

	truncated := ""
	count := 0
	for _, char := range str {
		truncated += string(char)
		count++
		if count >= length {
			break
		}
	}
	return truncated
}

// Unique function removes duplicate elements from a slice of any comparable type
//
//	Example:
//	  persons := []Person{{"Alice", 30}, {"Bob", 25}, {"Alice", 30}}
//	  uniquePersons := Unique(persons) // Output: []Person{{"Alice", 30}, {"Bob", 25}}
func Unique[T comparable](items []T) []T {
	seen := make(map[T]bool)
	uniqueList := []T{}

	for _, item := range items {
		if !seen[item] {
			seen[item] = true
			uniqueList = append(uniqueList, item)
		}
	}

	return uniqueList
}

// Split slices given string into all substrings separated by sep and returns a slice of
// the substrings between those separators. It also remove any empty string in the slice.
func Split(s string, sep string) []string {
	var result []string

	for _, item := range strings.Split(s, sep) {
		if strings.TrimSpace(item) != "" {
			result = append(result, item)
		}
	}

	return result
}

// TrimStringFields trims whitespace from all string fields in a struct.
func TrimStringFields(input interface{}) {
	trimValue(reflect.ValueOf(input))
}

func trimValue(v reflect.Value) {
	if !v.IsValid() {
		return
	}

	// Dereference pointer
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return
		}
		v = v.Elem()
	}

	// Process struct
	if v.Kind() == reflect.Struct {
		for i := 0; i < v.NumField(); i++ {
			field := v.Field(i)

			if !field.CanSet() {
				continue
			}

			switch field.Kind() {
			case reflect.String:
				field.SetString(strings.TrimSpace(field.String()))
			case reflect.Struct, reflect.Ptr, reflect.Slice, reflect.Array:
				// Recursively trim nested struct fields
				trimValue(field)
			}
		}
	}

	// Process slice/array of structs or pointers to structs
	if v.Kind() == reflect.Slice || v.Kind() == reflect.Array {
		for i := 0; i < v.Len(); i++ {
			trimValue(v.Index(i))
		}
	}
}

// TODO
// Query  case in-sensitive way to retrieve URL query string/parameters.
// func Query(c *gin.Context, key string) string {
// 	queryParams := c.Request.URL.Query()

// 	for name, val := range queryParams {
// 		if strings.EqualFold(key, name) {
// 			return strings.TrimSpace(val[0])
// 		}
// 	}
// 	return ""
// }

// TODO
// DefaultQuery case in-sensitive way to retrieve URL query string/parameters with a default value.
// func DefaultQuery(c *gin.Context, key string, defaultValue string) string {
// 	value := Query(c, key)
// 	if value == "" {
// 		return defaultValue
// 	}

// 	return value
// }

// HandleContextError checks for contextual errors. It should used after the DB, cache or any operation that accepts
// context.
func HandleContextError(err error) (bool, model.ErrorResponse) {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return true, model.ErrorResponse{
			Code:    constants.RequestTimeout,
			Message: "Request timed out or cancelled by user",
		}
	}

	return false, model.ErrorResponse{}
}

// GetContextWithDefaultTimeout creates a derived context with a default timeout that can be passed to
// methods like database or cache operations to timeout after x second which will prevent long running of a task
func GetContextWithDefaultTimeout(ctx context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	timeoutErr := fmt.Sprintf(
		"task/operation didn't finish within timed out period of %d seconds",
		timeout,
	)

	ctxWithTimeout, cancelFunc := context.WithTimeoutCause(ctx, timeout, errors.New(timeoutErr))
	return ctxWithTimeout, cancelFunc
}

// JSON is a function used to set custom header values before calling gin's c.JSON() function.
func JSON(w http.ResponseWriter, code int, data any) {
	// TODO: Set headers
	// guid := c.GetString("GUID")
	// if guid != "" {
	// 	c.Writer.Header().Set("GUID", guid)
	// }

	// startTime := c.GetString("startTime")
	// if startTime != "" {
	// 	c.Writer.Header().Set("startTime", startTime)
	// }

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("endTime", time.Now().Format(time.RFC3339Nano))

	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
