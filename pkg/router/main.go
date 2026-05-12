package router

import (
	ginslog "github.com/gin-contrib/slog"
	"github.com/gin-gonic/gin"
	"log/slog"
)

func New() *gin.Engine {
	r := gin.New()

	r.Use(ginslog.SetLogger(
		ginslog.WithLogger(func(c *gin.Context, l *slog.Logger) *slog.Logger {
			return slog.Default().With(
				slog.String("trace_id", c.GetString("trace_id")), // если используете tracing
				slog.String("method", c.Request.Method),
				slog.String("path", c.Request.URL.Path),
			)
		}),

		ginslog.WithDefaultLevel(slog.LevelInfo),
		ginslog.WithClientErrorLevel(slog.LevelWarn),  // 4xx
		ginslog.WithServerErrorLevel(slog.LevelError), // 5xx

		// ginslog.WithSkipPath([]string{"/health", "/metrics"}),

		ginslog.WithMessage("HTTP request"),

		ginslog.WithContext(func(c *gin.Context, rec *slog.Record) *slog.Record {
			rec.Add("user_agent", c.Request.UserAgent())
			rec.Add("remote_addr", c.Request.RemoteAddr)
			return rec
		}),
	))

	return r
}
