package config

import (
	"encoding/base64"
	"os"
)

// SecretProvider defines interface for secret storage
type SecretProvider interface {
	GetSecret(key string) (string, error)
}

// EnvSecretProvider reads secrets from environment variables
type EnvSecretProvider struct {
	prefix string
}

// NewEnvSecretProvider creates a new environment secret provider
func NewEnvSecretProvider(prefix string) *EnvSecretProvider {
	return &EnvSecretProvider{prefix: prefix}
}

// GetSecret retrieves a secret from environment
func (p *EnvSecretProvider) GetSecret(key string) (string, error) {
	envKey := p.prefix + key
	return os.Getenv(envKey), nil
}

// FileSecretProvider reads secrets from files
type FileSecretProvider struct {
	basePath string
}

// NewFileSecretProvider creates a file-based secret provider
func NewFileSecretProvider(basePath string) *FileSecretProvider {
	return &FileSecretProvider{basePath: basePath}
}

// GetSecret reads a secret from a file
func (p *FileSecretProvider) GetSecret(key string) (string, error) {
	filePath := p.basePath + "/" + key
	data, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// LoadSecret loads a secret using the provider
func (c *Config) LoadSecret(key string, provider SecretProvider) error {
	secret, err := provider.GetSecret(key)
	if err != nil {
		return err
	}
	c.Set(key, secret)
	return nil
}

// EncodeSecret encodes a value as base64
func EncodeSecret(value string) string {
	return base64.StdEncoding.EncodeToString([]byte(value))
}

// DecodeSecret decodes a base64 secret
func DecodeSecret(encoded string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
