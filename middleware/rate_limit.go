package middleware

import (
	"net/http"
	"strconv"
	"time"

	"job-portal/config"
	"job-portal/utils"

	"github.com/gin-gonic/gin"
)

func RateLimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		redisClient := utils.GetRedis()
		ctx := utils.GetContext()

		key := "rate_limit:apply:" + ip
		current, err := redisClient.Get(ctx, key).Result()

		var count int
		if err != nil {
			count = 0
		} else {
			count, _ = strconv.Atoi(current)
		}

		if count >= config.GlobalConfig.App.RateLimitPerMinute {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "Rate limit exceeded. Please try again later.",
			})
			c.Abort()
			return
		}

		if count == 0 {
			redisClient.Set(ctx, key, 1, time.Minute)
		} else {
			redisClient.Incr(ctx, key)
		}

		c.Next()
	}
}
