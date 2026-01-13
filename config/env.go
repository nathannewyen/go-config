package config

import (
	"os"
	"strings"
)

// LoadEnv loads configuration from environment variables
func (c *Config) LoadEnv() {
	c.LoadEnvWithPrefix("")
}

// LoadEnvWithPrefix loads environment variables with a prefix
func (c *Config) LoadEnvWithPrefix(prefix string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	for _, env := range os.Environ() {
		parts := strings.SplitN(env, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := parts[0]
		value := parts[1]

		if prefix != "" {
			if !strings.HasPrefix(key, prefix) {
				continue
			}
			key = strings.TrimPrefix(key, prefix)
			key = strings.TrimPrefix(key, "_")
		}

		// Convert to lowercase with dots
		key = strings.ToLower(key)
		key = strings.ReplaceAll(key, "_", ".")

		c.values[key] = value
	}
}

// BindEnv binds a specific environment variable to a config key
func (c *Config) BindEnv(configKey string, envKey string) {
	value := os.Getenv(envKey)
	if value != "" {
		c.Set(configKey, value)
	}
}

// BindEnvs binds multiple environment variables
func (c *Config) BindEnvs(bindings map[string]string) {
	for configKey, envKey := range bindings {
		c.BindEnv(configKey, envKey)
	}
}

// AutomaticEnv enables automatic env binding for all keys
func (c *Config) AutomaticEnv(prefix string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	for key := range c.values {
		envKey := strings.ToUpper(key)
		envKey = strings.ReplaceAll(envKey, ".", "_")
		if prefix != "" {
			envKey = prefix + "_" + envKey
		}

		envValue := os.Getenv(envKey)
		if envValue != "" {
			c.values[key] = envValue
		}
	}
}
