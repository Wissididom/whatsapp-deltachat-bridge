package main

import (
	"strings"

	"github.com/chatmail/rpc-client-go/v2/deltachat"
)

// Comma-separated Delta Chat addresses that may send WhatsApp messages.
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
	return msg.ShowPadlock && msg.Sender.IsKeyContact && allowed[strings.ToLower(msg.Sender.Address)]
}
