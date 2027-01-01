package main

import (
	"context"
	"fmt"
	"log"

	"github.com/chatmail/rpc-client-go/v2/deltachat"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"google.golang.org/protobuf/proto"
)

// sendToWhatsApp sends a Delta Chat message text to the recipient it names.
func sendToWhatsApp(ctx context.Context, client *whatsmeow.Client, text string) error {
	recipient, body, err := parseOutgoing(text)
	if err != nil {
		return err
	}
	resp, err := client.SendMessage(ctx, recipient, &waE2E.Message{
		Conversation: proto.String(body),
	})
	if err != nil {
		return err
	}
	log.Printf("Sent WhatsApp message %s", resp.ID)
	return nil
}

// replyWithError tells the sender of msg that it was not sent to WhatsApp.
func replyWithError(rpc *deltachat.Rpc, accId uint32, msg deltachat.Message, reason error) {
	text := fmt.Sprintf("⚠️ Not sent to WhatsApp: %v", reason)
	if _, err := rpc.SendMsg(accId, msg.ChatId, deltachat.MessageData{
		Text:            &text,
		QuotedMessageId: &msg.Id,
	}); err != nil {
		log.Printf("ERROR: could not report failed message %d: %v", msg.Id, err)
	}
}
