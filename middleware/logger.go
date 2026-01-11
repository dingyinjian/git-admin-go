package middleware

import (
	"admin-go-api/pkg/log"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"time"
)

func Logger() gin.HandlerFunc {
	logger := log.Log()
	return func(c *gin.Context) {
		startTime := time.Now()
		c.Next()
		endTime := time.Now()
		body, _ := c.GetRawData()

		// 过滤敏感 header
		safeHeader := make(map[string][]string)
		for k, v := range c.Request.Header {
			if k != "Authorization" && k != "Cookie" {
				safeHeader[k] = v
			}
		}

		latencyTime := endTime.Sub(startTime) / time.Millisecond //耗时（毫秒）
		reqMethod := c.Request.Method
		reqUri := c.Request.RequestURI
		proto := c.Request.Proto
		statusCode := c.Writer.Status()
		clientIP := c.ClientIP()
		err := c.Err()
		logger.WithFields(logrus.Fields{
			"status_code":  statusCode,
			"latency_time": latencyTime,
			"client_ip":    clientIP,
			"req_method":   reqMethod,
			"req_uri":      reqUri,
			"header":       safeHeader,
			"body":         string(body),
			"proto":        proto,
			"err":          err,
		}).Info()
	}

}
