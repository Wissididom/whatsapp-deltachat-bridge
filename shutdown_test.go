package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/chatmail/rpc-client-go/v2/deltachat"
)

// eventTransport accepts all calls. Waiting for events blocks until the call is
// cancelled, or fails immediately if the server is gone.
type eventTransport struct {
	serverGone bool
}

func (e eventTransport) Call(context.Context, string, ...any) error { return nil }

func (e eventTransport) CallResult(ctx context.Context, _ any, method string, _ ...any) error {
	if method != "get_next_event" {
		return nil
	}
	if e.serverGone {
		return errors.New("server is gone")
	}
	<-ctx.Done()
	return ctx.Err()
}

func TestBridgeStops(t *testing.T) {
	for _, serverGone := range []bool{false, true} {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		bot := deltachat.NewBot(&deltachat.Rpc{
			Context:   context.Background(),
			Transport: eventTransport{serverGone: serverGone},
		})
		done := make(chan error, 1)
		go func() { done <- (&bridge{rpc: bot.Rpc, accId: 1}).run(ctx, bot) }()
		if !serverGone {
			cancel()
		}
		select {
		case err := <-done:
			if (err != nil) != serverGone {
				t.Errorf("server gone: %t, got error %v", serverGone, err)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("server gone: %t, bot did not stop", serverGone)
		}
	}
}
