package middleware

import (
	"bytes"
	"io"
	"net/http"

	"github.com/yukkat/go-metrics-api/internal/helpers"
)

type hashResponseWriter struct {
	http.ResponseWriter
	status int
	body   bytes.Buffer
}

func (w *hashResponseWriter) WriteHeader(status int) {
	if w.status != 0 {
		return
	}

	w.status = status
}

func (w *hashResponseWriter) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}

	return w.body.Write(p)
}

func (w *hashResponseWriter) finish(key string) {
	status := w.status
	if status == 0 {
		status = http.StatusOK
	}

	w.Header().Set(helpers.HashSHA256Header, helpers.HashSHA256(w.body.Bytes(), key))
	w.ResponseWriter.WriteHeader(status)

	if w.body.Len() > 0 {
		_, _ = w.ResponseWriter.Write(w.body.Bytes())
	}
}

func writeBadRequest(w http.ResponseWriter, key string) {
	w.Header().Set(helpers.HashSHA256Header, helpers.HashSHA256(nil, key))
	w.WriteHeader(http.StatusBadRequest)
}

func HashMiddleware(key string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if key == "" {
			return next
		}

		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hash := r.Header.Get(helpers.HashSHA256Header)
			if hash != "" {
				body, err := io.ReadAll(r.Body)
				if err != nil {
					writeBadRequest(w, key)
					return
				}
				_ = r.Body.Close()
				r.Body = io.NopCloser(bytes.NewReader(body))

				if !helpers.ValidHashSHA256(body, key, hash) {
					writeBadRequest(w, key)
					return
				}
			}

			rw := &hashResponseWriter{ResponseWriter: w}
			defer rw.finish(key)
			next.ServeHTTP(rw, r)
		})
	}
}
