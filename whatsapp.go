package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/chatmail/rpc-client-go/v2/deltachat"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

func extensionFromMime(mimeType string) string {
	switch mimeType {
	case "image/jpeg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/gif":
		return ".gif"
	case "image/webp":
		return ".webp"
	default:
		return ".bin"
	}
}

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
	image := msg.Message.GetImageMessage()
	if text == "" && image == nil {
		if types := messageTypes(msg.Message); len(types) > 0 {
			log.Printf("Not forwarding unsupported WhatsApp message: %s", strings.Join(types, ", "))
		}
		return nil
	}

	chatId, err := b.groupFor(b.chatAddresses(ctx, msg.Info.MessageSource), func() string {
		return b.groupName(ctx, msg.Info)
	})
	if err != nil {
		return err
	}
	sender := senderLabel(msg.Info.PushName, senderAddress(msg.Info.MessageSource))
	data := deltachat.MessageData{OverrideSenderName: &sender}
	if image != nil {
		path, err := b.downloadImage(ctx, image)
		if err != nil {
			return fmt.Errorf("could not download image: %w", err)
		}
		defer os.Remove(path)
		data.File = &path
		text = image.GetCaption()
	}
	data.Text = &text
	_, err = b.rpc.SendMsg(b.accId, chatId, data)
	return err
}

// downloadImage saves an image to a temporary file and returns its path.
func (b *bridge) downloadImage(ctx context.Context, image *waE2E.ImageMessage) (string, error) {
	data, err := b.wa.Download(ctx, image)
	if err != nil {
		return "", err
	}
	file, err := os.CreateTemp("", "wa-image-*"+extensionFromMime(image.GetMimetype()))
	if err != nil {
		return "", err
	}
	_, err = file.Write(data)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(file.Name())
		return "", err
	}
	return file.Name(), nil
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
