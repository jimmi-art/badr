package responses

// ErrorResponse represents an error response.
type ErrorResponse struct {
	Error string         `json:"error"`          // Error message
	Data  map[string]any `json:"data,omitempty"` // Additional error data
}
