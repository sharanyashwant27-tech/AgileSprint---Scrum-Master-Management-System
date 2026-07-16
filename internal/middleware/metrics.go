package middleware

import (
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/gin-gonic/gin"
)

// Lightweight Prometheus-style metrics without external deps.
var (
	httpRequests sync.Map // key "METHOD|path|code" -> *uint64
	up           int64    = 1
)

func MetricsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}
		// Skip high-cardinality / noisy endpoints from labels somewhat
		if strings.HasPrefix(path, "/static") || path == "/metrics" {
			return
		}
		key := c.Request.Method + "|" + path + "|" + strconv.Itoa(c.Writer.Status())
		v, _ := httpRequests.LoadOrStore(key, new(uint64))
		atomic.AddUint64(v.(*uint64), 1)
	}
}

func MetricsHandler(c *gin.Context) {
	var b strings.Builder
	b.WriteString("# HELP agilesprint_up 1 if the API process is running\n")
	b.WriteString("# TYPE agilesprint_up gauge\n")
	b.WriteString("agilesprint_up ")
	b.WriteString(strconv.FormatInt(atomic.LoadInt64(&up), 10))
	b.WriteString("\n")
	b.WriteString("# HELP agilesprint_http_requests_total Total HTTP requests\n")
	b.WriteString("# TYPE agilesprint_http_requests_total counter\n")
	httpRequests.Range(func(k, v any) bool {
		parts := strings.SplitN(k.(string), "|", 3)
		if len(parts) != 3 {
			return true
		}
		b.WriteString("agilesprint_http_requests_total{method=\"")
		b.WriteString(parts[0])
		b.WriteString("\",path=\"")
		b.WriteString(escapeLabel(parts[1]))
		b.WriteString("\",code=\"")
		b.WriteString(parts[2])
		b.WriteString("\"} ")
		b.WriteString(strconv.FormatUint(atomic.LoadUint64(v.(*uint64)), 10))
		b.WriteString("\n")
		return true
	})
	c.Data(http.StatusOK, "text/plain; version=0.0.4; charset=utf-8", []byte(b.String()))
}

func escapeLabel(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	s = strings.ReplaceAll(s, "\n", "")
	return s
}
