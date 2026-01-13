package config

import (
	"flag"
	"strings"
)

// BindFlags binds command-line flags to configuration
func (c *Config) BindFlags(flagSet *flag.FlagSet) {
	flagSet.VisitAll(func(f *flag.Flag) {
		key := strings.ReplaceAll(f.Name, "-", ".")
		c.Set(key, f.Value.String())
	})
}

// BindFlag binds a specific flag to a config key
func (c *Config) BindFlag(configKey string, flagName string, flagSet *flag.FlagSet) {
	f := flagSet.Lookup(flagName)
	if f != nil {
		c.Set(configKey, f.Value.String())
	}
}

// DefineFlags creates flags from config defaults
func (c *Config) DefineFlags(flagSet *flag.FlagSet) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	for key, value := range c.values {
		flagName := strings.ReplaceAll(key, ".", "-")

		switch v := value.(type) {
		case string:
			flagSet.String(flagName, v, "")
		case int:
			flagSet.Int(flagName, v, "")
		case bool:
			flagSet.Bool(flagName, v, "")
		case float64:
			flagSet.Float64(flagName, v, "")
		}
	}
}

// ParseFlags parses command-line flags and binds them
func (c *Config) ParseFlags(args []string) error {
	flagSet := flag.NewFlagSet("config", flag.ContinueOnError)
	c.DefineFlags(flagSet)

	err := flagSet.Parse(args)
	if err != nil {
		return err
	}

	c.BindFlags(flagSet)
	return nil
}
