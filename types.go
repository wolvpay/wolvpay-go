// Package wolvpay provides a Go client for the WolvPay cryptocurrency payment API.
//
// See https://wolvpay.com/docs for the full API reference.
package wolvpay

// InvoiceStatus represents the lifecycle state of a WolvPay invoice.
type InvoiceStatus string

const (
	// StatusAwaitingSelection — invoice created; customer has not selected a coin yet.
	StatusAwaitingSelection InvoiceStatus = "AWAITING_SELECTION"
	// StatusAwaitingPayment — coin selected; waiting for the customer to send funds.
	StatusAwaitingPayment InvoiceStatus = "AWAITING_PAYMENT"
	// StatusConfirmingPayment — payment detected on-chain; waiting for confirmations.
	StatusConfirmingPayment InvoiceStatus = "CONFIRMING_PAYMENT"
	// StatusPaid — payment confirmed and complete.
	StatusPaid InvoiceStatus = "PAID"
	// StatusUnderpaid — payment received but amount is below what was required.
	StatusUnderpaid InvoiceStatus = "UNDERPAID"
	// StatusExpired — invoice timed out without payment.
	StatusExpired InvoiceStatus = "EXPIRED"
)

// Coin represents a supported cryptocurrency with its current exchange rates.
type Coin struct {
	// Coin is the unique identifier used in API calls (e.g. "btc", "ltc", "erc20_usdt").
	Coin string `json:"coin"`
	// Name is the full display name (e.g. "Bitcoin").
	Name string `json:"name"`
	// Logo is the URL path to the coin logo image.
	Logo string `json:"logo"`
	// MinimumTransactionCoin is the minimum payable amount in this cryptocurrency.
	MinimumTransactionCoin string `json:"minimum_transaction_coin"`
	// Prices holds exchange rates keyed by fiat currency code (e.g. "USD", "EUR").
	Prices map[string]string `json:"prices"`
}

// Invoice represents a WolvPay payment invoice.
type Invoice struct {
	// InvoiceID is the unique invoice identifier.
	InvoiceID string `json:"invoice_id"`
	// Amount is the payment amount in the specified fiat currency.
	Amount float64 `json:"amount"`
	// Description is the optional invoice description.
	Description *string `json:"description"`
	// Status is the current lifecycle state of the invoice.
	Status InvoiceStatus `json:"status"`
	// Coin is the selected cryptocurrency code. nil when status is AWAITING_SELECTION.
	Coin *string `json:"coin"`
	// CoinAmount is the amount the customer must send in the selected cryptocurrency.
	CoinAmount *float64 `json:"coin_amount"`
	// CoinReceived is the amount already received on-chain.
	CoinReceived *float64 `json:"coin_received"`
	// CoinAddress is the blockchain address the customer should send funds to.
	CoinAddress *string `json:"coin_address"`
	// RedirectURL is the post-payment redirect URL, if one was set.
	RedirectURL *string `json:"redirect_url"`
	// CreatedAt is the invoice creation timestamp.
	CreatedAt string `json:"created_at"`
	// ExpiresAt is the invoice expiry timestamp.
	ExpiresAt *string `json:"expires_at"`
	// UpdatedAt is the last-update timestamp (set on white-label coin selection).
	UpdatedAt *string `json:"updated_at"`
	// URL is the hosted payment page URL. Only present on hosted invoices.
	URL *string `json:"url,omitempty"`
	// AvailableCoins lists accepted coin codes. Present when Status is AWAITING_SELECTION.
	AvailableCoins []string `json:"available_coins,omitempty"`
}

// Pagination holds metadata about a paginated list response.
type Pagination struct {
	CurrentPage  int  `json:"current_page"`
	PerPage      int  `json:"per_page"`
	TotalItems   int  `json:"total_items"`
	TotalPages   int  `json:"total_pages"`
	HasNext      bool `json:"has_next"`
	HasPrevious  bool `json:"has_previous"`
	NextPage     *int `json:"next_page"`
	PreviousPage *int `json:"previous_page"`
}

// InvoiceList is the response type for listing invoices.
type InvoiceList struct {
	Invoices   []Invoice  `json:"invoices"`
	Pagination Pagination `json:"pagination"`
}

// CreateInvoiceParams holds the parameters for creating a new invoice.
type CreateInvoiceParams struct {
	// Amount is the payment amount in the specified fiat currency. Required.
	Amount float64 `json:"amount"`
	// Currency is the fiat currency code (e.g. "USD", "EUR"). Defaults to "USD".
	Currency string `json:"currency,omitempty"`
	// Coin is the cryptocurrency code (e.g. "btc", "ltc"). Omit for AWAITING_SELECTION flow.
	Coin string `json:"coin,omitempty"`
	// Description is an optional invoice description.
	Description string `json:"description,omitempty"`
	// WhiteLabel controls the invoice flow. true = white-label, false = hosted page.
	WhiteLabel *bool `json:"white_label,omitempty"`
	// RedirectURL is the URL to redirect the customer to after payment.
	RedirectURL string `json:"redirect_url,omitempty"`
}

// WebhookPayload is the event body POSTed by WolvPay to your webhook endpoint on payment events.
type WebhookPayload struct {
	// InvoiceID is the invoice that triggered this event.
	InvoiceID string `json:"invoice_id"`
	// Amount is the fiat amount of the invoice.
	Amount float64 `json:"amount"`
	// Description is the invoice description.
	Description *string `json:"description"`
	// Status is the new invoice lifecycle status.
	Status InvoiceStatus `json:"status"`
	// Coin is the cryptocurrency used for payment.
	Coin string `json:"coin"`
	// CoinAmount is the expected crypto amount.
	CoinAmount float64 `json:"coin_amount"`
	// CoinReceived is the actual crypto amount received.
	CoinReceived float64 `json:"coin_received"`
	// CoinAddress is the blockchain address payment was sent to.
	CoinAddress string `json:"coin_address"`
	// RedirectURL is the post-payment redirect URL.
	RedirectURL *string `json:"redirect_url"`
	// CreatedAt is the invoice creation timestamp.
	CreatedAt string `json:"created_at"`
}

// apiResponse is the standard envelope returned by every WolvPay endpoint.
type apiResponse[T any] struct {
	Success bool            `json:"success"`
	Result  string          `json:"result"`
	Code    int             `json:"code"`
	Data    T               `json:"data"`
}

// apiErrorResponse mirrors the error shape returned by the API on 4xx/5xx.
type apiErrorResponse struct {
	Error struct {
		Type    string `json:"type"`
		Message string `json:"message"`
		Code    string `json:"code"`
		Param   string `json:"param,omitempty"`
	} `json:"error"`
	// Some error responses use a top-level "message" field instead.
	Message string `json:"message,omitempty"`
}
