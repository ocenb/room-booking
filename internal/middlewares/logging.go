package middlewares

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/avito-internships/test-backend-1-ocenb/internal/logger"
	"github.com/go-chi/chi/v5/middleware"
)

func LoggingMiddleware(log *slog.Logger, h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		reqID := middleware.GetReqID(r.Context())

		ctxLog := log.With(
			slog.String("req_id", reqID),
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.String("query", r.URL.RawQuery),
		)

		ctx := logger.IntoContext(r.Context(), ctxLog)
		r = r.WithContext(ctx)

		reqLog := ctxLog.With(
			slog.String("user_agent", r.UserAgent()),
		)

		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

		reqLog.Debug("Request")

		h.ServeHTTP(ww, r)

		reqLog.Info("Response", slog.Int("status", ww.Status()), slog.Duration("duration", time.Since(start)))
	})
}
