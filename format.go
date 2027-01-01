package main

import (
	"errors"
	"fmt"
	"strings"

	"go.mau.fi/whatsmeow/types"
)

// parseOutgoing splits a Delta Chat message of the form "<recipient> <text>".
// The recipient is a phone number or a full WhatsApp address (JID).
func parseOutgoing(text string) (types.JID, string, error) {
	recipient, body, found := strings.Cut(text, " ")
	if !found {
		return types.JID{}, "", errors.New("message does not contain a WhatsApp recipient")
	}
	body = strings.TrimSpace(body)
	if !strings.Contains(recipient, "@") {
		return types.NewJID(recipient, types.DefaultUserServer), body, nil
	}
	jid, err := types.ParseJID(recipient)
	return jid, body, err
}

// formatForwarded returns the Delta Chat text for a forwarded WhatsApp message.
func formatForwarded(senderName, senderId string, chat types.JID, text string) string {
	return fmt.Sprintf("From: %s (%s) in Chat %s\n\n%s", senderName, senderId, chat, text)
}
