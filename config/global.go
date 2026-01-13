package config

// globalConfig is the default configuration instance
var globalConfig = New()

// Global returns the global configuration instance
func Global() *Config {
	return globalConfig
}

// Set sets a value in global config
func Set(key string, value interface{}) {
	globalConfig.Set(key, value)
}

// Get retrieves a value from global config
func Get(key string) (interface{}, bool) {
	return globalConfig.Get(key)
}

// GetString retrieves a string from global config
func GetString(key string) string {
	return globalConfig.GetString(key)
}

// GetInt retrieves an int from global config
func GetInt(key string) int {
	return globalConfig.GetInt(key)
}

// GetBool retrieves a bool from global config
func GetBool(key string) bool {
	return globalConfig.GetBool(key)
}

// GetFloat retrieves a float from global config
func GetFloat(key string) float64 {
	return globalConfig.GetFloat(key)
}

// Has checks if a key exists in global config
func Has(key string) bool {
	return globalConfig.Has(key)
}

// LoadJSON loads JSON into global config
func LoadJSON(filePath string) error {
	return globalConfig.LoadJSON(filePath)
}

// LoadYAML loads YAML into global config
func LoadYAML(filePath string) error {
	return globalConfig.LoadYAML(filePath)
}

// LoadEnv loads environment into global config
func LoadEnv() {
	globalConfig.LoadEnv()
}

// SetGlobal replaces the global configuration
func SetGlobal(c *Config) {
	globalConfig = c
}

// Reset clears the global configuration
func Reset() {
	globalConfig = New()
}
