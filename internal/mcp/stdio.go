package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
)

// ServeStdio speaks MCP over stdio (one JSON-RPC message per line) until in
// closes, for clients that start the server themselves. Logs go to stderr.
func (s *Server) ServeStdio(ctx context.Context, in io.Reader, out io.Writer) error {
	s.init()
	enc := json.NewEncoder(out)
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 4<<10), maxBody)
	reply := func(id json.RawMessage, key string, v any) error {
		if len(id) == 0 {
			id = json.RawMessage("null")
		}
		return enc.Encode(map[string]any{"jsonrpc": "2.0", "id": id, key: v})
	}
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		var m rpcIn
		if err := json.Unmarshal(line, &m); err != nil {
			if err := reply(nil, "error", map[string]any{"code": -32700, "message": "parse error"}); err != nil {
				return err
			}
			continue
		}
		if len(m.ID) == 0 { // notification
			continue
		}
		res, code, msg := s.dispatch(ctx, m)
		var err error
		if code != 0 {
			err = reply(m.ID, "error", map[string]any{"code": code, "message": msg})
		} else {
			err = reply(m.ID, "result", res)
		}
		if err != nil {
			return err
		}
	}
	return sc.Err()
}
