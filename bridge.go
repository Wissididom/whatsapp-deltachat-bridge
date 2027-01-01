package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"slices"
	"strings"
	"sync"

	"github.com/chatmail/rpc-client-go/v2/deltachat"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
)

var (
	errNoMembers   = errors.New("no allowed sender is known yet, open the invite link with an address listed in " + allowedSendersEnv)
	errUnsupported = errors.New("this type of message is not supported")
)

// bridge connects one Delta Chat account with one WhatsApp account.
type bridge struct {
	rpc            *deltachat.Rpc
	accId          uint32
	wa             *whatsmeow.Client
	chats          *chatStore
	allowedSenders map[string]bool

	groupMutex sync.Mutex // Prevents creating two groups for the same chat
}

// allowedContacts returns the IDs of all contacts that belong to allowed senders.
func (b *bridge) allowedContacts() ([]uint32, error) {
	contacts, err := b.rpc.GetContacts(b.accId, 0, nil)
	if err != nil {
		return nil, err
	}
	var ids []uint32
	for _, contact := range contacts {
		if contact.Id > deltachat.ContactLastSpecial && contact.E2eeAvail && isAllowedContact(b.allowedSenders, contact) {
			ids = append(ids, contact.Id)
		}
	}
	return ids, nil
}

// groupFor returns the Delta Chat group of a WhatsApp chat and creates it if
// necessary. A chat can have several addresses; the preferred one comes first.
// Exactly the allowed senders are members of the returned group.
func (b *bridge) groupFor(addresses []types.JID, name func() string) (uint32, error) {
	b.groupMutex.Lock()
	defer b.groupMutex.Unlock()

	members, err := b.allowedContacts()
	if err != nil {
		return 0, fmt.Errorf("could not load contacts: %w", err)
	}
	if len(members) == 0 {
		return 0, errNoMembers
	}

	for i, address := range addresses {
		chatId, err := b.chats.group(b.accId, address)
		if err != nil {
			return 0, fmt.Errorf("could not look up group: %w", err)
		}
		if chatId == 0 {
			continue
		}
		chat, err := b.rpc.GetFullChatById(b.accId, chatId)
		if err != nil {
			return 0, fmt.Errorf("could not load group %d: %w", chatId, err)
		}
		if !chat.SelfInGroup {
			continue // The bot was removed, so a new group is needed
		}
		if err := b.syncMembers(chat, members); err != nil {
			return 0, fmt.Errorf("could not update members of group %d: %w", chatId, err)
		}
		if i > 0 {
			if err := b.chats.link(b.accId, addresses[0], chatId); err != nil {
				return 0, fmt.Errorf("could not save group: %w", err)
			}
		}
		return chatId, nil
	}
	return b.createGroup(addresses[0], name(), members)
}

func (b *bridge) createGroup(address types.JID, name string, members []uint32) (uint32, error) {
	chatId, err := b.rpc.CreateGroupChat(b.accId, name, false)
	if err != nil {
		return 0, fmt.Errorf("could not create group: %w", err)
	}
	for _, member := range members {
		if err = b.rpc.AddContactToChat(b.accId, chatId, member); err != nil {
			break
		}
	}
	if err == nil {
		err = b.chats.link(b.accId, address, chatId)
	}
	if err != nil {
		if deleteErr := b.rpc.DeleteChat(b.accId, chatId); deleteErr != nil {
			log.Printf("WARNING: could not delete unfinished group %d: %v", chatId, deleteErr)
		}
		return 0, fmt.Errorf("could not set up group: %w", err)
	}
	return chatId, nil
}

// syncMembers makes sure that only the given contacts can read the group.
func (b *bridge) syncMembers(chat deltachat.FullChat, members []uint32) error {
	for _, id := range chat.ContactIds {
		if id > deltachat.ContactLastSpecial && !slices.Contains(members, id) {
			if err := b.rpc.RemoveContactFromChat(b.accId, chat.Id, id); err != nil {
				return err
			}
		}
	}
	for _, id := range members {
		if !slices.Contains(chat.ContactIds, id) {
			if err := b.rpc.AddContactToChat(b.accId, chat.Id, id); err != nil {
				return err
			}
		}
	}
	return nil
}

// relayToWhatsApp sends a Delta Chat message to the WhatsApp chat linked to its
// group. In other chats, the message has to start with the recipient.
func (b *bridge) relayToWhatsApp(ctx context.Context, msg deltachat.Message) error {
	recipient, err := b.chats.waChat(b.accId, msg.ChatId)
	if err != nil {
		return fmt.Errorf("could not look up WhatsApp chat: %w", err)
	}
	body := strings.TrimSpace(msg.Text)
	if recipient.IsEmpty() {
		if recipient, body, err = parseOutgoing(msg.Text); err != nil {
			return err
		}
		if body == "" && msg.File == nil {
			return errUsage
		}
	}
	if msg.ViewType == deltachat.ViewtypeCall || (body == "" && msg.File == nil) {
		return errUnsupported
	}
	if msg.File == nil {
		return sendToWhatsApp(ctx, b.wa, recipient, textMessage(body))
	}

	media, err := b.uploadFile(ctx, msg, body)
	if err != nil {
		return err
	}
	if err := sendToWhatsApp(ctx, b.wa, recipient, media); err != nil {
		return err
	}
	if media.AudioMessage != nil && body != "" {
		if err := sendToWhatsApp(ctx, b.wa, recipient, textMessage(body)); err != nil {
			return fmt.Errorf("the audio was sent, but not its text: %w", err)
		}
	}
	return nil
}
