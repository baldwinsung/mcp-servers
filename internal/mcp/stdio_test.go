package mcp

import (
	"context"
	"strings"
	"testing"
)

func TestServeStdio(t *testing.T) {
	s := &Server{Name: "t", Version: "1", Logf: func(string, ...any) {}, Tools: []Tool{{
		Name: "hi", Handler: func(context.Context, Args) (any, error) { return "hello", nil },
	}}}
	in := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		``,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"hi"}}`,
		`nonsense`,
		`{"jsonrpc":"2.0","id":3,"method":"nope"}`,
	}, "\n")
	var out strings.Builder
	if err := s.ServeStdio(context.Background(), strings.NewReader(in), &out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 4 {
		t.Fatalf("want 4 replies (none for the notification), got %d: %s", len(lines), out.String())
	}
	for i, want := range []string{`"protocolVersion"`, `hello`, `-32700`, `-32601`} {
		if !strings.Contains(lines[i], want) {
			t.Errorf("reply %d: want %s in %s", i, want, lines[i])
		}
	}
}
