package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/chatmail/rpc-client-go/v2/deltachat"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"google.golang.org/protobuf/proto"
)

// Largest file forwarded to Delta Chat. Same as the recommended maximum in
// Delta Chat core (RECOMMENDED_FILE_SIZE), as mail servers reject large messages.
const maxDeltaChatFileSize = 18 * 1024 * 1024

// incomingMedia describes the attachment of a WhatsApp message.
type incomingMedia struct {
	whatsmeow.DownloadableMessage
	kind     string // Shown to users
	viewtype deltachat.Viewtype
	mimeType string
	size     uint64
	fileName string // Empty if WhatsApp does not provide one
	caption  string
}

// messageMedia returns the attachment of a WhatsApp message, or nil.
func messageMedia(msg *waE2E.Message) *incomingMedia {
	if image := msg.GetImageMessage(); image != nil {
		return &incomingMedia{image, "image", deltachat.ViewtypeImage, image.GetMimetype(), image.GetFileLength(), "", image.GetCaption()}
	}
	video := msg.GetVideoMessage()
	if video == nil {
		video = msg.GetPtvMessage() // Round video message
	}
	if video != nil {
		return &incomingMedia{video, "video", deltachat.ViewtypeVideo, video.GetMimetype(), video.GetFileLength(), "", video.GetCaption()}
	}
	if audio := msg.GetAudioMessage(); audio != nil {
		media := &incomingMedia{audio, "audio", deltachat.ViewtypeAudio, audio.GetMimetype(), audio.GetFileLength(), "", ""}
		if audio.GetPTT() {
			media.kind, media.viewtype = "voice message", deltachat.ViewtypeVoice
		}
		return media
	}
	if document := msg.GetDocumentMessage(); document != nil {
		name := document.GetFileName()
		if name == "" {
			name = document.GetTitle()
		}
		return &incomingMedia{document, "document", deltachat.ViewtypeFile, document.GetMimetype(), document.GetFileLength(), name, document.GetCaption()}
	}
	if sticker := msg.GetStickerMessage(); sticker != nil {
		media := &incomingMedia{sticker, "sticker", deltachat.ViewtypeSticker, sticker.GetMimetype(), sticker.GetFileLength(), "", ""}
		if baseMimeType(media.mimeType) != "image/webp" {
			media.viewtype = deltachat.ViewtypeFile // Animation format that Delta Chat can't show
		}
		return media
	}
	return nil
}

// baseMimeType removes parameters such as "; codecs=opus".
func baseMimeType(mimeType string) string {
	mimeType, _, _ = strings.Cut(mimeType, ";")
	return strings.ToLower(strings.TrimSpace(mimeType))
}

func extensionFromMime(mimeType string) string {
	switch baseMimeType(mimeType) {
	case "image/jpeg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/gif":
		return ".gif"
	case "image/webp":
		return ".webp"
	case "video/mp4":
		return ".mp4"
	case "video/3gpp":
		return ".3gp"
	case "audio/ogg":
		return ".ogg"
	case "audio/mp4":
		return ".m4a"
	case "audio/aac":
		return ".aac"
	case "audio/mpeg":
		return ".mp3"
	case "audio/amr":
		return ".amr"
	case "application/pdf":
		return ".pdf"
	default:
		return ".bin"
	}
}

// download saves an attachment to a temporary file and returns its path.
func (b *bridge) download(ctx context.Context, media *incomingMedia) (string, error) {
	if media.size > maxDeltaChatFileSize {
		return "", fmt.Errorf("file is too large (%d MB)", media.size/1_000_000)
	}
	file, err := os.CreateTemp("", "wa-media-*"+extensionFromMime(media.mimeType))
	if err != nil {
		return "", err
	}
	err = b.wa.DownloadToFile(ctx, media.DownloadableMessage, file)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(file.Name())
		return "", err
	}
	return file.Name(), nil
}

// placeholder returns the text shown instead of content that can't be forwarded.
func placeholder(reason, caption string) string {
	text := "[" + reason + "]"
	if caption != "" {
		text += "\n\n" + caption
	}
	return text
}

// uploadFile uploads the attachment of a Delta Chat message to WhatsApp and
// returns the message to send, with body as its caption.
func (b *bridge) uploadFile(ctx context.Context, msg deltachat.Message, body string) (*waE2E.Message, error) {
	file, err := os.Open(*msg.File)
	if err != nil {
		return nil, fmt.Errorf("could not open attachment: %w", err)
	}
	defer file.Close()
	mediaType, mimeType := outgoingMediaType(msg)
	upload, err := b.wa.UploadReader(ctx, file, nil, mediaType)
	if err != nil {
		return nil, fmt.Errorf("could not upload attachment: %w", err)
	}
	return mediaMessage(msg, mediaType, mimeType, upload, body), nil
}

// outgoingMediaType decides how a Delta Chat attachment is sent to WhatsApp.
// Formats that WhatsApp can't show directly are sent as documents.
func outgoingMediaType(msg deltachat.Message) (whatsmeow.MediaType, string) {
	mimeType := "application/octet-stream"
	if msg.FileMime != nil && *msg.FileMime != "" {
		mimeType = baseMimeType(*msg.FileMime)
	}
	// Sent as a file on purpose, e.g. to avoid compression
	if msg.ViewType == deltachat.ViewtypeFile {
		return whatsmeow.MediaDocument, mimeType
	}
	switch mimeType {
	case "image/jpeg", "image/png":
		return whatsmeow.MediaImage, mimeType
	case "video/mp4", "video/3gpp":
		return whatsmeow.MediaVideo, mimeType
	case "audio/m4a", "audio/x-m4a":
		return whatsmeow.MediaAudio, "audio/mp4"
	case "audio/mp4", "audio/aac", "audio/mpeg", "audio/amr":
		return whatsmeow.MediaAudio, mimeType
	case "audio/ogg":
		return whatsmeow.MediaAudio, "audio/ogg; codecs=opus"
	default:
		return whatsmeow.MediaDocument, mimeType
	}
}

// mediaMessage builds the WhatsApp message for an uploaded attachment. Audio
// messages can't have a caption, so body is ignored for them.
func mediaMessage(msg deltachat.Message, mediaType whatsmeow.MediaType, mimeType string, upload whatsmeow.UploadResponse, body string) *waE2E.Message {
	var caption *string
	if body != "" {
		caption = &body
	}
	switch mediaType {
	case whatsmeow.MediaImage:
		return &waE2E.Message{ImageMessage: &waE2E.ImageMessage{
			Mimetype: &mimeType, Caption: caption,
			Width: positive(msg.DimensionsWidth), Height: positive(msg.DimensionsHeight),
			URL: &upload.URL, DirectPath: &upload.DirectPath, MediaKey: upload.MediaKey,
			FileEncSHA256: upload.FileEncSHA256, FileSHA256: upload.FileSHA256, FileLength: &upload.FileLength,
		}}
	case whatsmeow.MediaVideo:
		return &waE2E.Message{VideoMessage: &waE2E.VideoMessage{
			Mimetype: &mimeType, Caption: caption,
			Width: positive(msg.DimensionsWidth), Height: positive(msg.DimensionsHeight), Seconds: positive(msg.Duration / 1000),
			URL: &upload.URL, DirectPath: &upload.DirectPath, MediaKey: upload.MediaKey,
			FileEncSHA256: upload.FileEncSHA256, FileSHA256: upload.FileSHA256, FileLength: &upload.FileLength,
		}}
	case whatsmeow.MediaAudio:
		return &waE2E.Message{AudioMessage: &waE2E.AudioMessage{
			Mimetype: &mimeType, Seconds: positive(msg.Duration / 1000),
			PTT: proto.Bool(msg.ViewType == deltachat.ViewtypeVoice),
			URL: &upload.URL, DirectPath: &upload.DirectPath, MediaKey: upload.MediaKey,
			FileEncSHA256: upload.FileEncSHA256, FileSHA256: upload.FileSHA256, FileLength: &upload.FileLength,
		}}
	default:
		name := "file"
		if msg.FileName != nil && *msg.FileName != "" {
			name = *msg.FileName
		}
		return &waE2E.Message{DocumentMessage: &waE2E.DocumentMessage{
			Mimetype: &mimeType, Caption: caption, FileName: &name, Title: &name,
			URL: &upload.URL, DirectPath: &upload.DirectPath, MediaKey: upload.MediaKey,
			FileEncSHA256: upload.FileEncSHA256, FileSHA256: upload.FileSHA256, FileLength: &upload.FileLength,
		}}
	}
}

// positive returns value, or nil if it is unknown.
func positive(value int32) *uint32 {
	if value <= 0 {
		return nil
	}
	return proto.Uint32(uint32(value))
}
