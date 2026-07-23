package http

import (
	"bytes"
	"io"
	"time"

	"github.com/mohammadkze/gin-boilerplate/internal/domain"
	"github.com/gin-gonic/gin"
)

type AuditMiddleware struct {
	auditUC domain.AuditLogUseCase
}

func NewAuditMiddleware(auditUC domain.AuditLogUseCase) *AuditMiddleware {
	return &AuditMiddleware{auditUC: auditUC}
}

func (m *AuditMiddleware) Log() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		var bodyBytes []byte
		if c.Request.Body != nil {
			bodyBytes, _ = io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		}

		c.Next()

		latency := time.Since(start)
		statusCode := c.Writer.Status()
		userID, _ := c.Get("userID")
		userIDInt, _ := userID.(int64)

		action := m.mapMethodToAction(c.Request.Method)
		resource := m.extractResource(c.FullPath())

		details := m.buildDetails(c, statusCode, latency, bodyBytes)

		_ = m.auditUC.Log(
			userIDInt,
			action,
			resource,
			0,
			details,
			c.ClientIP(),
			c.Request.UserAgent(),
		)
	}
}

func (m *AuditMiddleware) mapMethodToAction(method string) domain.AuditAction {
	switch method {
	case "GET":
		return domain.AuditActionRead
	case "POST":
		return domain.AuditActionCreate
	case "PUT", "PATCH":
		return domain.AuditActionUpdate
	case "DELETE":
		return domain.AuditActionDelete
	default:
		return domain.AuditActionRead
	}
}

func (m *AuditMiddleware) extractResource(path string) string {
	if path == "" {
		return "unknown"
	}
	return path
}

func (m *AuditMiddleware) buildDetails(c *gin.Context, statusCode int, latency time.Duration, body []byte) string {
	details := "status=" + itoa(statusCode) + " latency=" + latency.String()

	if len(body) > 0 && len(body) < 1024 {
		details += " body_size=" + itoa(len(body))
	}

	return details
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}

	buf := [20]byte{}
	i := len(buf)
	neg := false
	if n < 0 {
		neg = true
		n = -n
	}

	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}

	if neg {
		i--
		buf[i] = '-'
	}

	return string(buf[i:])
}
