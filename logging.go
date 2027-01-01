package main

import (
	"log"
	"slices"
	"strings"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// Log level of the WhatsApp client and its database: DEBUG, INFO, WARN or ERROR.
const waLogLevelEnv = "WHATSAPP_LOG_LEVEL"

const defaultWaLogLevel = "INFO"

func parseLogLevel(value string) string {
	switch level := strings.ToUpper(strings.TrimSpace(value)); level {
	case "DEBUG", "INFO", "WARN", "ERROR":
		return level
	case "":
		return defaultWaLogLevel
	default:
		log.Printf("WARNING: unknown %s %q, using %s", waLogLevelEnv, value, defaultWaLogLevel)
		return defaultWaLogLevel
	}
}

// messageTypes returns the names of the fields set in msg, without their
// contents, so that unsupported messages can be logged safely.
func messageTypes(msg *waE2E.Message) []string {
	var names []string
	msg.ProtoReflect().Range(func(field protoreflect.FieldDescriptor, _ protoreflect.Value) bool {
		switch name := string(field.Name()); name {
		case "messageContextInfo", "senderKeyDistributionMessage":
			// Protocol metadata that accompanies other messages
		default:
			names = append(names, name)
		}
		return true
	})
	return names
}

// isContent reports whether any of the message types is something a user wrote
// or shared, as opposed to changes to other messages and technical messages.
func isContent(messageTypes []string) bool {
	return slices.ContainsFunc(messageTypes, func(name string) bool {
		switch name {
		case "protocolMessage", "reactionMessage", "encReactionMessage", "pollUpdateMessage",
			"pinInChatMessage", "keepInChatMessage", "albumMessage", "deviceSentMessage",
			"fastRatchetKeySenderKeyDistributionMessage", "messageHistoryBundle",
			"messageHistoryNotice", "stickerSyncRmrMessage", "secretEncryptedMessage",
			"associatedChildMessage", "encEventResponseMessage", "pollAddOptionMessage",
			"limitSharingMessage", "groupRootKeyShare", "rootSecretDistributeMessage":
			return false
		}
		return true
	})
}
