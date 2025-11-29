package middleware

import (
"net/http"

"github.com/gin-gonic/gin"
)

// Recovery and JSON error middleware
func ErrorHandler() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Next()
        if len(c.Errors) > 0 {
            // take the first error
            err := c.Errors[0].Err
            c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        }
    }
}
