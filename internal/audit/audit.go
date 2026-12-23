// Package audit records every tool call: who, when, which tool, with what arguments.
package audit

import (
	"context"
	"log/slog"
	"time"

	"luma-mcp/internal/core"
	"luma-mcp/internal/redact"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const maxArgsLen = 2000

// Middleware logs tools/call requests for the caller rc. Arguments are redacted and truncated.
func Middleware(log *slog.Logger, rc core.RequestContext) mcp.Middleware {
	appEnv, owner, person := rc.AppEnv(), rc.OwnerID(), rc.Person
	if rc.Signed != nil && rc.Signed.Email != "" {
		person = rc.Signed.Email // the user Luma's backend vouches for
	}
	return func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			if method != "tools/call" {
				return next(ctx, method, req)
			}
			start := time.Now()
			var tool, args string
			if p, ok := req.GetParams().(*mcp.CallToolParamsRaw); ok {
				tool = p.Name
				args = redact.String(string(p.Arguments))
				if len(args) > maxArgsLen {
					args = args[:maxArgsLen] + "…"
				}
			}

			res, err := next(ctx, method, req)

			failed := err != nil
			if r, ok := res.(*mcp.CallToolResult); ok && r.IsError {
				failed = true
			}
			log.LogAttrs(ctx, slog.LevelInfo, "tool_call",
				slog.String("audience", string(rc.Audience)),
				slog.String("person", person),
				slog.String("app_env", appEnv),
				slog.String("owner", owner),
				slog.String("tool", tool),
				slog.String("args", args),
				slog.Int64("duration_ms", time.Since(start).Milliseconds()),
				slog.Bool("failed", failed),
			)
			return res, err
		}
	}
}
