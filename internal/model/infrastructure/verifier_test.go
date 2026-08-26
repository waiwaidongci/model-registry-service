package infrastructure

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestConfiguredVerifier(t *testing.T) {
	payload := []byte("evaluation")
	h := hmac.New(sha256.New, []byte("configured"))
	_, _ = h.Write(payload)
	signature := hex.EncodeToString(h.Sum(nil))
	if err := (HMACVerifier{Required: true}).Verify(context.Background(), payload, signature); err == nil {
		t.Fatal("expected missing secret error")
	}
	if err := (HMACVerifier{Secret: "configured", Required: true}).Verify(context.Background(), payload, signature); err != nil {
		t.Fatal(err)
	}
	if err := (HMACVerifier{Required: false}).Verify(context.Background(), nil, ""); err != nil {
		t.Fatal(err)
	}
}
