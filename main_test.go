package main

import "testing"

func TestMessage(t *testing.T) {
	if message != "I'm a good boy" {
		t.Fatalf("message = %q", message)
	}
}
