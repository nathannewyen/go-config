package config

import (
	"fmt"
	"strings"
)

// Keys returns all configuration keys
func (c *Config) Keys() []string {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	keys := make([]string, 0, len(c.values))
	for key := range c.values {
		keys = append(keys, key)
	}
	return keys
}

// Size returns the number of configuration values
func (c *Config) Size() int {
	c.mutex.RLock()
	defer c.mutex.RUnlock()
	return len(c.values)
}

// Clear removes all configuration values
func (c *Config) Clear() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.values = make(map[string]interface{})
}

// Debug returns a formatted string of all config for debugging
func (c *Config) Debug() string {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	var builder strings.Builder
	builder.WriteString("Configuration:\n")

	for key, value := range c.values {
		builder.WriteString(fmt.Sprintf("  %s: %v\n", key, value))
	}

	return builder.String()
}

// MustGetString panics if key doesn't exist
func (c *Config) MustGetString(key string) string {
	if !c.Has(key) {
		panic(fmt.Sprintf("required config key not found: %s", key))
	}
	return c.GetString(key)
}

// MustGetInt panics if key doesn't exist
func (c *Config) MustGetInt(key string) int {
	if !c.Has(key) {
		panic(fmt.Sprintf("required config key not found: %s", key))
	}
	return c.GetInt(key)
}
