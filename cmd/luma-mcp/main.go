// Command luma-mcp serves the knowledge base to AI clients over MCP.
//
//	luma-mcp                     # stdio, one client on this machine, as MCP_AUDIENCE
//	luma-mcp -transport http     # Streamable HTTP at /mcp; the X-Api-Key header decides who asks
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"os/user"
	"syscall"
	"time"

	"luma-mcp/internal/apikey"
	"luma-mcp/internal/config"
	"luma-mcp/internal/core"
	"luma-mcp/internal/lumactx"
	"luma-mcp/internal/modules"
	"luma-mcp/internal/modules/servicecontext"
	"luma-mcp/internal/server"
	"luma-mcp/internal/store"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var version = "dev"

func main() {
	transport := flag.String("transport", "stdio", "stdio or http")
	flag.Parse()

	// stdout belongs to the stdio transport; all logs go to stderr.
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	if err := run(*transport, log); err != nil {
		log.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run(transport string, log *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if err := cfg.RequireDatabase(); err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	st, err := store.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer st.Close()

	source := servicecontext.NewSource(st, cfg.ContextServices, cfg.ReloadEvery, log)
	// Fail at start on a bad CONTEXT_SERVICES; an empty index only warns, so the
	// server can start before the first luma-index run.
	if _, err := source.Catalog(ctx); err != nil {
		var te *core.ToolError
		if errors.As(err, &te) {
			return err
		}
		log.Warn("knowledge index not loaded yet", "err", err)
	}

	all, err := modules.All(modules.Deps{Log: log, Knowledge: source})
	if err != nil {
		return err
	}
	builder, err := server.New(all, cfg.Modules, version, log)
	if err != nil {
		return err
	}

	switch transport {
	case "stdio":
		rc := core.RequestContext{Audience: cfg.StdioAudience, Person: osUser(), DefaultEnv: cfg.DefaultEnvFor(cfg.StdioAudience)}
		log.Info("serving", "transport", "stdio", "audience", rc.Audience)
		return builder.Build(rc).Run(ctx, &mcp.StdioTransport{})
	case "http":
		return serveHTTP(ctx, cfg, builder, log)
	default:
		return fmt.Errorf("unknown transport %q (want stdio or http)", transport)
	}
}

func serveHTTP(ctx context.Context, cfg config.Config, builder *server.Builder, log *slog.Logger) error {
	keys, err := apikey.New(cfg.UserAPIKey, cfg.DeveloperAPIKeys)
	if err != nil {
		return err
	}
	// A server per request, for who asks: no session is kept between requests.
	handler := mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
		caller, ok := apikey.FromContext(r.Context())
		if !ok {
			return nil
		}
		rc := core.RequestContext{
			Audience:   caller.Audience,
			Person:     caller.Person,
			Headers:    r.Header,
			DefaultEnv: cfg.DefaultEnvFor(caller.Audience),
		}
		// a user's business and environment: from the context Luma's backend signed, when the server verifies one
		if caller.Audience == core.User && cfg.LumaContextSecret != "" {
			rc.Strict = true
			if signed, ok := lumactx.FromContext(r.Context()); ok {
				rc.Signed = &signed
			}
		}
		return builder.Build(rc)
	}, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true, Logger: log})

	mux := http.NewServeMux()
	mux.Handle("/mcp", keys.Require(lumactx.Middleware(cfg.LumaContextSecret, handler)))
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})

	srv := &http.Server{Addr: cfg.HTTPAddr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe() }()
	users, developers := keys.Audiences()
	log.Info("serving", "transport", "http", "addr", cfg.HTTPAddr, "endpoint", "/mcp", "user_keys", users, "developer_keys", developers,
		"luma_context", cfg.LumaContextSecret != "")

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}

func osUser() string {
	if u, err := user.Current(); err == nil {
		return u.Username
	}
	return ""
}
