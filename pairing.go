package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/mdp/qrterminal/v3"
	"go.mau.fi/whatsmeow"
)

// pairWhatsApp connects a client without a stored session and shows QR codes
// until it has been linked. It returns an error if linking did not succeed.
func pairWhatsApp(ctx context.Context, client *whatsmeow.Client) error {
	qrChan, err := client.GetQRChannel(ctx)
	if err != nil {
		return err
	}
	if err := client.Connect(); err != nil {
		return err
	}
	return waitForPairing(ctx, qrChan, func(code string) {
		qrterminal.GenerateWithConfig(code, qrterminal.Config{
			Level:     qrterminal.M,
			Writer:    os.Stdout,
			BlackChar: qrterminal.BLACK,
			WhiteChar: qrterminal.WHITE,
			QuietZone: 1,
		})
	})
}

// waitForPairing handles pairing events until the channel is closed or ctx is
// cancelled. The last event decides the result, because some errors still allow
// another attempt.
func waitForPairing(ctx context.Context, qrChan <-chan whatsmeow.QRChannelItem, showCode func(string)) error {
	result := errors.New("QR channel closed before pairing finished")
	for {
		var evt whatsmeow.QRChannelItem
		var open bool
		select {
		case <-ctx.Done():
			return ctx.Err()
		case evt, open = <-qrChan:
			if !open {
				return result
			}
		}
		if evt.Event == whatsmeow.QRChannelEventCode {
			showCode(evt.Code)
			continue
		}
		log.Println("WhatsApp login event:", evt.Event)
		switch {
		case evt.Event == whatsmeow.QRChannelSuccess.Event:
			result = nil
		case evt.Error != nil:
			result = fmt.Errorf("%s: %w", evt.Event, evt.Error)
		default:
			result = errors.New(evt.Event)
		}
	}
}
