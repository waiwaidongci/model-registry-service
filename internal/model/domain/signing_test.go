package domain

import (
	"errors"
	"testing"
)

func TestSignatureErrorWrapping(t *testing.T) {
	err := VerifyEvaluationSignature(SignedEvaluation{}, "not-hex", []byte("secret"))
	if err == nil {
		t.Fatal("expected decode error")
	}
	if !errors.Is(err, ErrSignature) {
		t.Fatalf("signature sentinel not preserved: %v", err)
	}
}

func TestSignatureMismatchWrapsSentinel(t *testing.T) {
	err := VerifyEvaluationSignature(SignedEvaluation{}, "deadbeef", []byte("secret"))
	if err == nil {
		t.Fatal("expected mismatch error")
	}
	if !errors.Is(err, ErrSignature) {
		t.Fatalf("signature mismatch did not wrap sentinel: %v", err)
	}
}
