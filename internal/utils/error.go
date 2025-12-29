package utils

// HTTPError represents an HTTP error response with a status code and a message
type HTTPError struct {
	Code    int    `json:"-"`
	Message string `json:"message"`
}

// Error implements the error interface for HTTPError
func (e *HTTPError) Error() string {
	return e.Message
}

// NewHTTPError creates a new HTTPError instance
func NewHTTPError(code int, message string) *HTTPError {
	return &HTTPError{
		Code:    code,
		Message: message,
	}
}
