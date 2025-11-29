package infrastructure

type AppConfig struct {
    Server struct {
        Port                   string `mapstructure:"port"`
        ShutdownTimeoutSeconds int    `mapstructure:"shutdown_timeout_seconds"`
    } `mapstructure:"server"`
    Database struct {
        Host     string `mapstructure:"host"`
        User     string `mapstructure:"user"`
        Password string `mapstructure:"password"`
        Name     string `mapstructure:"name"`
        Port     int    `mapstructure:"port"`
        SSLMode  string `mapstructure:"sslmode"`
    } `mapstructure:"database"`
    App struct {
        Env string `mapstructure:"env"`
    } `mapstructure:"app"`
}
