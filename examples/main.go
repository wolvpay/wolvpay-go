package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	wolvpay "github.com/wolvpay/wolvpay-go"
)

func main() {
	apiKey := os.Getenv("WOLVPAY_API_KEY")
	if apiKey == "" {
		apiKey = "your_api_key_here"
	}

	client, err := wolvpay.New(apiKey)
	if err != nil {
		log.Fatal(err)
	}

	// ─────────────────────────────────────────────
	// Example 1: Create a hosted invoice
	// ─────────────────────────────────────────────
	falseVal := false
	invoice, err := client.CreateInvoice(wolvpay.CreateInvoiceParams{
		Amount:      50.0,
		Currency:    "USD",
		Description: "Order #1001",
		WhiteLabel:  &falseVal,
		RedirectURL: "https://example.com/thank-you",
	})
	if err != nil {
		if apiErr, ok := err.(*wolvpay.APIError); ok {
			fmt.Printf("API error [%d]: %s\n", apiErr.StatusCode, apiErr.Message)
		} else {
			fmt.Println("Error:", err)
		}
	} else {
		fmt.Println("Hosted invoice created!")
		fmt.Println("Invoice ID:", invoice.InvoiceID)
		if invoice.URL != nil {
			fmt.Println("Pay URL   :", *invoice.URL)
		}
		fmt.Println("Status    :", invoice.Status)
	}

	fmt.Println()

	// ─────────────────────────────────────────────
	// Example 2: White-label flow
	// ─────────────────────────────────────────────
	trueVal := true
	wlInvoice, err := client.CreateInvoice(wolvpay.CreateInvoiceParams{
		Amount:     100.0,
		Currency:   "EUR",
		WhiteLabel: &trueVal,
	})
	if err != nil {
		log.Println("Error creating white-label invoice:", err)
	} else {
		fmt.Println("White-label invoice, awaiting coin selection")
		fmt.Println("Invoice ID     :", wlInvoice.InvoiceID)
		fmt.Println("Available coins:", wlInvoice.AvailableCoins)

		// Customer selects LTC
		updated, err := client.UpdateInvoice(wlInvoice.InvoiceID, "ltc")
		if err != nil {
			log.Println("Error updating invoice:", err)
		} else {
			fmt.Println("\nCoin selected!")
			fmt.Println("Status   :", updated.Status)
			if updated.CoinAmount != nil {
				fmt.Printf("Send     : %f %s\n", *updated.CoinAmount, *updated.Coin)
			}
			if updated.CoinAddress != nil {
				fmt.Println("Address  :", *updated.CoinAddress)
			}
		}
	}

	fmt.Println()

	// ─────────────────────────────────────────────
	// Example 3: List invoices
	// ─────────────────────────────────────────────
	list, err := client.ListInvoices(1, 3)
	if err != nil {
		log.Println("Error listing invoices:", err)
	} else {
		fmt.Printf("Total invoices: %d\n", list.Pagination.TotalItems)
		for _, inv := range list.Invoices {
			fmt.Printf("  %s | %s | $%.2f\n", inv.InvoiceID, inv.Status, inv.Amount)
		}
	}

	fmt.Println()

	// ─────────────────────────────────────────────
	// Example 4: Get supported coins
	// ─────────────────────────────────────────────
	coins, err := client.GetCoins()
	if err != nil {
		log.Println("Error fetching coins:", err)
	} else {
		fmt.Println("Supported coins:")
		for _, c := range coins {
			usd := c.Prices["USD"]
			fmt.Printf("  %-20s %s — $%s\n", c.Coin, c.Name, usd)
		}
	}
}

// ─────────────────────────────────────────────
// Webhook handler example (net/http)
// ─────────────────────────────────────────────

func webhookHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Collect headers into a flat map for ExtractSignature.
	headers := make(map[string]string)
	for k, v := range r.Header {
		if len(v) > 0 {
			headers[k] = v[0]
		}
	}

	signature := wolvpay.ExtractSignature(headers)
	secret := os.Getenv("WOLVPAY_WEBHOOK_SECRET")

	event, err := wolvpay.VerifyWebhook(body, signature, secret)
	if err != nil {
		log.Println("[WolvPay] Webhook verification failed:", err)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	log.Printf("[WolvPay] Event: %s — %s\n", event.Status, event.InvoiceID)

	switch event.Status {
	case wolvpay.StatusPaid:
		// fulfillOrder(event.InvoiceID)
	case wolvpay.StatusExpired:
		// markExpired(event.InvoiceID)
	case wolvpay.StatusUnderpaid:
		// handleUnderpayment(event.InvoiceID)
	}

	w.WriteHeader(http.StatusOK)
}
