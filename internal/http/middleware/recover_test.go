package middleware

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
)

func TestRecoverMiddleware(t *testing.T) {
	buffer := bytes.NewBuffer(nil)
	logger := zerolog.New(buffer)

	middleware := RecoverMiddleware(&logger)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var z *int

		fmt.Println(*z)
	}))

	request := httptest.NewRequest(http.MethodGet, "/panic", nil)
	w := httptest.NewRecorder()
	middleware.ServeHTTP(w, request)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
