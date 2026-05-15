package conference

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type createLinkRequest struct {
	BookingID string `json:"booking_id"`
}

type createLinkResponse struct {
	Link string `json:"link"`
}

type RetryConfig struct {
	MaxRetries int
	BaseDelay  time.Duration
	MaxDelay   time.Duration
	Timeout    time.Duration
}

func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxRetries: 3,
		BaseDelay:  100 * time.Millisecond,
		MaxDelay:   1 * time.Second,
		Timeout:    5 * time.Second,
	}
}

type Client struct {
	baseURL    string
	httpClient *http.Client
	retry      RetryConfig
}

func NewClient(baseURL string, retry RetryConfig) *Client {
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: retry.Timeout,
		},
		retry: retry,
	}
}

func (c *Client) CreateLink(ctx context.Context, bookingID uuid.UUID) (string, error) {
	reqBody, err := json.Marshal(createLinkRequest{BookingID: bookingID.String()})
	if err != nil {
		return "", fmt.Errorf("conference client: marshal request: %w", err)
	}

	var lastErr error
	for attempt := range c.retry.MaxRetries + 1 {
		if attempt > 0 {
			delay := c.calcBackoff(attempt)
			select {
			case <-ctx.Done():
				return "", fmt.Errorf("conference client: context cancelled during retry: %w", ctx.Err())
			case <-time.After(delay):
			}
		}

		link, retryable, err := c.doRequest(ctx, reqBody)
		if err == nil {
			return link, nil
		}
		if !retryable {
			return "", fmt.Errorf("conference client: non-retryable error: %w", err)
		}
		lastErr = err
	}

	return "", fmt.Errorf("conference client: all %d attempts failed: %w", c.retry.MaxRetries+1, lastErr)
}

// calcBackoff вычисляет время ожидания перед следующей попыткой (Exponential Backoff + Jitter).
func (c *Client) calcBackoff(attempt int) time.Duration {
	// 1. Exponential Backoff: удваиваем базовую задержку с каждой новой попыткой.
	delay := c.retry.BaseDelay
	for range attempt - 1 {
		delay *= 2
	}

	// Ограничиваем максимальное время ожидания, чтобы не висеть слишком долго.
	if delay > c.retry.MaxDelay {
		delay = c.retry.MaxDelay
	}

	// 2. Jitter: Добавляем случайный разброс (±25%) к вычисленному времени.
	// Это нужно, чтобы множество воркеров, одновременно получивших ошибку,
	// не повторяли запросы синхронно в одну и ту же миллисекунду.
	jitter := time.Duration(float64(delay) * (0.75 + rand.Float64()*0.5))
	return jitter
}

func (c *Client) doRequest(ctx context.Context, body []byte) (string, bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/link", bytes.NewReader(body))
	if err != nil {
		return "", false, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", true, fmt.Errorf("http request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= http.StatusInternalServerError {
		return "", true, fmt.Errorf("retryable status code: %d", resp.StatusCode)
	} else if resp.StatusCode != http.StatusOK {
		return "", false, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var result createLinkResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", false, fmt.Errorf("decode response: %w", err)
	}

	if result.Link == "" {
		return "", false, errors.New("empty link in response")
	}

	return result.Link, false, nil
}
