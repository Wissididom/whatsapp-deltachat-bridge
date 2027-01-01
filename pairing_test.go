package main

import (
	"context"
	"errors"
	"testing"

	"go.mau.fi/whatsmeow"
)

func TestWaitForPairing(t *testing.T) {
	code := whatsmeow.QRChannelItem{Event: whatsmeow.QRChannelEventCode, Code: "qr"}
	pairError := whatsmeow.QRChannelItem{Event: whatsmeow.QRChannelEventError, Error: errors.New("rejected")}
	tests := []struct {
		name   string
		events []whatsmeow.QRChannelItem
		want   string
		codes  int
	}{
		{"success", []whatsmeow.QRChannelItem{code, code, whatsmeow.QRChannelSuccess}, "", 2},
		{"timeout", []whatsmeow.QRChannelItem{code, whatsmeow.QRChannelTimeout}, "timeout", 1},
		{"pair error", []whatsmeow.QRChannelItem{code, pairError}, "error: rejected", 1},
		{"success after recoverable error", []whatsmeow.QRChannelItem{code, whatsmeow.QRChannelScannedWithoutMultidevice, code, whatsmeow.QRChannelSuccess}, "", 2},
		{"closed early", []whatsmeow.QRChannelItem{code}, "QR channel closed before pairing finished", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			events := make(chan whatsmeow.QRChannelItem, len(tt.events))
			for _, evt := range tt.events {
				events <- evt
			}
			close(events)
			codes := 0
			got := ""
			if err := waitForPairing(context.Background(), events, func(string) { codes++ }); err != nil {
				got = err.Error()
			}
			if got != tt.want || codes != tt.codes {
				t.Errorf("got error %q and %d codes, want %q and %d", got, codes, tt.want, tt.codes)
			}
		})
	}
}

func TestWaitForPairingCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := waitForPairing(ctx, make(chan whatsmeow.QRChannelItem), func(string) {})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("got %v, want %v", err, context.Canceled)
	}
}
