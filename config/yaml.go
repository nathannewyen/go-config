package config

import (
	"os"
	"strings"
)

// LoadYAML loads configuration from a YAML file
// Simple YAML parser for key: value format
func (c *Config) LoadYAML(filePath string) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	return c.ParseYAML(data)
}

// ParseYAML parses YAML data into configuration
func (c *Config) ParseYAML(data []byte) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	lines := strings.Split(string(data), "\n")
	var currentPrefix string
	var currentIndent int

	for _, line := range lines {
		// Skip empty lines and comments
		trimmedLine := strings.TrimSpace(line)
		if trimmedLine == "" || strings.HasPrefix(trimmedLine, "#") {
			continue
		}

		// Calculate indent level
		indent := len(line) - len(strings.TrimLeft(line, " \t"))

		// Reset prefix if indent decreased
		if indent <= currentIndent && currentPrefix != "" {
			parts := strings.Split(currentPrefix, ".")
			if indent == 0 {
				currentPrefix = ""
			} else {
				currentPrefix = strings.Join(parts[:len(parts)-1], ".")
			}
		}

		// Parse key: value
		if strings.Contains(trimmedLine, ":") {
			colonIndex := strings.Index(trimmedLine, ":")
			key := strings.TrimSpace(trimmedLine[:colonIndex])
			value := strings.TrimSpace(trimmedLine[colonIndex+1:])

			fullKey := key
			if currentPrefix != "" {
				fullKey = currentPrefix + "." + key
			}

			if value == "" {
				// Nested section
				currentPrefix = fullKey
				currentIndent = indent
			} else {
				// Remove quotes from value
				value = strings.Trim(value, "\"'")
				c.values[fullKey] = value
			}
		}
	}

	return nil
}

// SaveYAML saves configuration as YAML
func (c *Config) SaveYAML(filePath string) error {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	var builder strings.Builder
	for key, value := range c.values {
		builder.WriteString(key)
		builder.WriteString(": ")
		builder.WriteString(formatYAMLValue(value))
		builder.WriteString("\n")
	}

	return os.WriteFile(filePath, []byte(builder.String()), 0644)
}

// formatYAMLValue formats a value for YAML output
func formatYAMLValue(value interface{}) string {
	switch v := value.(type) {
	case string:
		if strings.Contains(v, " ") {
			return "\"" + v + "\""
		}
		return v
	default:
		return ""
	}
}
