package main

import (
    "context"
    "fmt"
    "go-clean-template-full/internal/config"
    "go-clean-template-full/internal/infrastructure"
    "go-clean-template-full/internal/router"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"
)

func main() {
    // load config
    cfg := config.Load()

    // init logger
    logger := infrastructure.NewLogger(cfg)
    defer func() {
        _ = logger.Sync()
    }()

    // init db
    db := infrastructure.NewDatabase(cfg, logger)
    sqlDB, _ := db.DB()
    defer sqlDB.Close()

    // setup router
    r := router.SetupRouter(cfg, logger, db)

    srv := &http.Server{
        Addr:    fmt.Sprintf(":%s", cfg.Server.Port),
        Handler: r,
    }

    // start server
    go func() {
        logger.Sugar().Infof("starting server on %s (env=%s)", cfg.Server.Port, cfg.App.Env)
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            logger.Sugar().Fatalf("listen: %s", err)
        }
    }()

    // graceful shutdown
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit
    logger.Sugar().Info("shutdown signal received") 

    ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.Server.ShutdownTimeoutSeconds)*time.Second)
    defer cancel()
    if err := srv.Shutdown(ctx); err != nil {
        logger.Sugar().Fatalf("Server forced to shutdown: %v", err)
    }

    logger.Sugar().Info("server exiting") 
}
