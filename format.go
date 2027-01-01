package main

import (
	"errors"
	"fmt"
	"strings"
	"unicode"

	"go.mau.fi/whatsmeow/types"
)

var errUsage = errors.New("start the message with a phone number or WhatsApp address, followed by the text")

// parseOutgoing splits a Delta Chat message of the form "<recipient> <text>".
// The recipient is a phone number or a full WhatsApp address (JID). It can be
// followed by a space or a line break.
func parseOutgoing(text string) (types.JID, string, error) {
	text = strings.TrimSpace(text)
	end := strings.IndexFunc(text, unicode.IsSpace)
	if end < 0 {
		return types.JID{}, "", errUsage
	}
	recipient, body := text[:end], strings.TrimSpace(text[end:])
	if !strings.Contains(recipient, "@") {
		number := strings.TrimPrefix(recipient, "+")
		if number == "" || strings.Trim(number, "0123456789") != "" {
			return types.JID{}, "", errUsage
		}
		return types.NewJID(number, types.DefaultUserServer), body, nil
	}
	jid, err := types.ParseJID(recipient)
	if err != nil {
		return types.JID{}, "", fmt.Errorf("invalid recipient %q: %w", recipient, err)
	}
	if jid.User == "" || jid.Server == "" {
		return types.JID{}, "", fmt.Errorf("invalid recipient %q", recipient)
	}
	return jid, body, nil
}

// formatForwarded returns the Delta Chat text for a forwarded WhatsApp message.
func formatForwarded(senderName, senderId string, chat types.JID, text string) string {
	return fmt.Sprintf("From: %s (%s) in Chat %s\n\n%s", senderName, senderId, chat, text)
}
