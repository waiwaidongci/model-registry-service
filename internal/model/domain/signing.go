package domain

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

type SignedEvaluation struct {
	VersionID string   `json:"version_id"`
	Dataset   string   `json:"dataset"`
	Metrics   []Metric `json:"metrics"`
	Nonce     string   `json:"nonce"`
}

func CanonicalEvaluation(x SignedEvaluation) []byte { b, _ := json.Marshal(x); return b }
func SignEvaluation(x SignedEvaluation, secret []byte) string {
	h := hmac.New(sha256.New, secret)
	_, _ = h.Write(CanonicalEvaluation(x))
	return hex.EncodeToString(h.Sum(nil))
}
func VerifyEvaluationSignature(x SignedEvaluation, signature string, secret []byte) error {
	actual, err := hex.DecodeString(signature)
	if err != nil {
		return fmt.Errorf("decode signature: %v", err)
	}
	expected, _ := hex.DecodeString(SignEvaluation(x, secret))
	if !hmac.Equal(actual, expected) {
		return fmt.Errorf("signature mismatch: %v", actual)
	}
	return nil
}
func DigestArtifact(data []byte) string {
	x := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(x[:])
}
func ValidDigest(s string) bool {
	if len(s) != 71 || s[:7] != "sha256:" {
		return false
	}
	_, e := hex.DecodeString(s[7:])
	return e == nil
}
