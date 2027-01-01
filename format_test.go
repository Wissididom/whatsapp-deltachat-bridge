package main

import "testing"

func TestParseOutgoing(t *testing.T) {
	tests := []struct {
		name    string
		text    string
		jid     string
		body    string
		wantErr bool
	}{
		{"phone number", "491234 hello there", "491234@s.whatsapp.net", "hello there", false},
		{"full address", "98765@lid hello", "98765@lid", "hello", false},
		{"group", "1203630@g.us  hello\nworld ", "1203630@g.us", "hello\nworld", false},
		{"line break", "491234\nhello world", "491234@s.whatsapp.net", "hello world", false},
		{"leading plus", "+491234 hello", "491234@s.whatsapp.net", "hello", false},
		{"no text", "491234", "491234@s.whatsapp.net", "", false},
		{"only trailing space", "491234 ", "491234@s.whatsapp.net", "", false},
		{"empty", "", "", "", true},
		{"no recipient", "hello there", "", "", true},
		{"empty user", "@s.whatsapp.net hello", "", "", true},
		{"empty server", "491234@ hello", "", "", true},
		{"invalid address", "1.2.3@s.whatsapp.net hello", "", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jid, body, err := parseOutgoing(tt.text)
			if (err != nil) != tt.wantErr {
				t.Fatalf("unexpected error: %v", err)
			}
			if err == nil && (jid.String() != tt.jid || body != tt.body) {
				t.Errorf("got (%q, %q), want (%q, %q)", jid, body, tt.jid, tt.body)
			}
		})
	}
}
