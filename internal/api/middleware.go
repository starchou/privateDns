// Package api HTTP Admin API 中间件
package api

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

// Logger 请求日志中间件
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		log.Printf("http %s %s %d %dms",
			c.Request.Method, c.Request.URL.Path,
			c.Writer.Status(), time.Since(start).Milliseconds(),
		)
	}
}

// Recovery panic recover 中间件
func Recovery() gin.HandlerFunc {
	return gin.Recovery()
}
