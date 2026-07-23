package http

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func RequestIDWithCorrelation() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-Id")
		if requestID == "" {
			requestID = generateUniqueID()
		}
		c.Set("request_id", requestID)
		c.Writer.Header().Set("X-Request-Id", requestID)

		correlationID := c.GetHeader("X-Correlation-Id")
		if correlationID == "" {
			correlationID = requestID
		}
		c.Set("correlation_id", correlationID)
		c.Writer.Header().Set("X-Correlation-Id", correlationID)

		c.Next()
	}
}

func generateUniqueID() string {
	return strconv.FormatInt(time.Now().UnixNano(), 36)
}
