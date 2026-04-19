package wolvpay

import "fmt"

// WolvPayError is the base error type for all WolvPay SDK errors.
type WolvPayError struct {
	Message string
}

func (e *WolvPayError) Error() string {
	return e.Message
}

// APIError is returned when the WolvPay API responds with a 4xx or 5xx status code.
type APIError struct {
	StatusCode int
	Message    string
	ErrorData  map[string]interface{}
}

func (e *APIError) Error() string {
	return fmt.Sprintf("WolvPay API error [%d]: %s", e.StatusCode, e.Message)
}

// WebhookError is returned when webhook signature verification fails.
type WebhookError struct {
	Message string
}

func (e *WebhookError) Error() string {
	return fmt.Sprintf("WolvPay webhook error: %s", e.Message)
}
