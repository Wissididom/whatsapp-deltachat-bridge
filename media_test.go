package main

import (
	"strings"
	"testing"

	"github.com/chatmail/rpc-client-go/v2/deltachat"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

func TestMessageMedia(t *testing.T) {
	tests := []struct {
		name     string
		msg      *waE2E.Message
		viewtype deltachat.Viewtype
		ext      string
		fileName string
		caption  string
	}{
		{"image", &waE2E.Message{ImageMessage: &waE2E.ImageMessage{Mimetype: proto.String("image/jpeg"), Caption: proto.String("hi")}}, deltachat.ViewtypeImage, ".jpg", "", "hi"},
		{"video", &waE2E.Message{VideoMessage: &waE2E.VideoMessage{Mimetype: proto.String("video/mp4"), Caption: proto.String("hi")}}, deltachat.ViewtypeVideo, ".mp4", "", "hi"},
		{"round video", &waE2E.Message{PtvMessage: &waE2E.VideoMessage{Mimetype: proto.String("video/mp4")}}, deltachat.ViewtypeVideo, ".mp4", "", ""},
		{"audio", &waE2E.Message{AudioMessage: &waE2E.AudioMessage{Mimetype: proto.String("audio/mpeg")}}, deltachat.ViewtypeAudio, ".mp3", "", ""},
		{"voice", &waE2E.Message{AudioMessage: &waE2E.AudioMessage{Mimetype: proto.String("audio/ogg; codecs=opus"), PTT: proto.Bool(true)}}, deltachat.ViewtypeVoice, ".ogg", "", ""},
		{"document", &waE2E.Message{DocumentMessage: &waE2E.DocumentMessage{Mimetype: proto.String("application/pdf"), FileName: proto.String("a.pdf"), Caption: proto.String("hi")}}, deltachat.ViewtypeFile, ".pdf", "a.pdf", "hi"},
		{"sticker", &waE2E.Message{StickerMessage: &waE2E.StickerMessage{Mimetype: proto.String("image/webp")}}, deltachat.ViewtypeSticker, ".webp", "", ""},
		{"animated sticker", &waE2E.Message{StickerMessage: &waE2E.StickerMessage{Mimetype: proto.String("application/was")}}, deltachat.ViewtypeFile, ".bin", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			media := messageMedia(tt.msg)
			if media == nil {
				t.Fatal("no media found")
			}
			if ext := extensionFromMime(media.mimeType); media.viewtype != tt.viewtype || ext != tt.ext || media.fileName != tt.fileName || media.caption != tt.caption {
				t.Errorf("unexpected media: %+v, extension %s", media, ext)
			}
			if whatsmeow.GetMediaType(media.DownloadableMessage) == "" {
				t.Error("media can't be downloaded")
			}
		})
	}
	if messageMedia(&waE2E.Message{Conversation: proto.String("hi")}) != nil {
		t.Error("text message has media")
	}
}

func TestPlaceholders(t *testing.T) {
	b, server := newTestBridge(t)
	tests := []struct {
		name string
		msg  *waE2E.Message
		want string // Prefix, or empty if nothing should be sent
	}{
		{"location", &waE2E.Message{LocationMessage: &waE2E.LocationMessage{}}, "[Unsupported WhatsApp message: locationMessage]"},
		{"reaction", &waE2E.Message{ReactionMessage: &waE2E.ReactionMessage{}}, ""},
		{"too large", &waE2E.Message{VideoMessage: &waE2E.VideoMessage{FileLength: proto.Uint64(50_000_000), Caption: proto.String("look")}}, "[Could not forward video: file is too large (50 MB)]\n\nlook"},
		{"failed download", &waE2E.Message{AudioMessage: &waE2E.AudioMessage{}}, "[Could not forward audio: "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clear(server.sent)
			b.handleWhatsAppEvent(&events.Message{
				Info:    types.MessageInfo{MessageSource: types.MessageSource{Chat: alicePhone, Sender: alicePhone}},
				Message: tt.msg,
			})
			var got []string
			for _, messages := range server.sent {
				for _, message := range messages {
					got = append(got, *message.Text)
				}
			}
			if tt.want == "" {
				if len(got) != 0 {
					t.Errorf("unexpected messages: %q", got)
				}
			} else if len(got) != 1 || !strings.HasPrefix(got[0], tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestOutgoingMedia(t *testing.T) {
	upload := whatsmeow.UploadResponse{URL: "url", DirectPath: "path", MediaKey: []byte{1}, FileEncSHA256: []byte{2}, FileSHA256: []byte{3}, FileLength: 4}
	tests := []struct {
		name     string
		viewtype deltachat.Viewtype
		mimeType string
		field    string
		sentMime string
		voice    bool
	}{
		{"photo", deltachat.ViewtypeImage, "image/jpeg", "imageMessage", "image/jpeg", false},
		{"photo as file", deltachat.ViewtypeFile, "image/jpeg", "documentMessage", "image/jpeg", false},
		{"gif", deltachat.ViewtypeGif, "image/gif", "documentMessage", "image/gif", false},
		{"video", deltachat.ViewtypeVideo, "video/mp4", "videoMessage", "video/mp4", false},
		{"voice", deltachat.ViewtypeVoice, "audio/m4a", "audioMessage", "audio/mp4", true},
		{"music", deltachat.ViewtypeAudio, "audio/mpeg", "audioMessage", "audio/mpeg", false},
		{"unknown", deltachat.ViewtypeFile, "", "documentMessage", "application/octet-stream", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fileName := "name.ext"
			msg := deltachat.Message{ViewType: tt.viewtype, FileMime: &tt.mimeType, FileName: &fileName, Duration: 2500, DimensionsWidth: 640}
			mediaType, mimeType := outgoingMediaType(msg)
			result := mediaMessage(msg, mediaType, mimeType, upload, "caption")
			if got := messageTypes(result); len(got) != 1 || got[0] != tt.field || mimeType != tt.sentMime {
				t.Fatalf("got %v with type %q", got, mimeType)
			}
			media := messageMedia(result)
			if whatsmeow.GetMediaType(media.DownloadableMessage) != mediaType || media.GetDirectPath() != "path" || len(media.GetMediaKey()) != 1 || media.size != 4 {
				t.Errorf("upload details are missing: %+v", media)
			}
			if audio := result.GetAudioMessage(); audio != nil {
				if audio.GetPTT() != tt.voice || audio.GetSeconds() != 2 {
					t.Errorf("unexpected audio: %v", audio)
				}
			} else if media.caption != "caption" {
				t.Errorf("got caption %q", media.caption)
			}
		})
	}
}
