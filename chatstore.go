package main

import (
	"context"
	"database/sql"
	"errors"

	"go.mau.fi/whatsmeow/types"
)

// chatStore remembers which Delta Chat group belongs to which WhatsApp chat.
type chatStore struct {
	db *sql.DB
}

func openChatStore(ctx context.Context, path string) (*chatStore, error) {
	db, err := sql.Open("sqlite3", "file:"+path+"?_busy_timeout=5000")
	if err != nil {
		return nil, err
	}
	_, err = db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS chats (
		account_id INTEGER NOT NULL,
		wa_chat    TEXT NOT NULL,
		dc_chat_id INTEGER NOT NULL,
		PRIMARY KEY (account_id, wa_chat),
		UNIQUE (account_id, dc_chat_id)
	)`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &chatStore{db: db}, nil
}

func (s *chatStore) Close() error {
	return s.db.Close()
}

// group returns the Delta Chat group of a WhatsApp chat, or 0 if there is none.
func (s *chatStore) group(accId uint32, waChat types.JID) (uint32, error) {
	var chatId uint32
	err := s.db.QueryRow("SELECT dc_chat_id FROM chats WHERE account_id = ? AND wa_chat = ?", accId, waChat.String()).Scan(&chatId)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return chatId, err
}

// waChat returns the WhatsApp chat of a Delta Chat group, or an empty JID if the
// chat is not linked to one.
func (s *chatStore) waChat(accId, chatId uint32) (types.JID, error) {
	var address string
	err := s.db.QueryRow("SELECT wa_chat FROM chats WHERE account_id = ? AND dc_chat_id = ?", accId, chatId).Scan(&address)
	if errors.Is(err, sql.ErrNoRows) {
		return types.JID{}, nil
	} else if err != nil {
		return types.JID{}, err
	}
	return types.ParseJID(address)
}

// link connects a WhatsApp chat and a Delta Chat group, replacing any previous
// links of either one.
func (s *chatStore) link(accId uint32, waChat types.JID, chatId uint32) error {
	_, err := s.db.Exec("INSERT OR REPLACE INTO chats (account_id, wa_chat, dc_chat_id) VALUES (?, ?, ?)", accId, waChat.String(), chatId)
	return err
}
