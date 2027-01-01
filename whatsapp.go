package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/chatmail/rpc-client-go/v2/deltachat"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

func (b *bridge) handleWhatsAppEvent(evt any) {
	msg, ok := evt.(*events.Message)
	if !ok || msg.Info.IsFromMe {
		return
	}
	// A linked group for status updates would publish replies as own status
	if msg.Info.Chat == types.StatusBroadcastJID {
		return
	}
	if err := b.relayToDeltaChat(context.Background(), msg); err != nil {
		log.Printf("ERROR: WhatsApp message %s was not forwarded: %v", msg.Info.ID, err)
	}
}

func (b *bridge) relayToDeltaChat(ctx context.Context, msg *events.Message) error {
	text := messageText(msg.Message)
	media := messageMedia(msg.Message)
	if text == "" && media == nil {
		types := messageTypes(msg.Message)
		if len(types) == 0 {
			return nil
		}
		log.Printf("Not forwarding unsupported WhatsApp message: %s", strings.Join(types, ", "))
		if !isContent(types) {
			return nil
		}
		text = placeholder("Unsupported WhatsApp message: "+strings.Join(types, ", "), "")
	}

	chatId, err := b.groupFor(b.chatAddresses(ctx, msg.Info.MessageSource), func() string {
		return b.groupName(ctx, msg.Info)
	})
	if err != nil {
		return err
	}
	sender := senderLabel(msg.Info.PushName, senderAddress(msg.Info.MessageSource))
	data := deltachat.MessageData{OverrideSenderName: &sender}
	if media != nil {
		text = media.caption
		path, err := b.download(ctx, media)
		if err != nil {
			log.Printf("ERROR: could not forward %s of WhatsApp message %s: %v", media.kind, msg.Info.ID, err)
			text = placeholder(fmt.Sprintf("Could not forward %s: %v", media.kind, err), media.caption)
		} else {
			defer os.Remove(path)
			data.File = &path
			data.Viewtype = &media.viewtype
			if media.fileName != "" {
				data.Filename = &media.fileName
			}
		}
	}
	data.Text = &text
	_, err = b.rpc.SendMsg(b.accId, chatId, data)
	return err
}

// chatAddresses returns the known addresses of a message's chat. If WhatsApp
// did not send the phone number of a hidden ID, it is looked up.
func (b *bridge) chatAddresses(ctx context.Context, source types.MessageSource) []types.JID {
	addresses := chatAddresses(source)
	if len(addresses) == 1 && addresses[0].Server == types.HiddenUserServer {
		phone, err := b.wa.Store.LIDs.GetPNForLID(ctx, addresses[0])
		if err != nil {
			log.Printf("WARNING: could not look up phone number: %v", err)
		} else if !phone.IsEmpty() {
			return []types.JID{phone.ToNonAD(), addresses[0]}
		}
	}
	return addresses
}

// groupName returns the name for a new Delta Chat group.
func (b *bridge) groupName(ctx context.Context, info types.MessageInfo) string {
	addresses := b.chatAddresses(ctx, info.MessageSource)
	name := ""
	switch addresses[0].Server {
	case types.GroupServer:
		group, err := b.wa.GetGroupInfo(ctx, addresses[0])
		if err != nil {
			log.Printf("WARNING: could not get WhatsApp group name: %v", err)
		} else {
			name = group.Name
		}
	case types.DefaultUserServer, types.HiddenUserServer:
		name = info.PushName
		for _, address := range addresses {
			if contact, err := b.wa.Store.Contacts.GetContact(ctx, address); err == nil && contact.FullName != "" {
				name = contact.FullName
				break
			}
		}
	}
	if name == "" {
		name = addresses[0].String()
	}
	return name + " (WhatsApp)"
}
