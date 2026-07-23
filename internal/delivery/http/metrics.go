package http

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type Metrics struct {
	mu              sync.RWMutex
	requestCount    map[string]int64
	requestDuration map[string][]float64
	errorCount      map[string]int64
	activeRequests  int64
	startTime       time.Time
}

var (
	globalMetrics *Metrics
	once          sync.Once
)

func GetMetrics() *Metrics {
	once.Do(func() {
		globalMetrics = &Metrics{
			requestCount:    make(map[string]int64),
			requestDuration: make(map[string][]float64),
			errorCount:      make(map[string]int64),
			startTime:       time.Now(),
		}
	})
	return globalMetrics
}

func (m *Metrics) RecordRequest(method, path string, status int, duration float64) {
	m.mu.Lock()
	defer m.mu.Unlock()

	key := method + " " + path
	m.requestCount[key]++
	m.requestDuration[key] = append(m.requestDuration[key], duration)

	if status >= 400 {
		m.errorCount[key]++
	}
}

func (m *Metrics) IncActiveRequests() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.activeRequests++
}

func (m *Metrics) DecActiveRequests() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.activeRequests--
}

func (m *Metrics) GetPrometheusFormat() string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result string
	result += "# HELP http_requests_total Total number of HTTP requests\n"
	result += "# TYPE http_requests_total counter\n"
	for key, count := range m.requestCount {
		result += `http_requests_total{method_path="` + key + `"}` + " " + metricsItoa(count) + "\n"
	}

	result += "# HELP http_request_duration_seconds HTTP request duration\n"
	result += "# TYPE http_request_duration_seconds summary\n"
	for key, durations := range m.requestDuration {
		if len(durations) > 0 {
			avg := average(durations)
			result += `http_request_duration_seconds{method_path="` + key + `"}` + " " + metricsFtoa(avg) + "\n"
		}
	}

	result += "# HELP http_errors_total Total number of HTTP errors\n"
	result += "# TYPE http_errors_total counter\n"
	for key, count := range m.errorCount {
		result += `http_errors_total{method_path="` + key + `"}` + " " + metricsItoa(count) + "\n"
	}

	result += "# HELP http_active_requests Currently active requests\n"
	result += "# TYPE http_active_requests gauge\n"
	result += "http_active_requests " + metricsItoa(m.activeRequests) + "\n"

	result += "# HELP process_uptime_seconds Process uptime in seconds\n"
	result += "# TYPE process_uptime_seconds gauge\n"
	result += "process_uptime_seconds " + metricsFtoa(time.Since(m.startTime).Seconds()) + "\n"

	return result
}

func MetricsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		metrics := GetMetrics()
		metrics.IncActiveRequests()
		defer metrics.DecActiveRequests()

		start := time.Now()
		c.Next()
		duration := time.Since(start).Seconds()

		metrics.RecordRequest(c.Request.Method, c.FullPath(), c.Writer.Status(), duration)
	}
}

func PrometheusHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		metrics := GetMetrics()
		c.Header("Content-Type", "text/plain; version=0.0.4")
		c.String(http.StatusOK, metrics.GetPrometheusFormat())
	}
}

func metricsItoa(n int64) string {
	if n == 0 {
		return "0"
	}
	result := ""
	for n > 0 {
		result = string(rune('0'+n%10)) + result
		n /= 10
	}
	return result
}

func metricsFtoa(f float64) string {
	return metricsItoa(int64(f*1000)) + "e+03"
}

func average(nums []float64) float64 {
	if len(nums) == 0 {
		return 0
	}
	sum := 0.0
	for _, n := range nums {
		sum += n
	}
	return sum / float64(len(nums))
}
