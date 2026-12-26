package mcp

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"
)

// Run serves s over stdio when the first argument is "stdio", else over HTTP
// on MCP_LISTEN_ADDR (default def; loopback only by design).
func Run(s *Server, def string) {
	log.SetFlags(0)
	if stdioMode() {
		if err := s.ServeStdio(context.Background(), os.Stdin, os.Stdout); err != nil {
			log.Fatal(err)
		}
		return
	}
	if len(os.Args) > 1 {
		log.Fatalf("unknown argument %q (\"stdio\", or none to serve HTTP)", os.Args[1])
	}
	addr := os.Getenv("MCP_LISTEN_ADDR")
	if addr == "" {
		addr = def
	}
	srv := &http.Server{
		Addr: addr, Handler: s.Handler(),
		ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second,
		WriteTimeout: 90 * time.Second, IdleTimeout: 120 * time.Second,
		ErrorLog: log.New(os.Stderr, "", 0),
	}
	log.Printf("%s %s listening on %s (public=%v)", s.Name, s.Version, addr, PublicMode())
	log.Fatal(srv.ListenAndServe())
}

func stdioMode() bool { return len(os.Args) > 1 && os.Args[1] == "stdio" }

// PublicMode turns the egress guard on: with MCP_PUBLIC=1, and in stdio mode
// unless a proxy is set (the guard ignores proxies), so that a URL from
// third-party data can't reach the user's own network.
func PublicMode() bool {
	if os.Getenv("MCP_PUBLIC") == "1" {
		return true
	}
	for _, k := range []string{"HTTPS_PROXY", "https_proxy"} {
		if os.Getenv(k) != "" {
			return false
		}
	}
	return stdioMode()
}
