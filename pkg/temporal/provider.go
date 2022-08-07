package temporal

import (
	"go.temporal.io/sdk/client"
	"go.uber.org/config"
)

// ProvideConfig populates the internal Config.
func ProvideConfig(cfg *config.YAML) (Config, error) {
	var c Config
	err := cfg.Get("temporal").Populate(&c)
	return c, err
}

// ProvideClient sets up a new temporal client.
func ProvideClient(cfg Config) (client.Client, error) {
	return client.Dial(client.Options{
		HostPort: cfg.DSN,
	})
}
