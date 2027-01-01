package main

import (
	"slices"
	"testing"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"google.golang.org/protobuf/proto"
)

func TestParseLogLevel(t *testing.T) {
	for value, want := range map[string]string{
		"":        "INFO",
		"debug":   "DEBUG",
		" Warn ":  "WARN",
		"ERROR":   "ERROR",
		"verbose": "INFO",
	} {
		if got := parseLogLevel(value); got != want {
			t.Errorf("parseLogLevel(%q) = %q, want %q", value, got, want)
		}
	}
}

func TestMessageTypes(t *testing.T) {
	tests := []struct {
		name string
		msg  *waE2E.Message
		want []string
	}{
		{"nil", nil, nil},
		{"metadata only", &waE2E.Message{
			MessageContextInfo:           &waE2E.MessageContextInfo{},
			SenderKeyDistributionMessage: &waE2E.SenderKeyDistributionMessage{},
		}, nil},
		{"location", &waE2E.Message{
			LocationMessage:    &waE2E.LocationMessage{Name: proto.String("secret place")},
			MessageContextInfo: &waE2E.MessageContextInfo{},
		}, []string{"locationMessage"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := messageTypes(tt.msg); !slices.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
