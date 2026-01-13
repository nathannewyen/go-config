package config

import (
	"fmt"
	"strings"
)

// ValidationError represents a validation failure
type ValidationError struct {
	Key     string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Key, e.Message)
}

// Validator validates configuration values
type Validator struct {
	rules map[string][]ValidationRule
}

// ValidationRule is a function that validates a value
type ValidationRule func(key string, value interface{}) error

// NewValidator creates a new validator
func NewValidator() *Validator {
	return &Validator{
		rules: make(map[string][]ValidationRule),
	}
}

// AddRule adds a validation rule for a key
func (v *Validator) AddRule(key string, rule ValidationRule) {
	v.rules[key] = append(v.rules[key], rule)
}

// Validate validates the configuration
func (v *Validator) Validate(c *Config) []error {
	var errors []error

	for key, rules := range v.rules {
		value, _ := c.Get(key)
		for _, rule := range rules {
			if err := rule(key, value); err != nil {
				errors = append(errors, err)
			}
		}
	}

	return errors
}

// Required returns a rule that checks for presence
func Required() ValidationRule {
	return func(key string, value interface{}) error {
		if value == nil {
			return &ValidationError{Key: key, Message: "is required"}
		}
		if str, ok := value.(string); ok && str == "" {
			return &ValidationError{Key: key, Message: "is required"}
		}
		return nil
	}
}

// MinLength returns a rule for minimum string length
func MinLength(min int) ValidationRule {
	return func(key string, value interface{}) error {
		if str, ok := value.(string); ok {
			if len(str) < min {
				return &ValidationError{Key: key, Message: fmt.Sprintf("must be at least %d characters", min)}
			}
		}
		return nil
	}
}

// OneOf returns a rule that checks for allowed values
func OneOf(allowed ...string) ValidationRule {
	return func(key string, value interface{}) error {
		if str, ok := value.(string); ok {
			for _, a := range allowed {
				if str == a {
					return nil
				}
			}
			return &ValidationError{Key: key, Message: fmt.Sprintf("must be one of: %s", strings.Join(allowed, ", "))}
		}
		return nil
	}
}
