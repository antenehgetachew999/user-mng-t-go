        package infrastructure

        import (
	"fmt"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func NewDatabase(cfg *AppConfig, zapLogger *zap.Logger) *gorm.DB {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=%s",
		cfg.Database.Host,
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Name,
		cfg.Database.Port,
		cfg.Database.SSLMode,
	)

	gCfg := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	}

	db, err := gorm.Open(postgres.Open(dsn), gCfg)
	if err != nil {
		zapLogger.Sugar().Fatalf("failed to connect database: %v", err)
	}

	// AutoMigrate minimal tables for demo
	db.AutoMigrate(&struct {
		ID uint `gorm:"primaryKey"`
	}{})

	return db
}
