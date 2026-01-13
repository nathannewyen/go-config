package config

import (
	"sync"
)

// Config holds application configuration
type Config struct {
	values map[string]interface{}
	mutex  sync.RWMutex
}

// New creates a new Config instance
func New() *Config {
	return &Config{
		values: make(map[string]interface{}),
	}
}

// Set stores a configuration value
func (c *Config) Set(key string, value interface{}) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.values[key] = value
}

// Get retrieves a configuration value
func (c *Config) Get(key string) (interface{}, bool) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()
	value, exists := c.values[key]
	return value, exists
}

// Has checks if a key exists
func (c *Config) Has(key string) bool {
	c.mutex.RLock()
	defer c.mutex.RUnlock()
	_, exists := c.values[key]
	return exists
}

// Delete removes a configuration value
func (c *Config) Delete(key string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	delete(c.values, key)
}

// All returns all configuration values
func (c *Config) All() map[string]interface{} {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	copy := make(map[string]interface{})
	for k, v := range c.values {
		copy[k] = v
	}
	return copy
}
