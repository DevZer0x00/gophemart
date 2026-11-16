package middleware

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
)

func TestGzipEncodedMiddleware(t *testing.T) {
	logger := zerolog.New(io.Discard)

	middleware := GzipEncodedMiddleware(&logger)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		assert.Equal(t, "Hello World", string(body))
	}))

	buff := bytes.NewBuffer([]byte{})
	gzipWriter, _ := gzip.NewWriterLevel(buff, gzip.BestCompression)
	_, _ = gzipWriter.Write([]byte("Hello World"))
	_ = gzipWriter.Close()

	request := httptest.NewRequest(http.MethodGet, "/gzipped", buff)
	request.Header.Set("Content-Encoding", "gzip")

	w := httptest.NewRecorder()

	middleware.ServeHTTP(w, request)
}
