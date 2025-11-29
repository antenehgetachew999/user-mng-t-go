        package infrastructure

        import (
	"go.uber.org/zap"
)

func NewLogger(cfg *AppConfig) *zap.Logger {
	// could customize based on cfg.App.Env
	if cfg.App.Env == "development" {
		logger, _ := zap.NewDevelopment()
		return logger
	}
	logger, _ := zap.NewProduction()
	return logger
}
