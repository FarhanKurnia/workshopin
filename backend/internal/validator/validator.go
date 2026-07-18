package validator

import (
	v10 "github.com/go-playground/validator/v10"
)

// RegisterCustomValidators registers application-specific validation functions
// on the given validator engine. Extend this function as custom validators
// are needed (e.g. phone number format, Indonesian bank codes, etc.).
func RegisterCustomValidators(engine *v10.Validate) *v10.Validate {
	// Placeholder for future custom validators.
	// Example:
	//   engine.RegisterValidation("phone_id", validateIndonesianPhone)
	return engine
}
