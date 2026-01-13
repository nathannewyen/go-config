package main

import (
	"fmt"
	"time"

	"github.com/nathannewyen/go-config/config"
)

// AppConfig represents application configuration
type AppConfig struct {
	AppName  string `config:"app.name"`
	Port     int    `config:"server.port"`
	Debug    bool   `config:"debug"`
	LogLevel string `config:"log.level"`
}

func main() {
	// Create new config
	cfg := config.New()

	// Set some values
	cfg.Set("app.name", "MyApp")
	cfg.Set("server.port", 8080)
	cfg.Set("debug", true)
	cfg.Set("database.host", "localhost")
	cfg.Set("database.port", 5432)

	fmt.Println("=== Basic Usage ===")
	fmt.Printf("App Name: %s\n", cfg.GetString("app.name"))
	fmt.Printf("Port: %d\n", cfg.GetInt("server.port"))
	fmt.Printf("Debug: %t\n", cfg.GetBool("debug"))

	// Default values
	fmt.Println("\n=== Default Values ===")
	fmt.Printf("Timeout: %s\n", cfg.GetDurationDefault("timeout", 30*time.Second))
	fmt.Printf("Max Conn: %d\n", cfg.GetIntDefault("max_connections", 100))

	// Sub-config
	fmt.Println("\n=== Sub-Config ===")
	dbConfig := cfg.Sub("database")
	fmt.Printf("DB Host: %s\n", dbConfig.GetString("host"))
	fmt.Printf("DB Port: %d\n", dbConfig.GetInt("port"))

	// Validation
	fmt.Println("\n=== Validation ===")
	validator := config.NewValidator()
	validator.AddRule("app.name", config.Required())
	validator.AddRule("app.name", config.MinLength(3))

	errors := validator.Validate(cfg)
	if len(errors) == 0 {
		fmt.Println("Configuration is valid!")
	}

	// Unmarshal to struct
	fmt.Println("\n=== Unmarshal to Struct ===")
	cfg.Set("log.level", "info")
	var appConfig AppConfig
	cfg.Unmarshal(&appConfig)
	fmt.Printf("Unmarshaled: %+v\n", appConfig)

	// Debug output
	fmt.Println("\n=== Debug Output ===")
	fmt.Print(cfg.Debug())

	// Global config
	fmt.Println("\n=== Global Config ===")
	config.Set("global.key", "global value")
	fmt.Printf("Global: %s\n", config.GetString("global.key"))

	fmt.Println("\nExamples completed!")
}
