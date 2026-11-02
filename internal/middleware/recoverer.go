package middleware

import (
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/eolissai/gollias/internal/httpx"
)

func Recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			recovered := recover()
			if recovered == nil {
				return
			}
			if recovered == http.ErrAbortHandler {
				panic(recovered)
			}

			slog.Error("request panicked",
				"error", recovered,
				"stack", string(debug.Stack()),
				"request_id", RequestIDFromContext(r.Context()),
			)
			httpx.SendError(w, http.StatusInternalServerError, httpx.INTERNAL_ERROR, nil)
		}()

		next.ServeHTTP(w, r)
	})
}
