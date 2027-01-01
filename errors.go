package confire

import "go.rtnl.ai/confire/errors"

// Extract a parse error from an error if it is one.
func ParseError(err error) (*errors.ParseError, bool) {
	target := &errors.ParseError{}
	if ok := errors.As(err, &target); ok {
		return target, true
	}
	return nil, false
}

// Returns true if the underlying error is a parser error.
func IsParseError(err error) bool {
	target := &errors.ParseError{}
	return errors.As(err, &target)
}

// Extract validation errors from an error if it is one.
func ValidationErrors(err error) (errors.ValidationErrors, bool) {
	target := errors.ValidationErrors{}
	if ok := errors.As(err, &target); ok {
		return target, true
	}
	return nil, false
}

// Returns true if the underlying error is a validation error.
func IsValidationErrors(err error) bool {
	target := errors.ValidationErrors{}
	return errors.As(err, &target)
}

// Extract a configuration error from an error if it is one.
func InvalidConfig(err error) (*errors.InvalidConfig, bool) {
	target := &errors.InvalidConfig{}
	if ok := errors.As(err, &target); ok {
		return target, true
	}
	return nil, false
}

// Returns true if the underlying error is a configuration error.
func IsInvalidConfig(err error) bool {
	target := &errors.InvalidConfig{}
	return errors.As(err, &target)
}

// Bringing in the errors from the errors package for convenience.
var (
	Required = errors.Required
	Invalid  = errors.Invalid
	Parse    = errors.Parse
	Wrap     = errors.Wrap
	Join     = errors.Join
)
