package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/chatmail/rpc-client-go/v2/deltachat"
	_ "github.com/mattn/go-sqlite3"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

// chatServer is a minimal in-memory Delta Chat server.
type chatServer struct {
	contacts []deltachat.Contact
	groups   map[uint32]*deltachat.FullChat
	sent     map[uint32][]deltachat.MessageData
	failing  string // Method that returns an error
}

func (s *chatServer) Call(ctx context.Context, method string, params ...any) error {
	return s.CallResult(ctx, nil, method, params...)
}

func (s *chatServer) CallResult(_ context.Context, result any, method string, params ...any) error {
	if method == s.failing {
		return errors.New(method + " failed")
	}
	var value any
	switch method {
	case "get_contacts":
		value = s.contacts
	case "create_group_chat":
		id := uint32(100 + len(s.groups))
		s.groups[id] = &deltachat.FullChat{Id: id, Name: params[1].(string), ChatType: deltachat.ChatTypeGroup, SelfInGroup: true, ContactIds: []uint32{deltachat.ContactSelf}}
		value = id
	case "get_full_chat_by_id":
		value = s.groups[params[1].(uint32)]
	case "add_contact_to_chat":
		group := s.groups[params[1].(uint32)]
		group.ContactIds = append(group.ContactIds, params[2].(uint32))
	case "remove_contact_from_chat":
		group := s.groups[params[1].(uint32)]
		group.ContactIds = slices.DeleteFunc(group.ContactIds, func(id uint32) bool { return id == params[2].(uint32) })
	case "delete_chat":
		delete(s.groups, params[1].(uint32))
	case "send_msg":
		chatId := params[1].(uint32)
		s.sent[chatId] = append(s.sent[chatId], params[2].(deltachat.MessageData))
		value = 1
	default:
		return fmt.Errorf("unexpected call: %s", method)
	}
	if result == nil || value == nil {
		return nil
	}
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, result)
}

func contact(id uint32, address string) deltachat.Contact {
	return deltachat.Contact{Id: id, Address: address, IsKeyContact: true, E2eeAvail: true}
}

func newTestBridge(t *testing.T) (*bridge, *chatServer) {
	t.Helper()
	chats, err := openChatStore(context.Background(), filepath.Join(t.TempDir(), "bridge.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { chats.Close() })
	unencrypted := contact(13, "me@example.org")
	unencrypted.IsKeyContact = false
	server := &chatServer{
		contacts: []deltachat.Contact{contact(11, "me@example.org"), contact(12, "other@example.org"), unencrypted},
		groups:   make(map[uint32]*deltachat.FullChat),
		sent:     make(map[uint32][]deltachat.MessageData),
	}
	return &bridge{
		rpc:            &deltachat.Rpc{Context: context.Background(), Transport: server},
		accId:          1,
		wa:             whatsmeow.NewClient(store.NoopDevice, nil),
		chats:          chats,
		allowedSenders: parseAllowedSenders("me@example.org"),
	}, server
}

var (
	alicePhone = types.NewJID("491234", types.DefaultUserServer)
	aliceLid   = types.NewJID("98765", types.HiddenUserServer)
	familyChat = types.NewJID("1203630", types.GroupServer)
)

func mustGroup(t *testing.T, b *bridge, addresses ...types.JID) uint32 {
	t.Helper()
	id, err := b.groupFor(addresses, func() string { return "name" })
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestGroupForReusesGroups(t *testing.T) {
	b, server := newTestBridge(t)
	alice := mustGroup(t, b, aliceLid)
	if family := mustGroup(t, b, familyChat); family == alice {
		t.Error("different chats share a group")
	}
	// The phone number becomes known later
	if got := mustGroup(t, b, alicePhone, aliceLid); got != alice {
		t.Errorf("got group %d, want %d", got, alice)
	}
	if got := mustGroup(t, b, alicePhone); got != alice {
		t.Errorf("link was not moved to the phone number, got group %d", got)
	}
	if len(server.groups) != 2 {
		t.Errorf("got %d groups, want 2", len(server.groups))
	}
	if jid, err := b.chats.waChat(1, alice); err != nil || jid != alicePhone {
		t.Errorf("got WhatsApp chat %v, %v", jid, err)
	}
}

func TestGroupForMembers(t *testing.T) {
	b, server := newTestBridge(t)
	id := mustGroup(t, b, alicePhone)
	if got := server.groups[id].ContactIds; !slices.Equal(got, []uint32{1, 11}) {
		t.Errorf("new group has members %v", got)
	}

	b.allowedSenders = parseAllowedSenders("other@example.org")
	mustGroup(t, b, alicePhone)
	if got := server.groups[id].ContactIds; !slices.Equal(got, []uint32{1, 12}) {
		t.Errorf("after changing the allowed senders, the group has members %v", got)
	}

	// Without a way to remove the contact, nothing may be sent to the group
	b.allowedSenders = parseAllowedSenders("me@example.org")
	server.failing = "remove_contact_from_chat"
	if _, err := b.groupFor([]types.JID{alicePhone}, nil); err == nil {
		t.Error("group with a disallowed member was accepted")
	}

	b.allowedSenders = nil
	if _, err := b.groupFor([]types.JID{familyChat}, nil); !errors.Is(err, errNoMembers) {
		t.Errorf("without allowed senders: got %v", err)
	}
}

func TestGroupForReplacesLeftGroup(t *testing.T) {
	b, server := newTestBridge(t)
	old := mustGroup(t, b, alicePhone)
	server.groups[old].SelfInGroup = false
	id := mustGroup(t, b, alicePhone)
	if id == old {
		t.Fatal("group without the bot was reused")
	}
	if jid, err := b.chats.waChat(1, old); err != nil || !jid.IsEmpty() {
		t.Errorf("old group is still linked: %v, %v", jid, err)
	}
}

func TestGroupForCleansUpFailedGroup(t *testing.T) {
	b, server := newTestBridge(t)
	server.failing = "add_contact_to_chat"
	if _, err := b.groupFor([]types.JID{alicePhone}, func() string { return "name" }); err == nil {
		t.Error("expected an error")
	}
	if id, err := b.chats.group(1, alicePhone); id != 0 || err != nil || len(server.groups) != 0 {
		t.Errorf("unfinished group was kept: %d, %v, %v", id, err, server.groups)
	}
}

func TestForwardAndReply(t *testing.T) {
	b, server := newTestBridge(t)
	event := func(chat types.JID, text string) *events.Message {
		return &events.Message{
			Info: types.MessageInfo{
				MessageSource: types.MessageSource{Chat: chat, Sender: alicePhone},
				PushName:      "Alice",
			},
			Message: &waE2E.Message{Conversation: proto.String(text)},
		}
	}
	b.handleWhatsAppEvent(event(types.StatusBroadcastJID, "status"))
	if len(server.groups) != 0 {
		t.Fatal("status update was forwarded")
	}
	b.handleWhatsAppEvent(event(alicePhone, "hi"))
	id, err := b.chats.group(1, alicePhone)
	if err != nil || len(server.sent[id]) != 1 {
		t.Fatalf("message was not forwarded: %v, %v", err, server.sent)
	}
	if name := server.groups[id].Name; name != "Alice (WhatsApp)" {
		t.Errorf("unexpected group name %q", name)
	}
	sent := server.sent[id][0]
	if *sent.Text != "hi" || *sent.OverrideSenderName != "Alice (491234@s.whatsapp.net)" {
		t.Errorf("unexpected message: %q from %q", *sent.Text, *sent.OverrideSenderName)
	}

	// Sending itself fails because the client is not connected
	file := filepath.Join(t.TempDir(), "missing.jpg")
	tests := []struct {
		name string
		msg  deltachat.Message
		want error
	}{
		{"reply in linked group", deltachat.Message{ChatId: id, Text: "hello there"}, whatsmeow.ErrNotLoggedIn},
		{"recipient in other chat", deltachat.Message{ChatId: 5, Text: "491234 hello"}, whatsmeow.ErrNotLoggedIn},
		{"no recipient in other chat", deltachat.Message{ChatId: 5, Text: "hello there"}, errUsage},
		{"recipient without text", deltachat.Message{ChatId: 5, Text: "491234"}, errUsage},
		{"file in linked group", deltachat.Message{ChatId: id, File: &file}, os.ErrNotExist},
		{"file with recipient", deltachat.Message{ChatId: 5, Text: "491234", File: &file}, os.ErrNotExist},
		{"file without recipient", deltachat.Message{ChatId: 5, File: &file}, errUsage},
		{"empty", deltachat.Message{ChatId: id}, errUnsupported},
		{"call", deltachat.Message{ChatId: id, Text: "Incoming call", ViewType: deltachat.ViewtypeCall}, errUnsupported},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := b.relayToWhatsApp(context.Background(), tt.msg); !errors.Is(err, tt.want) {
				t.Errorf("got %v, want %v", err, tt.want)
			}
		})
	}
}
