package config

import "github.com/spf13/viper"

type Config struct {
	App AppConfig
}

type AppConfig struct {
	Name string
	Env  string
	Port string
}

func Load() (*Config, error) {
	v := viper.New()

	v.SetConfigName("app")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath("./config")

	v.AutomaticEnv()

	// default value
	v.SetDefault("app.port", "8088")
	v.SetDefault("app.env", "local")

	if err := v.ReadInConfig(); err != nil {
		// config file optional
	}

	cfg := new(Config)
	if err := v.Unmarshal(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}
