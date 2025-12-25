package main

import "testing"

func TestValidateEvalFlags(t *testing.T) {
	t.Run("non-eval does not require model", func(t *testing.T) {
		if err := validateEvalFlags(false, false, ""); err != nil {
			t.Fatalf("expected nil, got %v", err)
		}
	})

	t.Run("eval requires model when not resuming", func(t *testing.T) {
		err := validateEvalFlags(true, false, "")
		if err == nil {
			t.Fatalf("expected error, got nil")
		}
		if err != errEvalRequiresModel {
			t.Fatalf("expected %v, got %v", errEvalRequiresModel, err)
		}
	})

	t.Run("eval allowed with --load", func(t *testing.T) {
		if err := validateEvalFlags(true, false, "runs/foo.json"); err != nil {
			t.Fatalf("expected nil, got %v", err)
		}
	})

	t.Run("eval allowed with --resume", func(t *testing.T) {
		if err := validateEvalFlags(true, true, ""); err != nil {
			t.Fatalf("expected nil, got %v", err)
		}
	})
}
