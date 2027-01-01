package main

import (
	"context"
	"log"
	"os"
	"strings"

	"github.com/chatmail/rpc-client-go/v2/deltachat"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types/events"
)

var waClient *whatsmeow.Client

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

func waEventHandler(evt any) {
	switch v := evt.(type) {
	case *events.Message:
		if v.Info.IsFromMe {
			break
		}
		senderName := v.Info.PushName
		senderId := senderAddress(v.Info.MessageSource)
		chatId := v.Info.Chat
		// https://github.com/tulir/whatsmeow/blob/089932318bc2/proto/waE2E/WAWebProtobufsE2E.pb.go#L10365
		conversation := messageText(v.Message)
		if conversation != "" {
			text := formatForwarded(senderName, senderId, chatId, conversation)
			reply := deltachat.MessageData{Text: &text}
			if _, err := dcBot.Rpc.SendMsg(
				1,  //AccountId
				10, //ChatId
				reply,
			); err != nil {
				log.Printf("ERROR: %v", err)
			}
		}
		imageMessage := v.Message.GetImageMessage()
		if imageMessage != nil {
			caption := imageMessage.GetCaption()
			mimeType := imageMessage.GetMimetype()
			ext := extensionFromMime(mimeType)
			//width := imageMessage.GetWidth()
			//height := imageMessage.GetHeight()
			data, err := waClient.Download(context.Background(), imageMessage)
			if err == nil {
				text := formatForwarded(senderName, senderId, chatId, caption)
				tmpFile, err := os.CreateTemp("", "wa-image-*"+ext)
				if err == nil {
					defer os.Remove(tmpFile.Name())
					_, err = tmpFile.Write(data)
					tmpFile.Close()
					if err == nil {
						filePath := tmpFile.Name()
						reply := deltachat.MessageData{
							Text: &text,
							File: &filePath,
						}
						if _, err := dcBot.Rpc.SendMsg(
							1,  //AccountId
							10, //ChatId
							reply,
						); err != nil {
							log.Printf("ERROR: %v", err)
						}
					}
				} else {
					log.Printf("ERROR: %v", err)
				}
			} else {
				log.Printf("ERROR: %v", err)
			}
		}
		if conversation == "" && imageMessage == nil {
			if types := messageTypes(v.Message); len(types) > 0 {
				log.Printf("Not forwarding unsupported WhatsApp message: %s", strings.Join(types, ", "))
			}
		}
	}
}
