package config

import (
	"encoding/json"
	"os"
)

// LoadJSON loads configuration from a JSON file
func (c *Config) LoadJSON(filePath string) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	return c.ParseJSON(data)
}

// ParseJSON parses JSON data into configuration
func (c *Config) ParseJSON(data []byte) error {
	var values map[string]interface{}

	err := json.Unmarshal(data, &values)
	if err != nil {
		return err
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()

	flattenJSON("", values, c.values)
	return nil
}

// flattenJSON flattens nested JSON into dot-notation keys
func flattenJSON(prefix string, input map[string]interface{}, output map[string]interface{}) {
	for key, value := range input {
		fullKey := key
		if prefix != "" {
			fullKey = prefix + "." + key
		}

		switch v := value.(type) {
		case map[string]interface{}:
			flattenJSON(fullKey, v, output)
		default:
			output[fullKey] = v
		}
	}
}

// SaveJSON saves configuration to a JSON file
func (c *Config) SaveJSON(filePath string) error {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	data, err := json.MarshalIndent(c.values, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filePath, data, 0644)
}

// ToJSON returns configuration as JSON bytes
func (c *Config) ToJSON() ([]byte, error) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	return json.Marshal(c.values)
}
