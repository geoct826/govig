package service

// Platform codes shared by the GraphQL gate and require helpers.
// Domain-specific codes live as consts in that feature; the string is the log event.
const (
	EventAuthInvalid   = "auth.invalid"
	EventAuthForbidden = "auth.forbidden"
	EventAuthError     = "auth.error" // GraphQL cover only; real cause is the log event via FailOpaque
	EventAppError      = "app.error"
)

// APIError is a GraphQL resolver error. Code is extensions.code (usually the log event).
type APIError struct {
	Code    string
	Message string
}

func (e *APIError) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

// Extensions satisfies graphql-go so code appears in the response.
func (e *APIError) Extensions() map[string]interface{} {
	if e == nil || e.Code == "" {
		return nil
	}
	return map[string]interface{}{"code": e.Code}
}

// Fail logs Event with event=code and returns an *APIError for the resolver.
func Fail(c *ContextDetail, severity, code, message string) error {
	Event(c, severity, code, message)
	return &APIError{Code: code, Message: message}
}

// FailOpaque logs logEvent and returns extensions.code = EventAuthError.
func FailOpaque(c *ContextDetail, severity, logEvent, message string) error {
	Event(c, severity, logEvent, message)
	return &APIError{Code: EventAuthError, Message: message}
}
