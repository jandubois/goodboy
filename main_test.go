package main

import "testing"

func TestMessage(t *testing.T) {
	if message != "I'm a bad boy" {
		t.Fatalf("message = %q", message)
	}
}
