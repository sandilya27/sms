package httpapi

import (
	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
)

// Response bodies.
type One[T any] struct{ Body T }
type List[T any] struct {
	Body []T `nullable:"false"`
}
type None struct{}

// ByID is for paths with an {id}. Embedded input types must be exported, or they are silently ignored.
type ByID struct {
	ID uuid.UUID `path:"id"`
}

// Invalid names each wrong field, in the same shape as the built-in validation.
func Invalid(fields map[string]string) error {
	if len(fields) == 0 {
		return nil
	}
	var details []error
	for name, message := range fields {
		details = append(details, &huma.ErrorDetail{Location: "body." + name, Message: message})
	}
	return huma.Error422UnprocessableEntity("validation failed", details...)
}
