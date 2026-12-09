package middleware

import (
	"bytes"
	"compress/gzip"
	"gophemart/internal/http/handler"
	"io"
	"net/http"

	"github.com/rs/zerolog"
)

// GzipEncodedMiddleware мидлвор для ungzip сжатых запросов
func GzipEncodedMiddleware(logger *zerolog.Logger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Content-Encoding") == "gzip" {
				gzipReader, err := gzip.NewReader(r.Body)
				if err != nil {
					handler.InternalError(w, logger, "error creating gzip reader", err)
					return
				}

				defer gzipReader.Close()

				bodyBuffer := new(bytes.Buffer)

				_, err = io.Copy(bodyBuffer, gzipReader)
				if err != nil {
					handler.InternalError(w, logger, "error reading body", err)
					return
				}

				r.Body = io.NopCloser(bodyBuffer)
			}

			next.ServeHTTP(w, r)
		})
	}
}
