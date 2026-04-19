package wolvpay

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
)

// signatureHeaders lists all common casing variants of the WolvPay signature header.
// HTTP servers may normalise header names, so we check all variants.
var signatureHeaders = []string{
	"X-WolvPay-Signature",
	"X-Wolvpay-Signature",
	"x-wolvpay-signature",
	"X-WOLVPAY-SIGNATURE",
}

// ExtractSignature extracts the WolvPay signature from a map of HTTP headers.
// It checks all common casing variants of the header name.
func ExtractSignature(headers map[string]string) string {
	for _, key := range signatureHeaders {
		if v, ok := headers[key]; ok && v != "" {
			return v
		}
		// Also check lowercase version of the key.
		if v, ok := headers[strings.ToLower(key)]; ok && v != "" {
			return v
		}
	}

	return ""
}

// VerifyWebhook verifies a WolvPay webhook signature and decodes the payload.
//
// IMPORTANT: rawBody must be the unmodified request body bytes.
// Do not parse the JSON before calling this function.
//
// Example (net/http):
//
//	body, _ := io.ReadAll(r.Body)
//	headers := map[string]string{}
//	for k, v := range r.Header {
//	    headers[k] = v[0]
//	}
//	event, err := wolvpay.VerifyWebhook(body, wolvpay.ExtractSignature(headers), os.Getenv("WOLVPAY_WEBHOOK_SECRET"))
func VerifyWebhook(rawBody []byte, signature, secret string) (*WebhookPayload, error) {
	if signature == "" {
		return nil, &WebhookError{Message: "missing X-WolvPay-Signature header"}
	}

	if secret == "" {
		return nil, &WebhookError{Message: "webhook secret is required"}
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(rawBody)
	computed := hex.EncodeToString(mac.Sum(nil))

	// Use hmac.Equal for constant-time comparison to prevent timing attacks.
	if !hmac.Equal([]byte(computed), []byte(signature)) {
		return nil, &WebhookError{Message: "webhook signature verification failed"}
	}

	if len(rawBody) == 0 {
		return nil, &WebhookError{Message: "webhook payload is empty"}
	}

	var payload WebhookPayload
	if err := json.Unmarshal(rawBody, &payload); err != nil {
		return nil, &WebhookError{Message: "failed to parse webhook payload: " + err.Error()}
	}

	return &payload, nil
}
