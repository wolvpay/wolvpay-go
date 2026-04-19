# wolvpay-go

Official Go SDK for the [WolvPay](https://wolvpay.com) cryptocurrency payment API.

[![Go Reference](https://pkg.go.dev/badge/github.com/wolvpay/wolvpay-go.svg)](https://pkg.go.dev/github.com/wolvpay/wolvpay-go)
[![Go version](https://img.shields.io/badge/go-%3E%3D1.21-blue)](https://golang.org)
[![License](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)

---

## What is WolvPay?

[WolvPay](https://wolvpay.com) is a secure, low-fee cryptocurrency payment processor built for developers and businesses. It lets you accept payments in Bitcoin, Litecoin, USDT, USDC, and many other cryptocurrencies — either through a **hosted payment page** (zero front-end work) or a fully **white-label flow** where you control the entire UI.

This is the **official Go SDK**. It wraps the WolvPay REST API with a clean, idiomatic Go client — no third-party dependencies, full error typing, and support for custom `http.Client` configuration.

> **API docs:** [wolvpay.com/docs](https://wolvpay.com/docs)  
> **Dashboard:** [wolvpay.com/home](https://wolvpay.com/home)  
> **Discord:** [wolvpay.com/discord](https://wolvpay.com/discord)

---

## Requirements

- Go 1.21 or higher
- No third-party dependencies — uses only the Go standard library

---

## Installation

```bash
go get github.com/wolvpay/wolvpay-go
```

---

## Quick Start

```go
package main

import (
    "fmt"
    "log"
    "os"

    wolvpay "github.com/wolvpay/wolvpay-go"
)

func main() {
    client, err := wolvpay.New(os.Getenv("WOLVPAY_API_KEY"))
    if err != nil {
        log.Fatal(err)
    }

    // Create a hosted invoice
    falseVal := false
    invoice, err := client.CreateInvoice(wolvpay.CreateInvoiceParams{
        Amount:      50.0,
        Currency:    "USD",
        Description: "Order #1001",
        WhiteLabel:  &falseVal,
        RedirectURL: "https://example.com/thank-you",
    })
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println("Invoice ID:", invoice.InvoiceID)
    fmt.Println("Pay URL   :", *invoice.URL)
}
```

---

## Configuration

```go
// Default 30s timeout
client, err := wolvpay.New(os.Getenv("WOLVPAY_API_KEY"))

// Custom HTTP client (custom timeout, proxy, TLS, etc.)
httpClient := &http.Client{Timeout: 15 * time.Second}
client, err := wolvpay.NewWithHTTPClient(os.Getenv("WOLVPAY_API_KEY"), httpClient)
```

> **Security:** Never hard-code your API key. Use environment variables.

---

## API Reference

### Coins

#### `client.GetCoins()`

```go
coins, err := client.GetCoins()
if err != nil {
    log.Fatal(err)
}

for _, coin := range coins {
    fmt.Printf("%s: $%s\n", coin.Name, coin.Prices["USD"])
}
```

**Returns:** `([]Coin, error)`

---

### Invoices

#### `client.CreateInvoice(params)`

```go
// Hosted invoice
falseVal := false
invoice, err := client.CreateInvoice(wolvpay.CreateInvoiceParams{
    Amount:      100.0,
    Currency:    "USD",
    Description: "Order #1234",
    WhiteLabel:  &falseVal,
    RedirectURL: "https://example.com/thank-you",
})
// → *invoice.URL is the hosted payment page

// White-label with pre-selected coin
trueVal := true
invoice, err := client.CreateInvoice(wolvpay.CreateInvoiceParams{
    Amount:     100.0,
    Currency:   "EUR",
    Coin:       "ltc",
    WhiteLabel: &trueVal,
})
// → *invoice.CoinAddress and *invoice.CoinAmount

// Let the customer choose the coin
invoice, err := client.CreateInvoice(wolvpay.CreateInvoiceParams{
    Amount: 100.0,
})
// → invoice.Status == wolvpay.StatusAwaitingSelection
// → invoice.AvailableCoins lists supported options
```

**Parameters (`CreateInvoiceParams`):**

| Field | Type | Description |
|---|---|---|
| `Amount` | `float64` | Payment amount (required). |
| `Currency` | `string` | Fiat code (default: `"USD"`). |
| `Coin` | `string` | Crypto code (e.g. `"btc"`, `"ltc"`). Optional. |
| `Description` | `string` | Invoice description. Optional. |
| `WhiteLabel` | `*bool` | `true` = white-label, `false` = hosted. Optional. |
| `RedirectURL` | `string` | Post-payment redirect URL. Optional. |

**Returns:** `(*Invoice, error)`

---

#### `client.GetInvoice(invoiceID)`

```go
invoice, err := client.GetInvoice("INVabc123def456")

if invoice.Status == wolvpay.StatusAwaitingPayment {
    fmt.Printf("Send %f %s\n", *invoice.CoinAmount, *invoice.Coin)
    fmt.Println("To:", *invoice.CoinAddress)
}
```

**Returns:** `(*Invoice, error)`

---

#### `client.UpdateInvoice(invoiceID, coin)`

Select a cryptocurrency for an invoice in `AWAITING_SELECTION` status.

```go
updated, err := client.UpdateInvoice("INVabc123def456", "ltc")
fmt.Println("Address:", *updated.CoinAddress)
```

**Returns:** `(*Invoice, error)`

---

#### `client.ListInvoices(page, limit)`

```go
list, err := client.ListInvoices(1, 3)

for _, inv := range list.Invoices {
    fmt.Printf("%s | %s | $%.2f\n", inv.InvoiceID, inv.Status, inv.Amount)
}

fmt.Printf("Page %d of %d\n", list.Pagination.CurrentPage, list.Pagination.TotalPages)
```

**Returns:** `(*InvoiceList, error)`

---

## Webhooks

WolvPay sends POST requests to your endpoint when invoice status changes.
All requests come from IP **128.140.76.192**.

### Verifying Signatures

```go
package main

import (
    "io"
    "log"
    "net/http"
    "os"

    wolvpay "github.com/wolvpay/wolvpay-go"
)

func webhookHandler(w http.ResponseWriter, r *http.Request) {
    body, _ := io.ReadAll(r.Body)
    defer r.Body.Close()

    headers := make(map[string]string)
    for k, v := range r.Header {
        if len(v) > 0 {
            headers[k] = v[0]
        }
    }

    signature := wolvpay.ExtractSignature(headers)

    event, err := wolvpay.VerifyWebhook(body, signature, os.Getenv("WOLVPAY_WEBHOOK_SECRET"))
    if err != nil {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    switch event.Status {
    case wolvpay.StatusPaid:
        fulfillOrder(event.InvoiceID)
    case wolvpay.StatusExpired:
        markExpired(event.InvoiceID)
    case wolvpay.StatusUnderpaid:
        handleUnderpayment(event.InvoiceID)
    }

    w.WriteHeader(http.StatusOK)
}
```

### Webhook Payload (`WebhookPayload`)

| Field | Type | Description |
|---|---|---|
| `InvoiceID` | `string` | Invoice ID. |
| `Amount` | `float64` | Fiat amount. |
| `Status` | `InvoiceStatus` | Current status. |
| `Coin` | `string` | Cryptocurrency used. |
| `CoinAmount` | `float64` | Expected crypto amount. |
| `CoinReceived` | `float64` | Actual crypto received. |
| `CoinAddress` | `string` | Payment address. |
| `Description` | `*string` | Invoice description. |
| `RedirectURL` | `*string` | Post-payment redirect URL. |
| `CreatedAt` | `string` | Creation timestamp. |

---

## Error Handling

```go
invoice, err := client.CreateInvoice(params)
if err != nil {
    switch e := err.(type) {
    case *wolvpay.APIError:
        fmt.Printf("API error [%d]: %s\n", e.StatusCode, e.Message)
    case *wolvpay.WolvPayError:
        fmt.Println("SDK error:", e.Message)
    default:
        fmt.Println("Unexpected error:", err)
    }
}
```

| Type | When |
|---|---|
| `*WolvPayError` | Network failure, JSON parse error |
| `*APIError` | API returned 4xx or 5xx |
| `*WebhookError` | Signature verification failed |

---

## Invoice Status Constants

```go
wolvpay.StatusAwaitingSelection  // "AWAITING_SELECTION"
wolvpay.StatusAwaitingPayment    // "AWAITING_PAYMENT"
wolvpay.StatusConfirmingPayment  // "CONFIRMING_PAYMENT"
wolvpay.StatusPaid               // "PAID"
wolvpay.StatusUnderpaid          // "UNDERPAID"
wolvpay.StatusExpired            // "EXPIRED"
```

---

## Examples

See the [`examples/`](examples/) directory:

- [`main.go`](examples/main.go) — Invoice creation, white-label flow, listing, coins, and webhook handler

---

## Contributing

Pull requests are welcome. For major changes, please open an issue first to discuss what you'd like to change.

---

## Links

- [WolvPay Website](https://wolvpay.com)
- [API Documentation](https://wolvpay.com/docs)
- [Dashboard](https://wolvpay.com/home)
- [Discord Community](https://wolvpay.com/discord)
- [Report an Issue](https://github.com/wolvpay/wolvpay-go/issues)

---

## License

MIT — see [LICENSE](LICENSE).
