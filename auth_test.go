package main

import (
	"testing"

	"github.com/chatmail/rpc-client-go/v2/deltachat"
)

func TestIsAllowedSender(t *testing.T) {
	tests := []struct {
		name      string
		allowed   string
		address   string
		encrypted bool
		key       bool
		want      bool
	}{
		{"allowed", "me@example.org", "me@example.org", true, true, true},
		{"list with spaces and case", "a@example.org, Me@Example.org ,", "mE@example.org", true, true, true},
		{"other sender", "me@example.org", "you@example.org", true, true, false},
		{"unencrypted", "me@example.org", "me@example.org", false, true, false},
		{"address-only contact", "me@example.org", "me@example.org", true, false, false},
		{"nothing configured", "", "me@example.org", true, true, false},
		{"empty address", " , ", "", true, true, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg := deltachat.Message{
				ShowPadlock: tt.encrypted,
				Sender:      deltachat.Contact{Address: tt.address, IsKeyContact: tt.key},
			}
			if got := isAllowedSender(parseAllowedSenders(tt.allowed), msg); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
