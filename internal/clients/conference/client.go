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

		link, err := c.doRequest(ctx, reqBody)
		if err == nil {
			return link, nil
		}
		lastErr = err
	}

	return "", fmt.Errorf("conference client: all %d attempts failed: %w", c.retry.MaxRetries+1, lastErr)
}

func (c *Client) calcBackoff(attempt int) time.Duration {
	delay := c.retry.BaseDelay
	for range attempt - 1 {
		delay *= 2
	}
	if delay > c.retry.MaxDelay {
		delay = c.retry.MaxDelay
	}

	jitter := time.Duration(float64(delay) * (0.75 + rand.Float64()*0.5))
	return jitter
}

func (c *Client) doRequest(ctx context.Context, body []byte) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/link", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("http request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var result createLinkResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}

	if result.Link == "" {

		return "", errors.New("empty link in response")
	}

	return result.Link, nil
}
