package wolvpay

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const baseURL = "https://wolvpay.com/api/v1"

// Client is the WolvPay API client.
// Create one with New and reuse it across your application.
//
// Example:
//
//	client, err := wolvpay.New("your_api_key")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	invoice, err := client.CreateInvoice(wolvpay.CreateInvoiceParams{
//	    Amount:   50.0,
//	    Currency: "USD",
//	})
type Client struct {
	apiKey     string
	httpClient *http.Client
}

// New creates a new WolvPay client with the given API key.
// The client uses a default HTTP timeout of 30 seconds.
func New(apiKey string) (*Client, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, &WolvPayError{Message: "WolvPay API key cannot be empty"}
	}

	return &Client{
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}, nil
}

// NewWithHTTPClient creates a WolvPay client with a custom http.Client.
// Use this to configure proxies, TLS settings, or custom timeouts.
func NewWithHTTPClient(apiKey string, httpClient *http.Client) (*Client, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, &WolvPayError{Message: "WolvPay API key cannot be empty"}
	}

	return &Client{
		apiKey:     apiKey,
		httpClient: httpClient,
	}, nil
}

// =============================================================================
// Coins
// =============================================================================

// GetCoins retrieves all supported cryptocurrencies and their exchange rates.
func (c *Client) GetCoins() ([]Coin, error) {
	var data []Coin
	if err := c.request("GET", "/coins", nil, nil, &data); err != nil {
		return nil, err
	}

	return data, nil
}

// =============================================================================
// Invoices
// =============================================================================

// CreateInvoice creates a new payment invoice.
//
// Set WhiteLabel to false in params for a hosted invoice (returns a URL).
// Omit Coin to let the customer select the cryptocurrency (status will be AWAITING_SELECTION).
func (c *Client) CreateInvoice(params CreateInvoiceParams) (*Invoice, error) {
	// Default currency
	if params.Currency == "" {
		params.Currency = "USD"
	} else {
		params.Currency = strings.ToUpper(params.Currency)
	}

	if params.Coin != "" {
		params.Coin = strings.ToLower(params.Coin)
	}

	var invoice Invoice
	if err := c.request("POST", "/invoices", params, nil, &invoice); err != nil {
		return nil, err
	}

	return &invoice, nil
}

// GetInvoice retrieves a specific invoice by its ID.
func (c *Client) GetInvoice(invoiceID string) (*Invoice, error) {
	var invoice Invoice
	path := fmt.Sprintf("/invoices/%s", url.PathEscape(invoiceID))

	if err := c.request("GET", path, nil, nil, &invoice); err != nil {
		return nil, err
	}

	return &invoice, nil
}

// UpdateInvoice selects a cryptocurrency for a white-label invoice in AWAITING_SELECTION status.
func (c *Client) UpdateInvoice(invoiceID string, coin string) (*Invoice, error) {
	path := fmt.Sprintf("/invoices/%s", url.PathEscape(invoiceID))
	body := map[string]string{"coin": strings.ToLower(coin)}

	var invoice Invoice
	if err := c.request("POST", path, body, nil, &invoice); err != nil {
		return nil, err
	}

	return &invoice, nil
}

// ListInvoices returns a paginated list of invoices.
func (c *Client) ListInvoices(page, limit int) (*InvoiceList, error) {
	if page < 1 {
		page = 1
	}

	if limit < 1 || limit > 3 {
		limit = 3
	}

	query := map[string]string{
		"page":  strconv.Itoa(page),
		"limit": strconv.Itoa(limit),
	}

	var list InvoiceList
	if err := c.request("GET", "/invoices", nil, query, &list); err != nil {
		return nil, err
	}

	return &list, nil
}

// =============================================================================
// Internal HTTP transport
// =============================================================================

func (c *Client) request(
	method, path string,
	body interface{},
	query map[string]string,
	out interface{},
) error {
	rawURL := baseURL + path

	if len(query) > 0 {
		params := url.Values{}
		for k, v := range query {
			params.Set(k, v)
		}
		rawURL = rawURL + "?" + params.Encode()
	}

	var reqBody io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return &WolvPayError{Message: fmt.Sprintf("failed to encode request body: %v", err)}
		}
		reqBody = bytes.NewReader(encoded)
	}

	req, err := http.NewRequest(method, rawURL, reqBody)
	if err != nil {
		return &WolvPayError{Message: fmt.Sprintf("failed to build request: %v", err)}
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return &WolvPayError{Message: fmt.Sprintf("HTTP request failed: %v", err)}
	}
	defer resp.Body.Close()

	rawBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return &WolvPayError{Message: fmt.Sprintf("failed to read response body: %v", err)}
	}

	if resp.StatusCode >= 400 {
		var errResp apiErrorResponse
		_ = json.Unmarshal(rawBody, &errResp)

		message := errResp.Error.Message
		if message == "" {
			message = errResp.Message
		}
		if message == "" {
			message = fmt.Sprintf("HTTP %d", resp.StatusCode)
		}

		return &APIError{
			StatusCode: resp.StatusCode,
			Message:    message,
		}
	}

	// Unwrap the standard { success, result, code, data } envelope.
	var envelope struct {
		Data json.RawMessage `json:"data"`
	}

	if err := json.Unmarshal(rawBody, &envelope); err != nil {
		return &WolvPayError{Message: fmt.Sprintf("failed to parse response: %v", err)}
	}

	if err := json.Unmarshal(envelope.Data, out); err != nil {
		return &WolvPayError{Message: fmt.Sprintf("failed to decode response data: %v", err)}
	}

	return nil
}
