//go:build integration

package app

import (
	"context"
	"encoding/json"
	"fmt"
	"gophemart/internal/config"
	"gophemart/internal/helper"
	"gophemart/internal/service"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"sync"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"resty.dev/v3"
)

type orderStatusResponse struct {
	Number     string   `json:"number"`
	Status     string   `json:"status"`
	Accrual    *float64 `json:"accrual,omitempty"`
	UploadedAt string   `json:"uploaded_at"`
}

type accrualStatusResponse struct {
	Order   string   `json:"order"`
	Status  string   `json:"status"`
	Accrual *float64 `json:"accrual,omitempty"`
}

type balanceResponse struct {
	Current   float64 `json:"current"`
	Withdrawn float64 `json:"withdrawn"`
}

func TestFlow(t *testing.T) {
	listener, err := net.Listen("tcp", ":0")
	require.NoError(t, err)
	defer listener.Close()

	dsn := os.Getenv("DATABASE_URI")
	if dsn == "" {
		t.Skip("DATABASE_URI environment variable not set")
	}
	_ = helper.OpenAndPrepareDB(t)

	accrualServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		orderNumber := path.Base(r.URL.Path)

		statusResponse := &accrualStatusResponse{
			Order: orderNumber,
		}
		accrual := 100.25

		switch orderNumber {
		case "5498123453":
			statusResponse.Status = service.AccrualStatusProcessing.String()
		case "1043321817":
			statusResponse.Status = service.AccrualStatusInvalid.String()
		case "9600133897":
			statusResponse.Status = service.AccrualStatusProcessed.String()
			statusResponse.Accrual = &accrual
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(statusResponse)
	}))

	//------------------ Start gophemart service -----------------------//
	cfg := &config.Config{
		AccrualSystemAddress: accrualServer.URL,
		JWTSecretKey:         "rgserhwerhwerhweh",
		HashSecretKey:        "rgserhwerhwerhweh",
		Database: &config.DatabaseConfig{
			URI: dsn,
		},
	}

	logger := zerolog.New(os.Stdout)

	ctx, cancel := context.WithCancel(t.Context())

	wg := &sync.WaitGroup{}

	wg.Go(func() {
		err := RunServer(ctx, listener, cfg, &logger)
		require.NoError(t, err)
	})
	//------------------------------------------------------------------//

	port := listener.Addr().(*net.TCPAddr).Port
	serverUrl := fmt.Sprintf("http://localhost:%d", port)

	client := resty.New().SetTimeout(100 * time.Millisecond).SetBaseURL(serverUrl)

	// login non registered
	response, err := client.
		R().
		SetBody(`{"login" : "user", "password": "test"}`).
		Post("/api/user/login")
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, response.StatusCode())

	// invalid authorization upload order
	response, err = client.
		R().
		SetBody(`1234`).
		Post("/api/user/orders")
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, response.StatusCode())

	// register user
	response, err = client.
		R().
		SetBody(`{"login" : "user", "password": "test"}`).
		Post("/api/user/register")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, response.StatusCode())

	bearerToken := response.Header().Get("Authorization")

	client.SetHeader("Authorization", bearerToken)

	// get empty order list
	response, err = client.
		R().
		Get("/api/user/orders")
	require.NoError(t, err)
	assert.Equal(t, http.StatusNoContent, response.StatusCode())

	// upload bad order number
	response, err = client.
		R().
		SetBody(`1234`).
		Post("/api/user/orders")
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnprocessableEntity, response.StatusCode())

	// upload orders number
	response, err = client.
		R().
		SetBody(`5498123453`).
		Post("/api/user/orders")
	require.NoError(t, err)
	assert.Equal(t, http.StatusAccepted, response.StatusCode())

	response, err = client.
		R().
		SetBody(`1043321817`).
		Post("/api/user/orders")
	require.NoError(t, err)
	assert.Equal(t, http.StatusAccepted, response.StatusCode())

	response, err = client.
		R().
		SetBody(`9600133897`).
		Post("/api/user/orders")
	require.NoError(t, err)
	assert.Equal(t, http.StatusAccepted, response.StatusCode())

	time.Sleep(2 * time.Second)

	// get order list
	orders := make([]*orderStatusResponse, 0)
	response, err = client.
		R().
		SetResult(&orders).
		Get("/api/user/orders")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, response.StatusCode())
	assert.Len(t, orders, 3)

	// get user balance
	balance := &balanceResponse{}
	response, err = client.
		R().
		SetResult(&balance).
		Get("/api/user/balance")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, response.StatusCode())
	assert.Equal(t, 100.25, balance.Current)
	assert.Equal(t, 0.0, balance.Withdrawn)

	// withdraw
	response, err = client.
		R().
		SetBody(`{"order" : "0838637940", "sum": 10.12}`).
		Post("/api/user/balance/withdraw")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, response.StatusCode())

	// withdraw same
	response, err = client.
		R().
		SetBody(`{"order" : "0838637940", "sum": 10.12}`).
		Post("/api/user/balance/withdraw")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, response.StatusCode())

	response, err = client.
		R().
		SetBody(`{"order" : "0265423517", "sum": 20.12}`).
		Post("/api/user/balance/withdraw")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, response.StatusCode())

	balance = &balanceResponse{}
	response, err = client.
		R().
		SetResult(&balance).
		Get("/api/user/balance")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, response.StatusCode())
	assert.Equal(t, 70.01, balance.Current)
	assert.Equal(t, 30.24, balance.Withdrawn)

	cancel()
	wg.Wait()
}
