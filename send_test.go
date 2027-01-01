package main

import (
	"context"
	"errors"
	"testing"

	"github.com/chatmail/rpc-client-go/v2/deltachat"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store"
)

// sendRecorder records the parameters of the last RPC call.
type sendRecorder struct {
	method string
	params []any
}

func (r *sendRecorder) Call(_ context.Context, method string, params ...any) error {
	r.method, r.params = method, params
	return nil
}

func (r *sendRecorder) CallResult(ctx context.Context, _ any, method string, params ...any) error {
	return r.Call(ctx, method, params...)
}

func TestSendToWhatsAppErrors(t *testing.T) {
	client := whatsmeow.NewClient(&store.Device{}, nil)
	if err := sendToWhatsApp(context.Background(), client, "hello there"); !errors.Is(err, errUsage) {
		t.Errorf("missing recipient: got %v", err)
	}
	if err := sendToWhatsApp(context.Background(), client, "491234 hello"); err == nil {
		t.Error("sending without a WhatsApp login should fail")
	}
}

func TestReplyWithError(t *testing.T) {
	recorder := &sendRecorder{}
	rpc := &deltachat.Rpc{Context: context.Background(), Transport: recorder}
	replyWithError(rpc, 2, deltachat.Message{Id: 30, ChatId: 12}, errors.New("no connection"))

	if recorder.method != "send_msg" || len(recorder.params) != 3 {
		t.Fatalf("unexpected call: %s %v", recorder.method, recorder.params)
	}
	data, ok := recorder.params[2].(deltachat.MessageData)
	if !ok || recorder.params[0] != uint32(2) || recorder.params[1] != uint32(12) {
		t.Fatalf("unexpected parameters: %v", recorder.params)
	}
	if *data.Text != "⚠️ Not sent to WhatsApp: no connection" || *data.QuotedMessageId != 30 {
		t.Errorf("unexpected reply: %q quoting %d", *data.Text, *data.QuotedMessageId)
	}
}
