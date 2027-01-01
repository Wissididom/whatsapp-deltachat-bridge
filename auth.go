package main

import (
	"strings"

	"github.com/chatmail/rpc-client-go/v2/deltachat"
)

// Comma-separated Delta Chat addresses that may read and send WhatsApp messages.
const allowedSendersEnv = "DC_ALLOWED_SENDERS"

func parseAllowedSenders(value string) map[string]bool {
	allowed := make(map[string]bool)
	for _, addr := range strings.Split(value, ",") {
		if addr = strings.ToLower(strings.TrimSpace(addr)); addr != "" {
			allowed[addr] = true
		}
	}
	return allowed
}

// isAllowedSender reports whether msg may be relayed to WhatsApp. Unencrypted
// messages are always rejected because their sender address is easy to forge.
func isAllowedSender(allowed map[string]bool, msg deltachat.Message) bool {
	return msg.ShowPadlock && isAllowedContact(allowed, msg.Sender)
}

// isAllowedContact reports whether contact is an encrypted contact with an
// allowed address.
func isAllowedContact(allowed map[string]bool, contact deltachat.Contact) bool {
	return contact.IsKeyContact && allowed[strings.ToLower(contact.Address)]
}
