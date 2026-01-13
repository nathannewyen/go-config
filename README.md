# go-config

A flexible configuration management library for Go with support for multiple sources.

## Features

- Thread-safe configuration access
- Multiple file formats (JSON, YAML)
- Environment variable binding
- Command-line flag binding
- Profile-based configuration (dev/staging/prod)
- Configuration validation
- Hot reload / file watching
- Struct unmarshaling
- Secret management
- Sub-configuration support

## Installation

```bash
go get github.com/nathannewyen/go-config
```

## Usage

### Basic Usage

```go
import "github.com/nathannewyen/go-config/config"

cfg := config.New()

// Set values
cfg.Set("app.name", "MyApp")
cfg.Set("server.port", 8080)

// Get values
name := cfg.GetString("app.name")
port := cfg.GetInt("server.port")

// With defaults
timeout := cfg.GetDurationDefault("timeout", 30*time.Second)
```

### Loading Files

```go
// JSON
cfg.LoadJSON("config.json")

// YAML
cfg.LoadYAML("config.yaml")

// Environment
cfg.LoadEnv()
cfg.LoadEnvWithPrefix("MYAPP")
```

### Profiles

```go
// Load based on APP_ENV
cfg, _ := config.LoadFromEnvProfile("./config")

// Or specify profile
cfg, _ := config.LoadProfile("production", "./config")
```

### Validation

```go
validator := config.NewValidator()
validator.AddRule("database.host", config.Required())
validator.AddRule("log.level", config.OneOf("debug", "info", "warn", "error"))

errors := validator.Validate(cfg)
```

### Struct Unmarshaling

```go
type AppConfig struct {
    Name  string `config:"app.name"`
    Port  int    `config:"server.port"`
    Debug bool   `config:"debug"`
}

var appCfg AppConfig
cfg.Unmarshal(&appCfg)
```

### File Watching

```go
watcher := cfg.WatchFile("config.json", 5*time.Second)
defer watcher.Stop()
```

### Global Config

```go
config.Set("key", "value")
value := config.GetString("key")
```

### Sub-Configuration

```go
dbConfig := cfg.Sub("database")
host := dbConfig.GetString("host")
```

## License

MIT
