package main

import "go.mau.fi/whatsmeow/types"

// senderAddress returns the full address of a message's sender, usable as a
// recipient for replies. The phone number is preferred over a hidden ID (LID).
func senderAddress(source types.MessageSource) string {
	sender := source.Sender
	if sender.Server == types.HiddenUserServer && source.SenderAlt.Server == types.DefaultUserServer {
		sender = source.SenderAlt
	}
	return sender.ToNonAD().String()
}
