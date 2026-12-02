package api

import (
	"context"
	"errors"
	"fmt"
	"gophemart/internal/service"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/rs/zerolog"
	"resty.dev/v3"
)

type AccrualClient struct {
	client *resty.Client
	logger *zerolog.Logger
}

func NewAccrualClient(client *resty.Client, logger *zerolog.Logger) *AccrualClient {
	client.SetRetryCount(3)
	client.AddRetryConditions(func(_ *resty.Response, err error) bool {
		var netErr net.Error

		return errors.As(err, &netErr)
	})

	tries := []time.Duration{
		time.Second,
		time.Second,
		time.Second,
	}
	client.SetRetryDelayStrategy(func(r *resty.Response, err error) (time.Duration, error) {
		return tries[r.Request.Attempt-1], err
	})

	return &AccrualClient{
		client: client,
		logger: logger,
	}
}

func (apiClient *AccrualClient) GetStatus(ctx context.Context, orderNumber string) (*service.AccrualStatusResponse, error) {
	statusResponse := &service.AccrualStatusResponse{}

	response, err := apiClient.
		client.
		R().
		SetResult(statusResponse).
		Get(fmt.Sprintf("/api/orders/%s", orderNumber))

	if err != nil {
		return nil, err
	}

	if response.StatusCode() == http.StatusTooManyRequests {
		retryAfter, err := strconv.ParseInt(response.Header().Get("Retry-After"), 10, 32)
		if err != nil {
			retryAfter = 1
		}

		return nil, &service.ErrRetryAfter{
			RetryAfter: time.Duration(retryAfter) * time.Second,
		}
	}

	if response.StatusCode() == http.StatusOK {
		return statusResponse, nil
	}

	return nil, errors.New(fmt.Sprint("unexpected status code: ", response.StatusCode()))
}
