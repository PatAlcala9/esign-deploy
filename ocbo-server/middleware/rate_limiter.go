package middleware

import (
	"net/http"
	"ocbo-server/configs"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)



func RateLimiter() gin.HandlerFunc {
  limiter := rate.NewLimiter(configs.Limit, configs.Limit * configs.Burst)
  
  return func(c *gin.Context) {
    if !limiter.Allow() {
  		c.JSON(http.StatusTooManyRequests, gin.H{"error": "Too many requests"})
  		c.Abort()
  		return
    }
    c.Next()
  }
}
