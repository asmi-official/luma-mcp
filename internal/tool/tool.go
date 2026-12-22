// Package tool is how every module registers its tools: an input schema that fits who asks, read-only annotations,
// and one way to answer and to fail. A module describes its input as a struct and writes a handler; Add does the rest.
package tool

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"luma-mcp/internal/core"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// EnvArg is embedded in the input of a tool answering for one environment. Developers see it as an enum; users never
// see it, because their environment is decided by the server (core.RequestContext), not by the AI.
type EnvArg struct {
	Env string `json:"env,omitempty" jsonschema:"dev, uat or prod; DEV when left out"`
}

// RequestedEnv is the environment asked for; empty when none (or for a user, who cannot ask).
func (e EnvArg) RequestedEnv() string { return e.Env }

// EnvRequester is an input holding an EnvArg.
type EnvRequester interface{ RequestedEnv() string }

// Requested is the environment an input asks for, if it can ask for one.
func Requested(in any) string {
	if r, ok := in.(EnvRequester); ok {
		return r.RequestedEnv()
	}
	return ""
}

// Handler answers one call. Return a core.ToolError for a mistake the caller can fix (shown as it is); any other error
// is logged and shown as a failure.
type Handler[In any] func(ctx context.Context, in In) (*mcp.CallToolResult, error)

type options struct {
	developerOnly []string
	edits         []func(*jsonschema.Schema)
}

// Option changes how Add registers a tool.
type Option func(*options)

// DeveloperOnly names input fields (JSON names) a user never sees, e.g. show_sql.
func DeveloperOnly(fields ...string) Option {
	return func(o *options) { o.developerOnly = append(o.developerOnly, fields...) }
}

// Schema makes final changes to the generated input schema: enums, unions, bounds.
func Schema(edit func(*jsonschema.Schema)) Option {
	return func(o *options) { o.edits = append(o.edits, edit) }
}

// Add registers a read-only tool whose input schema is generated from In for who asks: env (EnvArg) is an enum for
// developers and removed for users, like the DeveloperOnly fields. The schema refuses fields it does not list, so a user
// cannot pass what was removed.
func Add[In any](s *mcp.Server, rc core.RequestContext, log *slog.Logger, t *mcp.Tool, h Handler[In], opts ...Option) {
	var o options
	for _, opt := range opts {
		opt(&o)
	}
	schema, err := jsonschema.For[In](nil)
	if err != nil {
		panic(fmt.Sprintf("tool %s: %v", t.Name, err))
	}
	if rc.Audience == core.User {
		delete(schema.Properties, "env")
		for _, f := range o.developerOnly {
			delete(schema.Properties, f)
		}
	} else if p, ok := schema.Properties["env"]; ok {
		p.Enum = []any{string(core.EnvDev), string(core.EnvUAT), string(core.EnvProd)}
	}
	for _, edit := range o.edits {
		edit(schema)
	}
	t.InputSchema, t.Annotations = schema, core.ReadOnly()
	mcp.AddTool(s, t, func(ctx context.Context, _ *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
		res, err := h(ctx, in)
		if err != nil {
			return nil, nil, failure(log, t.Name, err)
		}
		return res, nil, nil
	})
}

// failure keeps a mistake the caller can fix as it is, and logs anything else.
func failure(log *slog.Logger, tool string, err error) error {
	var te *core.ToolError
	if errors.As(err, &te) {
		return err
	}
	log.Error("tool failed", "tool", tool, "err", err)
	return fmt.Errorf("failed: %v", err)
}

// JSON is a result holding v as indented JSON.
func JSON(v any) (*mcp.CallToolResult, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, err
	}
	return Text(string(b)), nil
}

// Text is a result holding text (markdown).
func Text(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}
}

// Limit is n within 1..max, def when n is not set.
func Limit(n, def, max int) int {
	if n <= 0 {
		return def
	}
	return min(n, max)
}
