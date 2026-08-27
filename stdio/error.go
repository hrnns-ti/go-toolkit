package stdio

import (
	"encoding/json"
	"fmt"
)

// CustomError represents a structured application error containing a numeric code,
// a human-readable message, and optional contextual payload data.
type CustomError struct {
	Code    int
	Message string
	Context map[string]any
}

// Error formats the CustomError into a standard error string.
// If context data exists, it appends the context serialized as a JSON string.
func (e *CustomError) Error() string {
	if len(e.Context) == 0 {
		return fmt.Sprintf("[%d] %s", e.Code, e.Message)
	}

	data, err := json.Marshal(e.Context)
	if err != nil {
		return fmt.Sprintf("[%d] %s - Context: %v", e.Code, e.Message, e.Context)
	}
	return fmt.Sprintf("[%d] %s - Context: %s", e.Code, e.Message, string(data))
}

// HasContext attaches contextual key-value metadata to a copy of the CustomError.
// Using a value receiver ensures the original error template remains immutable and safe to reuse.
func (e CustomError) HasContext(data map[string]any) CustomError {
	e.Context = data
	return e
}
