        package config

        import (
	"github.com/spf13/viper"
	"go-clean-template-full/internal/infrastructure"
	"log"
	"strings"
	"os"
)

// Load reads config files and environment variables and returns AppConfig
func Load() *infrastructure.AppConfig {
	v := viper.New()

	// support ENV override: e.g. APP__DATABASE__HOST for nested
	v.SetEnvPrefix("APP")
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "__"))

	// config paths
	v.SetConfigName("config")
	v.AddConfigPath("./config")
	v.SetConfigType("yaml")

	// read base config
	if err := v.ReadInConfig(); err != nil {
		log.Fatalf("Error reading config file: %s", err)
	}

	// if dev file exists and ENV=development, merge it
	env := os.Getenv("APP_ENV")
	if env == "development" || v.GetString("app.env") == "development" {
		v.SetConfigName("config.dev")
		_ = v.MergeInConfig()
	}

	var cfg infrastructure.AppConfig
	if err := v.Unmarshal(&cfg); err != nil {
		log.Fatalf("Unable to decode config into struct: %v", err)
	}

	return &cfg
}
