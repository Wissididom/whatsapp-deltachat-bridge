package main

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/chatmail/rpc-client-go/v2/deltachat"
)

// fakeTransport answers RPC calls with fixed JSON results or errors.
type fakeTransport struct {
	results map[string]string
	calls   []string
}

func (f *fakeTransport) Call(ctx context.Context, method string, params ...any) error {
	return f.CallResult(ctx, nil, method, params...)
}

func (f *fakeTransport) CallResult(_ context.Context, result any, method string, _ ...any) error {
	f.calls = append(f.calls, method)
	value, ok := f.results[method]
	if !ok {
		return errors.New(method + " failed")
	}
	if result == nil {
		return nil
	}
	return json.Unmarshal([]byte(value), result)
}

func TestGetAccount(t *testing.T) {
	tests := []struct {
		name    string
		results map[string]string
		want    uint32
		wantErr bool
		calls   int
	}{
		{"existing account", map[string]string{"get_all_account_ids": "[3, 4]"}, 3, false, 1},
		{"new account", map[string]string{"get_all_account_ids": "[]", "add_account": "1"}, 1, false, 2},
		{"listing fails", map[string]string{"add_account": "1"}, 0, true, 1},
		{"creating fails", map[string]string{"get_all_account_ids": "[]"}, 0, true, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transport := &fakeTransport{results: tt.results}
			got, err := getAccount(&deltachat.Rpc{Context: context.Background(), Transport: transport})
			if got != tt.want || (err != nil) != tt.wantErr {
				t.Errorf("got (%d, %v), want %d, error: %t", got, err, tt.want, tt.wantErr)
			}
			if len(transport.calls) != tt.calls {
				t.Errorf("unexpected RPC calls: %v", transport.calls)
			}
		})
	}
}
