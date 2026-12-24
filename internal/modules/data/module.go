// Package data is the data of the services, only through the semantic layer (Cube, semantic/ of this repo): no SQL
// from the AI and no database credentials in this server. Ported from samb-dev-mcp's data module.
//
//	module.go    the module: instructions and its tools
//	settings.go  CUBE_API_URL, CUBE_API_SECRET, DATA_MAX_ROWS
//	cube.go      the Cube client: a token per call carrying env, audience and owner_id
//	model.go     data_model
//	query.go     data_query
package data

import (
	"context"
	"log/slog"
	"strings"

	"luma-mcp/internal/core"
	"luma-mcp/internal/tool"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// DocNames gives the knowledge documents of a service for one environment, so a data answer can point at what to read
// next (nil when unknown).
type DocNames func(ctx context.Context, service string, env core.Env) []string

type Module struct {
	client *client
	docs   DocNames
	log    *slog.Logger
}

func New(s Settings, docs DocNames, log *slog.Logger) *Module {
	if s.MaxRows <= 0 {
		s.MaxRows = defaultMaxRows
	}
	return &Module{client: newClient(s), docs: docs, log: log}
}

func (m *Module) Name() string { return "data" }
func (m *Module) Title() string {
	return "Data of Luma and Middleware AI through the semantic layer (read only, no SQL)"
}

const instructionsCommon = `
The data of the services, only through the semantic layer (Cube, semantic/ of this repo): business entities (cubes)
with measures (counts, sums), dimensions (status with the labels users see, names, dates) and segments (ready filters).
There is no SQL and no database access here, by design: only the semantic layer reaches the databases, read only.

1. data_model for the list of cubes, then data_model with cubes (up to 5 in one call) that fit the question for their
   members, with what each means. A broad question (evaluate the business) needs several: take them together, then run
   their data_query calls together too, with totals and a comparison with the period before instead of rows.
2. data_query with the members by full name (cube.member): measures and dimensions for counts and totals per status,
   branch or day; filters for one record (e.g. purchases.purchase_number equals "PBL/..."); segments for the ready
   filters; ungrouped for the rows of a few records. Keep limit small. The lines of one document: filter on the
   document's number through its parent cube (e.g. purchases.purchase_number with purchase_items members).
3. Say exactly what the numbers cover; never claim a filter you did not apply. Deleted records (soft delete) are never
   counted.
4. Show the records, not only the numbers, so the asker can act on them: after a count, query the rows (ungrouped)
   with the members that identify and explain each one (name or number, branch, date, status, who made it). Up to 20:
   list them all in a table; more: the 10 most relevant (newest), and say which menu and filter shows the rest.
5. Then make it useful: what the state means for the business and what the asker can do about it in which menu
   (read_service_doc and read_ui_doc, with the document names data_model gives).
6. When what is needed is not in the model, say which measure, dimension or segment should be added to
   semantic/cubes instead of guessing from other members.
`

const instructionsUser = `
Data is of the app the asker is in (each result says its env), and only of their own business: every user of it, not
only the asker.
For "my" records, filter on the member that holds who made them (created_by, the email) when the conversation gives
the asker's email, and say so.
`

const instructionsDeveloper = `
Data is per environment: dev, uat or prod (dev when left out), every business. A result says which env. The
middleware cubes (middleware_*) are Middleware AI's database, per Middleware AI account (user_id), not per Luma
business; they cannot be joined to Luma cubes. show_sql gives the SQL the semantic layer would run, without running it.
`

func (m *Module) Instructions(a core.Audience) string {
	if a == core.User {
		return trim(instructionsCommon) + "\n\n" + trim(instructionsUser)
	}
	return trim(instructionsCommon) + "\n\n" + trim(instructionsDeveloper)
}

func trim(s string) string { return strings.Trim(s, "\n") }

func (m *Module) Register(s *mcp.Server, rc core.RequestContext) {
	tool.Add(s, rc, m.log, &mcp.Tool{
		Name:  "data_model",
		Title: "Data model",
		Description: "The list of cubes of the semantic layer (business entities: employees, products, purchases, ...), or with cubes " +
			"(up to 5 at once) the measures, dimensions and segments of those and what each means. Call it with cubes before data_query.",
	}, func(ctx context.Context, in modelIn) (*mcp.CallToolResult, error) {
		return m.model(ctx, rc, in)
	})

	desc := "Data through the semantic layer, by members of data_model (cube.member): counts and totals by dimension, one " +
		"record by a filter, or rows with ungrouped. Read only; "
	if rc.Audience == core.Developer {
		desc += "show_sql returns the SQL the semantic layer would run, without running it."
	} else {
		desc += "data of the asker's business only."
	}
	tool.Add(s, rc, m.log, &mcp.Tool{Name: "data_query", Title: "Query data", Description: desc},
		func(ctx context.Context, in queryIn) (*mcp.CallToolResult, error) {
			return m.query(ctx, rc, in)
		}, tool.DeveloperOnly("show_sql"), tool.Schema(querySchema))
}

// envFor is the environment of a data call. A user reads the one Luma's backend signed (X-Luma-Context), so the dev app
// answers from dev data; without a signed context, prod only, because a plain X-App-Env proves nothing. A developer
// picks any (EnvFor: the argument, X-App-Env, the default).
func envFor(rc core.RequestContext, requested string) (core.Env, error) {
	if rc.Audience == core.User && rc.Signed == nil {
		return core.EnvProd, nil
	}
	return rc.EnvFor(requested)
}

// querySchema adds what the generated schema of queryIn cannot say: the operators, the granularities, and a date range
// as a phrase or two dates.
func querySchema(s *jsonschema.Schema) {
	s.Properties["filters"].Items.Properties["operator"].Enum = operators
	td := s.Properties["time_dimensions"].Items
	td.Properties["granularity"].Enum = granularities
	one, two := 1, 2 // a phrase alone in a list is accepted too: models write it often
	td.Properties["date_range"] = &jsonschema.Schema{
		Description: `"last 30 days" (ending today), "this month", or ["2026-11-01", "2026-11-30"]`,
		AnyOf: []*jsonschema.Schema{
			{Type: "string"},
			{Type: "array", Items: &jsonschema.Schema{Type: "string"}, MinItems: &one, MaxItems: &two},
		},
	}
	minLimit := 1.0
	s.Properties["limit"].Minimum = &minLimit
}

func orEmpty[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}
