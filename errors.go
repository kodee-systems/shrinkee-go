package shrinkee

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
)

// APIError is a call that failed, or one failed file of ProcessMany.
type APIError struct {
	// Status is the HTTP status, or 0 when no response arrived.
	Status int
	// Code is the error code, for example HTTP_INVALID_IMAGE.
	Code string
	// Message says what went wrong.
	Message string
	// Details of the error. It is empty when there are none.
	Details map[string]any
	// RetryAfter is the seconds the API asked to wait, or nil.
	RetryAfter *float64
	// RequestID is the ID of the request. Include it when you contact support.
	RequestID string

	cause error
}

// Error returns the message.
func (e *APIError) Error() string {
	return e.Message
}

// Unwrap returns the error that caused this one, such as an *fs.PathError, or nil.
func (e *APIError) Unwrap() error {
	return e.cause
}

func newError(status int, code, message string) *APIError {
	return &APIError{Status: status, Code: code, Message: message, Details: map[string]any{}}
}

// invalid is an input or an option that is refused before a request.
func invalid(message string) *APIError {
	return newError(http.StatusBadRequest, "INVALID_REQUEST", message)
}

func networkError(cause error) *APIError {
	err := newError(0, "NETWORK_ERROR", cause.Error())
	err.cause = cause
	return err
}

func tooLarge(size int64) *APIError {
	err := newError(http.StatusRequestEntityTooLarge, "HTTP_LIMIT_EXCEEDED", "File exceeds 50 MiB")
	err.Details = map[string]any{"limit_bytes": MaxFileBytes, "size_bytes": size, "local": true}
	return err
}

// responseError is the error of a response whose status is not 200.
func responseError(response *http.Response, body []byte) *APIError {
	var payload struct {
		Error struct {
			Code    string         `json:"code"`
			Message string         `json:"message"`
			Details map[string]any `json:"details"`
		} `json:"error"`
	}
	// An answer from a proxy is not JSON: the fields stay empty.
	_ = json.Unmarshal(body, &payload)
	err := newError(response.StatusCode, payload.Error.Code, payload.Error.Message)
	if err.Code == "" {
		err.Code = "HTTP_ERROR"
	}
	if err.Message == "" {
		err.Message = describe(response.StatusCode, body)
	}
	if payload.Error.Details != nil {
		err.Details = payload.Error.Details
	}
	err.RetryAfter = retryAfter(response.Header.Get("Retry-After"))
	err.RequestID = response.Header.Get("X-Request-Id")
	return err
}

var htmlTag = regexp.MustCompile(`<[^>]*>`)

// describe gives the first words of an answer that is not the API's own JSON, such as a firewall page.
func describe(status int, body []byte) string {
	body = body[:min(len(body), 2000)]
	words := []rune(strings.Join(strings.Fields(htmlTag.ReplaceAllString(string(body), " ")), " "))
	if len(words) == 0 {
		return fmt.Sprintf("HTTP %d", status)
	}
	return fmt.Sprintf("HTTP %d: %s", status, string(words[:min(len(words), 120)]))
}

// isFatal is true when every other file of a run would fail in the same way.
func (e *APIError) isFatal() bool {
	switch e.Status {
	case http.StatusUnauthorized, http.StatusPaymentRequired, http.StatusForbidden:
		return true
	}
	return e.Code == "DAILY_CAP_REACHED"
}

// abortedAfter is the error of a file that was not sent because of the fatal error cause.
func abortedAfter(cause *APIError) *APIError {
	err := newError(cause.Status, "ABORTED_AFTER_FATAL", "Stopped after a fatal error")
	err.Details = map[string]any{
		"code": cause.Code, "message": cause.Message, "status": cause.Status,
		"details": cause.Details, "requestId": cause.RequestID,
	}
	return err
}
