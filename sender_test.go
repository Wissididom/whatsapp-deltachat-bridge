package main

import (
	"testing"

	"go.mau.fi/whatsmeow/types"
)

func TestSenderAddress(t *testing.T) {
	phone := types.JID{User: "491234", Device: 5, Server: types.DefaultUserServer}
	lid := types.JID{User: "98765", Device: 5, Server: types.HiddenUserServer}
	tests := []struct {
		name   string
		source types.MessageSource
		want   string
	}{
		{"phone number", types.MessageSource{Sender: phone}, "491234@s.whatsapp.net"},
		{"phone number with LID", types.MessageSource{Sender: phone, SenderAlt: lid}, "491234@s.whatsapp.net"},
		{"LID with phone number", types.MessageSource{Sender: lid, SenderAlt: phone}, "491234@s.whatsapp.net"},
		{"LID only", types.MessageSource{Sender: lid}, "98765@lid"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := senderAddress(tt.source)
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
			if jid, err := types.ParseJID(got); err != nil || jid.String() != got {
				t.Errorf("%q cannot be used as a recipient: %v, %v", got, jid, err)
			}
		})
	}
}
