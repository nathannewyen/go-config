package config

// Merge merges another config into this one
func (c *Config) Merge(other *Config) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	other.mutex.RLock()
	defer other.mutex.RUnlock()

	for key, value := range other.values {
		c.values[key] = value
	}
}

// MergeMap merges a map into the configuration
func (c *Config) MergeMap(data map[string]interface{}) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	for key, value := range data {
		c.values[key] = value
	}
}

// Override replaces values only if they exist
func (c *Config) Override(data map[string]interface{}) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	for key, value := range data {
		if _, exists := c.values[key]; exists {
			c.values[key] = value
		}
	}
}

// Clone creates a copy of the configuration
func (c *Config) Clone() *Config {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	newConfig := New()
	for key, value := range c.values {
		newConfig.values[key] = value
	}

	return newConfig
}

// Sub returns a subset of config with keys starting with prefix
func (c *Config) Sub(prefix string) *Config {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	subConfig := New()
	prefixWithDot := prefix + "."

	for key, value := range c.values {
		if len(key) > len(prefixWithDot) && key[:len(prefixWithDot)] == prefixWithDot {
			newKey := key[len(prefixWithDot):]
			subConfig.values[newKey] = value
		}
	}

	return subConfig
}
