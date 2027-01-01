package main

import "go.mau.fi/whatsmeow/proto/waE2E"

// messageText returns the text of a WhatsApp text message. Plain texts use
// Conversation; replies and texts with link previews use ExtendedTextMessage.
func messageText(msg *waE2E.Message) string {
	if text := msg.GetConversation(); text != "" {
		return text
	}
	return msg.GetExtendedTextMessage().GetText()
}
