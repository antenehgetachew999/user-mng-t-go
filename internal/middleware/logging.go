package middleware

import (
"time"

"github.com/gin-gonic/gin"
"go.uber.org/zap"
)

func RequestLogger(logger *zap.Logger) gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        c.Next()
        logger.Sugar().Infof("%s %s %d %s",
        c.Request.Method,
        c.Request.URL.Path,
        c.Writer.Status(),
        time.Since(start))
    }
}
