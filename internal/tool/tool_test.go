package tool

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"luma-mcp/internal/core"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type echoIn struct {
	Word    string `json:"word"`
	ShowAll bool   `json:"show_all,omitempty"`
	EnvArg
}

func session(t *testing.T, rc core.RequestContext) *mcp.ClientSession {
	t.Helper()
	s := mcp.NewServer(&mcp.Implementation{Name: "test"}, nil)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	Add(s, rc, log, &mcp.Tool{Name: "echo"}, func(_ context.Context, in echoIn) (*mcp.CallToolResult, error) {
		switch in.Word {
		case "mistake":
			return nil, core.Errorf("fix the word")
		case "boom":
			return nil, errors.New("db down")
		}
		return JSON(map[string]any{"word": in.Word, "env": Requested(in)})
	}, DeveloperOnly("show_all"))
	st, ct := mcp.NewInMemoryTransports()
	if _, err := s.Connect(context.Background(), st, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "c"}, nil).Connect(context.Background(), ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close() })
	return cs
}

func call(t *testing.T, cs *mcp.ClientSession, args map[string]any) (string, bool) {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "echo", Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	return res.Content[0].(*mcp.TextContent).Text, res.IsError
}

func TestSchemaFitsAudience(t *testing.T) {
	dev := session(t, core.RequestContext{Audience: core.Developer})
	user := session(t, core.RequestContext{Audience: core.User, Headers: http.Header{}})
	for name, cs := range map[string]*mcp.ClientSession{"developer": dev, "user": user} {
		tools, err := cs.ListTools(context.Background(), nil)
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := json.Marshal(tools.Tools[0].InputSchema)
		hasEnv, hasShow := strings.Contains(string(raw), `"env"`), strings.Contains(string(raw), "show_all")
		if (name == "developer") != hasEnv || (name == "developer") != hasShow {
			t.Errorf("%s schema: %s", name, raw)
		}
		if !tools.Tools[0].Annotations.ReadOnlyHint {
			t.Errorf("%s: not read-only", name)
		}
	}
	if text, isErr := call(t, dev, map[string]any{"word": "hi", "env": "uat"}); isErr || !strings.Contains(text, `"env": "uat"`) {
		t.Errorf("developer: %s", text)
	}
	if _, isErr := call(t, user, map[string]any{"word": "hi", "env": "uat"}); !isErr {
		t.Error("user passing env must be refused")
	}
}

func TestErrors(t *testing.T) {
	cs := session(t, core.RequestContext{Audience: core.Developer})
	if text, isErr := call(t, cs, map[string]any{"word": "mistake"}); !isErr || text != "fix the word" {
		t.Errorf("tool error: %q", text)
	}
	if text, isErr := call(t, cs, map[string]any{"word": "boom"}); !isErr || text != "failed: db down" {
		t.Errorf("failure: %q", text)
	}
	if Limit(0, 10, 30) != 10 || Limit(99, 10, 30) != 30 || Limit(5, 10, 30) != 5 {
		t.Error("Limit")
	}
}
