// vps-mcp gives Claude a few fixed controls over the VPS: status, container logs, restart and image rollback.
//
// It runs as two processes, so the one that faces the internet holds no power over Docker:
//
//	vps-mcp serve   the MCP server with its OAuth login, in an unprivileged container behind Nginx Proxy Manager
//	vps-mcp agent   a root service on the host that answers only the fixed requests in agent.go, on a unix socket,
//	                for the containers allowed in containers.json
package main

import (
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"context"
)

var version = "dev"

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var err error
	switch command := first(os.Args[1:]); command {
	case "serve":
		err = runServe(ctx)
	case "agent":
		err = runAgent(ctx)
	case "version":
		fmt.Println(version)
	default:
		err = fmt.Errorf("unknown command %q, use serve, agent or version", command)
	}
	if err != nil {
		slog.Error("vps-mcp stopped", "err", err)
		os.Exit(1)
	}
}

func first(args []string) string {
	if len(args) == 0 {
		return ""
	}
	return args[0]
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
