package validator

import (
	"fmt"
	"time"
)

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (e *FieldError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

func Required(field, value string) *FieldError {
	if value == "" {
		return &FieldError{Field: field, Message: "is required"}
	}
	return nil
}

func PositiveID(field string, id int) *FieldError {
	if id <= 0 {
		return &FieldError{Field: field, Message: "must be a positive integer"}
	}
	return nil
}

func DateFormat(field, value string) *FieldError {
	if value == "" {
		return nil
	}
	_, err := time.Parse("2006-01-02", value)
	if err != nil {
		return &FieldError{Field: field, Message: "must be in YYYY-MM-DD format"}
	}
	return nil
}

func MinLength(field, value string, min int) *FieldError {
	if value != "" && len([]rune(value)) < min {
		return &FieldError{Field: field, Message: fmt.Sprintf("must be at least %d characters", min)}
	}
	return nil
}

func NotEmpty(resource string, count int) *FieldError {
	if count == 0 {
		return &FieldError{Field: resource, Message: "no data found"}
	}
	return nil
}

func RequireAtLeastOne(field string, values ...string) *FieldError {
	for _, v := range values {
		if v != "" {
			return nil
		}
	}
	return &FieldError{Field: field, Message: "at least one is required"}
}
