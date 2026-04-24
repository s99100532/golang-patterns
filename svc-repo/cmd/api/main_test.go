package main

import "testing"

func TestListenAddrDefaultsTo8080(t *testing.T) {
	t.Setenv("PORT", "")

	if got := listenAddr(); got != ":8080" {
		t.Fatalf("expected default addr :8080, got %q", got)
	}
}

func TestListenAddrUsesPortEnv(t *testing.T) {
	t.Setenv("PORT", "9090")

	if got := listenAddr(); got != ":9090" {
		t.Fatalf("expected addr :9090, got %q", got)
	}
}
