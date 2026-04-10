package common

import (
    "github.com/gin-gonic/gin"
)

// Standard success response
func Success(c *gin.Context, status int, data interface{}) {
    c.JSON(status, gin.H{
        "success": true,
        "code":    status,
        "data":    data,
    })
}

// Standard error response
func Error(c *gin.Context, status int, key string, message string) {
    c.JSON(status, gin.H{
        "success": false,
        "code":    status,
        "error": gin.H{
            "key":     key,     // e.g. "NOT_FOUND", "UNAUTHORIZED"
            "message": message, // human-readable
        },
    })
}
func ValidationError(c *gin.Context, status int, key string, messages []string) {
    c.JSON(status, gin.H{
        "success": false,
        "code":    status,
        "error": gin.H{
            "key":      key,
            "messages": messages,
        },
    })
}

