package config

import "time"

// GetStringDefault retrieves a string or returns default
func (c *Config) GetStringDefault(key string, defaultValue string) string {
	if !c.Has(key) {
		return defaultValue
	}
	return c.GetString(key)
}

// GetIntDefault retrieves an int or returns default
func (c *Config) GetIntDefault(key string, defaultValue int) int {
	if !c.Has(key) {
		return defaultValue
	}
	return c.GetInt(key)
}

// GetBoolDefault retrieves a bool or returns default
func (c *Config) GetBoolDefault(key string, defaultValue bool) bool {
	if !c.Has(key) {
		return defaultValue
	}
	return c.GetBool(key)
}

// GetFloatDefault retrieves a float or returns default
func (c *Config) GetFloatDefault(key string, defaultValue float64) float64 {
	if !c.Has(key) {
		return defaultValue
	}
	return c.GetFloat(key)
}

// GetDurationDefault retrieves a duration or returns default
func (c *Config) GetDurationDefault(key string, defaultValue time.Duration) time.Duration {
	if !c.Has(key) {
		return defaultValue
	}
	return c.GetDuration(key)
}

// SetDefault sets a value only if key doesn't exist
func (c *Config) SetDefault(key string, value interface{}) {
	if !c.Has(key) {
		c.Set(key, value)
	}
}

// SetDefaults sets multiple defaults at once
func (c *Config) SetDefaults(defaults map[string]interface{}) {
	for key, value := range defaults {
		c.SetDefault(key, value)
	}
}
