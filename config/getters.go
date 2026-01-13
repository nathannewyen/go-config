package config

import (
	"strconv"
	"time"
)

// GetString retrieves a string value
func (c *Config) GetString(key string) string {
	value, exists := c.Get(key)
	if !exists {
		return ""
	}
	if str, ok := value.(string); ok {
		return str
	}
	return ""
}

// GetInt retrieves an integer value
func (c *Config) GetInt(key string) int {
	value, exists := c.Get(key)
	if !exists {
		return 0
	}
	switch v := value.(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	case string:
		intVal, _ := strconv.Atoi(v)
		return intVal
	}
	return 0
}

// GetBool retrieves a boolean value
func (c *Config) GetBool(key string) bool {
	value, exists := c.Get(key)
	if !exists {
		return false
	}
	switch v := value.(type) {
	case bool:
		return v
	case string:
		boolVal, _ := strconv.ParseBool(v)
		return boolVal
	}
	return false
}

// GetFloat retrieves a float64 value
func (c *Config) GetFloat(key string) float64 {
	value, exists := c.Get(key)
	if !exists {
		return 0
	}
	switch v := value.(type) {
	case float64:
		return v
	case float32:
		return float64(v)
	case int:
		return float64(v)
	case string:
		floatVal, _ := strconv.ParseFloat(v, 64)
		return floatVal
	}
	return 0
}

// GetDuration retrieves a duration value
func (c *Config) GetDuration(key string) time.Duration {
	value, exists := c.Get(key)
	if !exists {
		return 0
	}
	switch v := value.(type) {
	case time.Duration:
		return v
	case string:
		duration, _ := time.ParseDuration(v)
		return duration
	case int64:
		return time.Duration(v)
	}
	return 0
}

// GetStringSlice retrieves a string slice value
func (c *Config) GetStringSlice(key string) []string {
	value, exists := c.Get(key)
	if !exists {
		return nil
	}
	if slice, ok := value.([]string); ok {
		return slice
	}
	return nil
}
