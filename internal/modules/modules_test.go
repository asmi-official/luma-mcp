package modules

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"luma-mcp/internal/core"
	"luma-mcp/internal/modules/servicecontext"
	"luma-mcp/internal/server"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The rules every module keeps, checked over all of them, so a new module cannot break them unnoticed: every tool is
// read only, a user's schemas never offer env, and each module has instructions for both audiences.
func TestEveryModuleKeepsTheRules(t *testing.T) {
	t.Setenv("CUBE_API_URL", "")
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	all, err := All(Deps{Log: log, Knowledge: servicecontext.NewSource(nil, nil, time.Minute, log)})
	if err != nil {
		t.Fatal(err)
	}
	b, err := server.New(all, nil, "test", log)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range all {
		for _, a := range []core.Audience{core.Developer, core.User} {
			if m.Instructions(a) == "" {
				t.Errorf("module %s has no instructions for %s", m.Name(), a)
			}
		}
	}
	for _, rc := range []core.RequestContext{
		{Audience: core.Developer, DefaultEnv: core.EnvDev},
		{Audience: core.User, Headers: http.Header{"X-App-Env": {"prod"}}},
	} {
		st, ct := mcp.NewInMemoryTransports()
		if _, err := b.Build(rc).Connect(context.Background(), st, nil); err != nil {
			t.Fatal(err)
		}
		cs, err := mcp.NewClient(&mcp.Implementation{Name: "c"}, nil).Connect(context.Background(), ct, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer cs.Close()
		tools, err := cs.ListTools(context.Background(), nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(tools.Tools) < 12 {
			t.Errorf("%s: only %d tools", rc.Audience, len(tools.Tools))
		}
		for _, tool := range tools.Tools {
			if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
				t.Errorf("%s: tool %s is not read only", rc.Audience, tool.Name)
			}
			raw, _ := json.Marshal(tool.InputSchema)
			if rc.Audience == core.User && strings.Contains(string(raw), `"env"`) {
				t.Errorf("user tool %s offers env", tool.Name)
			}
		}
	}
}
