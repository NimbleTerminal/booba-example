//go:build !js

package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	tea "charm.land/bubbletea/v2"
	"nimbleterminal.dev/booba-example/internal/model"
	"nimbleterminal.dev/booba/serve"
)

func main() {
	listen := flag.String("listen", "127.0.0.1:8080", "listen address")
	flag.Parse()

	host, portStr, err := net.SplitHostPort(*listen)
	if err != nil {
		log.Fatalf("invalid listen address %q: %v", *listen, err)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		log.Fatalf("invalid port %q: %v", portStr, err)
	}

	cfg := serve.DefaultConfig()
	cfg.Host = host
	cfg.Port = port

	srv := serve.NewServer(cfg)

	handler := func(serve.Session) (tea.Model, []tea.ProgramOption) {
		return model.Model{}, nil
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := srv.Serve(ctx, handler); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server error: %v", err)
	}
}
