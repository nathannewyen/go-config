package config

import (
	"reflect"
	"strconv"
	"strings"
)

// Unmarshal maps configuration to a struct
func (c *Config) Unmarshal(target interface{}) error {
	return c.UnmarshalWithPrefix("", target)
}

// UnmarshalWithPrefix maps configuration with a key prefix to a struct
func (c *Config) UnmarshalWithPrefix(prefix string, target interface{}) error {
	targetValue := reflect.ValueOf(target)
	if targetValue.Kind() != reflect.Ptr {
		return &ConfigError{Message: "target must be a pointer"}
	}

	targetValue = targetValue.Elem()
	if targetValue.Kind() != reflect.Struct {
		return &ConfigError{Message: "target must be a pointer to struct"}
	}

	return c.unmarshalStruct(prefix, targetValue)
}

// unmarshalStruct fills struct fields from config
func (c *Config) unmarshalStruct(prefix string, structValue reflect.Value) error {
	structType := structValue.Type()

	for i := 0; i < structValue.NumField(); i++ {
		field := structValue.Field(i)
		fieldType := structType.Field(i)

		if !field.CanSet() {
			continue
		}

		// Get config key from tag or field name
		configKey := fieldType.Tag.Get("config")
		if configKey == "" {
			configKey = strings.ToLower(fieldType.Name)
		}

		if prefix != "" {
			configKey = prefix + "." + configKey
		}

		value, exists := c.Get(configKey)
		if !exists {
			continue
		}

		setFieldValue(field, value)
	}

	return nil
}

// setFieldValue sets a reflect.Value from an interface{}
func setFieldValue(field reflect.Value, value interface{}) {
	switch field.Kind() {
	case reflect.String:
		if str, ok := value.(string); ok {
			field.SetString(str)
		}
	case reflect.Int, reflect.Int64:
		switch v := value.(type) {
		case int:
			field.SetInt(int64(v))
		case float64:
			field.SetInt(int64(v))
		case string:
			intVal, _ := strconv.ParseInt(v, 10, 64)
			field.SetInt(intVal)
		}
	case reflect.Bool:
		switch v := value.(type) {
		case bool:
			field.SetBool(v)
		case string:
			boolVal, _ := strconv.ParseBool(v)
			field.SetBool(boolVal)
		}
	case reflect.Float64:
		switch v := value.(type) {
		case float64:
			field.SetFloat(v)
		case string:
			floatVal, _ := strconv.ParseFloat(v, 64)
			field.SetFloat(floatVal)
		}
	}
}

// ConfigError represents a configuration error
type ConfigError struct {
	Message string
}

func (e *ConfigError) Error() string {
	return e.Message
}
