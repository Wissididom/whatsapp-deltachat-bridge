package main

import (
	"context"
	"fmt"
	"log"

	"github.com/chatmail/rpc-client-go/v2/deltachat"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

// textMessage returns a WhatsApp text message.
func textMessage(text string) *waE2E.Message {
	return &waE2E.Message{Conversation: proto.String(text)}
}

// sendToWhatsApp sends a message to a WhatsApp chat.
func sendToWhatsApp(ctx context.Context, client *whatsmeow.Client, recipient types.JID, message *waE2E.Message) error {
	resp, err := client.SendMessage(ctx, recipient, message)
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
