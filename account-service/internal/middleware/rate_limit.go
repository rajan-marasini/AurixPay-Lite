package middleware

import (
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func RateLimit(rdb *redis.Client, scope string, maxRequests int64, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		if rdb == nil {
			c.Next()
			return
		}

		ctx := c.Request.Context()
		key := fmt.Sprintf("ratelimit:%s:%s", scope, c.ClientIP())

		count, err := rdb.Incr(ctx, key).Result()
		if err != nil {
			slog.Warn("rate limiter redis error, allowing request", "error", err)
			c.Next()
			return
		}

		if count == 1 {
			_ = rdb.Expire(ctx, key, window).Err()
		} else if ttl, err := rdb.TTL(ctx, key).Result(); err == nil && ttl < 0 {
			_ = rdb.Expire(ctx, key, window).Err()
		}

		if count > maxRequests {
			c.Header("Retry-After", strconv.Itoa(int(window.Seconds())))
			AbortWithHTTPError(c, http.StatusTooManyRequests, "too many requests, please try again later", nil)
			return
		}

		c.Next()
	}
}
