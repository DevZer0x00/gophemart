package service

//go:generate mockgen -source=accrual.go -destination=../mocks/service/mock_accrual.go -package=service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"gophemart/internal/model"
	"runtime"
	"slices"
	"sync"
	"time"

	"github.com/rs/zerolog"
)

type OrderAccrualStatus string

func (s OrderAccrualStatus) String() string {
	return string(s)
}

const (
	AccrualStatusRegistered OrderAccrualStatus = "REGISTERED"
	AccrualStatusInvalid    OrderAccrualStatus = "INVALID"
	AccrualStatusProcessing OrderAccrualStatus = "PROCESSING"
	AccrualStatusProcessed  OrderAccrualStatus = "PROCESSED"
)

type ErrRetryAfter struct {
	Err        error
	RetryAfter time.Duration
}

func (e *ErrRetryAfter) Error() string {
	return fmt.Sprintf("retry after %d: %v", e.RetryAfter, e.Err)
}

type AccrualStatusResponse struct {
	Order  string             `json:"order"`
	Status OrderAccrualStatus `json:"status"`
	Amount float64            `json:"accrual"`
}

type AccrualAPIClient interface {
	GetStatus(ctx context.Context, orderNumber string) (*AccrualStatusResponse, error)
}

type workerResult struct {
	Order string
	Err   error
}

type AccrualService struct {
	db             *sql.DB
	apiClient      AccrualAPIClient
	orderService   *UserOrderService
	balanceService *UserBalanceService
	logger         *zerolog.Logger
}

func NewAccrualService(
	db *sql.DB,
	apiClient AccrualAPIClient,
	orderService *UserOrderService,
	balanceService *UserBalanceService,
	logger *zerolog.Logger,
) *AccrualService {
	return &AccrualService{
		db:             db,
		apiClient:      apiClient,
		orderService:   orderService,
		balanceService: balanceService,
		logger:         logger,
	}
}

func (s *AccrualService) Run(ctx context.Context, done chan<- struct{}) {
	maxWorkerCount := runtime.NumCPU()

	wg := &sync.WaitGroup{}
	wg.Go(func() {
		ticker := time.NewTicker(time.Microsecond)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}

			ticker.Stop()

			orderNumbers, err := s.orderService.GetOrderNumbersForAccrual(ctx)
			if err != nil {
				if !errors.Is(err, context.Canceled) {
					s.logger.Error().Err(err).Msg("Failed to get order numbers")
				}
			}

			if len(orderNumbers) == 0 {
				ticker.Reset(time.Second)
				continue
			}

			workerCount := min(maxWorkerCount, len(orderNumbers))

			for batch := range slices.Chunk(orderNumbers, workerCount) {
				workerCtx, cancelFunc := context.WithTimeout(context.Background(), 5*time.Second)

				toProcessChan := make(chan string, len(batch))
				resultChan := make(chan *workerResult, len(batch))

				workersGroup := &sync.WaitGroup{}
				for _, orderNumber := range batch {
					workersGroup.Go(func() {
						s.worker(workerCtx, toProcessChan, resultChan)
					})

					toProcessChan <- orderNumber
				}
				workersGroup.Wait()
				close(toProcessChan)
				close(resultChan)

				maxWait := time.Second

				for result := range resultChan {
					var retryErr *ErrRetryAfter

					err = result.Err
					if errors.As(err, &retryErr) {
						if maxWait < retryErr.RetryAfter {
							maxWait = retryErr.RetryAfter
						}
					} else if err != nil {
						s.logger.Error().Err(err).Msgf("Failed to process order %s", result.Order)
					}
				}

				ticker.Reset(maxWait)
				cancelFunc()
			}
		}
	})

	wg.Wait()
	done <- struct{}{}
}

func (s *AccrualService) worker(ctx context.Context, orderChan <-chan string, resultChan chan<- *workerResult) {
	for {
		select {
		case <-ctx.Done():
			resultChan <- &workerResult{Err: ctx.Err()}
			return
		case orderNumber := <-orderChan:
			result := &workerResult{Order: orderNumber}

			status, err := s.apiClient.GetStatus(ctx, orderNumber)
			if err != nil {
				result.Err = err
				resultChan <- result
				return
			}

			tx, err := s.db.BeginTx(ctx, nil)
			if err != nil {
				result.Err = err
				resultChan <- result
				return
			}

			err = s.processAPIClientStatus(ctx, tx, status)
			if err != nil {
				err2 := tx.Rollback()
				if err2 != nil {
					result.Err = fmt.Errorf("process api client status error: %w %w", err, err2)
					resultChan <- result
					return
				}

				result.Err = fmt.Errorf("process api client status error: %w", err)
				resultChan <- result
				return
			}

			err = tx.Commit()
			if err != nil {
				result.Err = err
				resultChan <- result
				return
			}

			resultChan <- result
			return
		}
	}
}

func (s *AccrualService) processAPIClientStatus(ctx context.Context, tx *sql.Tx, status *AccrualStatusResponse) error {
	switch status.Status {
	case AccrualStatusRegistered:
		fallthrough
	case AccrualStatusProcessing:
		_, err := s.orderService.UpdateOrderAccrualStatus(ctx, tx, status.Order, model.StatusProcessing, 0)
		return err
	case AccrualStatusInvalid:
		_, err := s.orderService.UpdateOrderAccrualStatus(ctx, tx, status.Order, model.StatusInvalid, 0)
		return err
	case AccrualStatusProcessed:
		order, err := s.orderService.UpdateOrderAccrualStatus(ctx, tx, status.Order, model.StatusProcessed, status.Amount)
		if err != nil {
			return err
		}

		return s.balanceService.IncreaseBalanceTx(ctx, tx, order.UserID, status.Amount)
	default:
		return fmt.Errorf("unknown status %s", status.Status)
	}
}
