package deribit

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"derebit-index-tracker/internal/config"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func New(cfg config.DeribitConfig) *Client {
	return &Client{
		baseURL: strings.TrimRight(cfg.BaseURL, "/"),
		httpClient: &http.Client{
			Timeout: cfg.RequestTimeout,
		},
	}
}

type indexPriceResponse struct {
	Result struct {
		IndexPrice float64 `json:"index_price"`
	} `json:"result"`
	Error *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func (c *Client) GetIndexPrice(ctx context.Context, ticker string) (float64, error) {
	endpoint, err := url.Parse(c.baseURL + "/api/v2/public/get_index_price")
	if err != nil {
		return 0, fmt.Errorf("parse deribit url: %w", err)
	}

	query := endpoint.Query()
	query.Set("index_name", strings.ToLower(ticker))
	endpoint.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return 0, fmt.Errorf("create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("execute request to deribit: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("unexpected status code from deribit: %d", resp.StatusCode)
	}

	var payload indexPriceResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return 0, fmt.Errorf("decode deribit response: %w", err)
	}

	if payload.Error != nil {
		return 0, fmt.Errorf("deribit api error (%d): %s", payload.Error.Code, payload.Error.Message)
	}

	return payload.Result.IndexPrice, nil
}
