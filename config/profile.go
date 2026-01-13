package config

import (
	"os"
	"path/filepath"
)

// Profile represents a configuration profile (dev, staging, prod)
type Profile struct {
	Name     string
	BasePath string
	Config   *Config
}

// NewProfile creates a new configuration profile
func NewProfile(name string, basePath string) *Profile {
	return &Profile{
		Name:     name,
		BasePath: basePath,
		Config:   New(),
	}
}

// Load loads the profile configuration files
func (p *Profile) Load() error {
	// Load base config
	baseFile := filepath.Join(p.BasePath, "config.json")
	if fileExists(baseFile) {
		if err := p.Config.LoadJSON(baseFile); err != nil {
			return err
		}
	}

	// Load profile-specific config
	profileFile := filepath.Join(p.BasePath, "config."+p.Name+".json")
	if fileExists(profileFile) {
		if err := p.Config.LoadJSON(profileFile); err != nil {
			return err
		}
	}

	// Load environment overrides
	p.Config.LoadEnv()

	return nil
}

// fileExists checks if a file exists
func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// LoadProfile loads configuration for a specific profile
func LoadProfile(profile string, basePath string) (*Config, error) {
	p := NewProfile(profile, basePath)
	err := p.Load()
	if err != nil {
		return nil, err
	}
	return p.Config, nil
}

// LoadFromEnvProfile loads config based on APP_ENV environment variable
func LoadFromEnvProfile(basePath string) (*Config, error) {
	profile := os.Getenv("APP_ENV")
	if profile == "" {
		profile = "development"
	}
	return LoadProfile(profile, basePath)
}
