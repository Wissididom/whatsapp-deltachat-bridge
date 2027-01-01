package main

import (
	"fmt"

	"go.mau.fi/whatsmeow/types"
)

// userAddresses returns the distinct addresses of a user. The phone number
// comes before a hidden ID (LID).
func userAddresses(address, alternative types.JID) []types.JID {
	address, alternative = address.ToNonAD(), alternative.ToNonAD()
	if alternative.IsEmpty() || alternative == address {
		return []types.JID{address}
	}
	if address.Server == types.HiddenUserServer && alternative.Server == types.DefaultUserServer {
		return []types.JID{alternative, address}
	}
	return []types.JID{address, alternative}
}

// senderAddress returns the full address of a message's sender, usable as a
// recipient for replies.
func senderAddress(source types.MessageSource) string {
	return userAddresses(source.Sender, source.SenderAlt)[0].String()
}

// chatAddresses returns the addresses of the chat that an incoming message
// belongs to, preferred one first. Messages to broadcast lists belong to the
// direct chat with their sender.
func chatAddresses(source types.MessageSource) []types.JID {
	switch {
	case source.Chat.IsBroadcastList():
		return userAddresses(source.Sender, source.SenderAlt)
	case source.Chat.Server == types.DefaultUserServer, source.Chat.Server == types.HiddenUserServer:
		return userAddresses(source.Chat, source.SenderAlt)
	default:
		return []types.JID{source.Chat.ToNonAD()}
	}
}

// senderLabel returns the name shown for the sender of a forwarded message.
func senderLabel(name, address string) string {
	if name == "" {
		return address
	}
	return fmt.Sprintf("%s (%s)", name, address)
}
