package data

import (
	"context"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"luma-mcp/internal/core"
	"luma-mcp/internal/tool"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type (
	filterIn struct {
		Member   string   `json:"member" jsonschema:"cube.member"`
		Operator string   `json:"operator"`
		Values   []string `json:"values,omitempty" jsonschema:"dates as YYYY-MM-DD; none for set and notSet"`
	}
	timeIn struct {
		Dimension   string `json:"dimension" jsonschema:"cube.member of type time"`
		Granularity string `json:"granularity,omitempty"`
		DateRange   any    `json:"date_range,omitempty"`
	}
	queryIn struct {
		Measures       []string          `json:"measures,omitempty" jsonschema:"e.g. purchases.count, purchases.total_amount"`
		Dimensions     []string          `json:"dimensions,omitempty" jsonschema:"e.g. purchases.status"`
		Segments       []string          `json:"segments,omitempty" jsonschema:"ready filters of the model, e.g. purchases.selesai"`
		Filters        []filterIn        `json:"filters,omitempty" jsonschema:"all must hold"`
		TimeDimensions []timeIn          `json:"time_dimensions,omitempty"`
		Order          map[string]string `json:"order,omitempty" jsonschema:"sort by members of the query, e.g. {\"purchases.count\": \"desc\"}"`
		Limit          int               `json:"limit,omitempty" jsonschema:"rows at most; the server caps it"`
		Ungrouped      bool              `json:"ungrouped,omitempty" jsonschema:"rows as they are, not aggregated: include the cube's primary key dimension"`
		tool.EnvArg
		ShowSQL bool `json:"show_sql,omitempty" jsonschema:"the SQL the semantic layer would run, without running it"`
	}
)

var (
	isDate        = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}`)
	memberPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*\.[a-z][a-z0-9_]*$`)
	operators     = []any{"equals", "notEquals", "contains", "notContains", "startsWith", "endsWith", "gt", "gte", "lt", "lte",
		"set", "notSet", "inDateRange", "notInDateRange", "beforeDate", "afterDate"}
	granularities = []any{"day", "week", "month", "quarter", "year"}
)

type cubeFilter struct {
	Member   string   `json:"member"`
	Operator string   `json:"operator"`
	Values   []string `json:"values,omitempty"`
}

type cubeTime struct {
	Dimension   string `json:"dimension"`
	Granularity string `json:"granularity,omitempty"`
	DateRange   any    `json:"dateRange,omitempty"`
}

// timezone of Luma's businesses: "today", months and days start at midnight WIB, not UTC
const timezone = "Asia/Jakarta"

// today in WIB, which has no daylight saving; a model does not know the date by itself.
func today() string { return nowWIB().Format("Monday 2006-01-02") }

func nowWIB() time.Time { return time.Now().In(time.FixedZone("WIB", 7*60*60)) }

var lastDays = regexp.MustCompile(`(?i)^\s*last (\d{1,3}) days\s*$`)

// withToday makes "last N days" the N days ending today, as the Dashboard counts them; Cube would end it yesterday, and
// the same question would get another number in Chat AI.
func withToday(phrase string, now time.Time) any {
	m := lastDays.FindStringSubmatch(phrase)
	if m == nil {
		return phrase
	}
	n, _ := strconv.Atoi(m[1])
	return []any{now.AddDate(0, 0, 1-max(n, 1)).Format(time.DateOnly), now.Format(time.DateOnly)}
}

type cubeQuery struct {
	Measures       []string          `json:"measures"`
	Dimensions     []string          `json:"dimensions"`
	Segments       []string          `json:"segments,omitempty"`
	Filters        []cubeFilter      `json:"filters,omitempty"`
	TimeDimensions []cubeTime        `json:"timeDimensions,omitempty"`
	Order          map[string]string `json:"order,omitempty"`
	Limit          int               `json:"limit"`
	Ungrouped      bool              `json:"ungrouped,omitempty"`
	Timezone       string            `json:"timezone"`
}

// toCube checks the tool's input and makes it a Cube query.
func (m *Module) toCube(in queryIn) (cubeQuery, error) {
	if len(in.Measures) == 0 && len(in.Dimensions) == 0 {
		return cubeQuery{}, core.Errorf("ask for at least one measure or dimension")
	}
	var bad []string
	check := func(names ...string) {
		for _, n := range names {
			if !memberPattern.MatchString(n) {
				bad = append(bad, n)
			}
		}
	}
	check(in.Measures...)
	check(in.Dimensions...)
	check(in.Segments...)
	q := cubeQuery{
		Measures: orEmpty(in.Measures), Dimensions: orEmpty(in.Dimensions), Segments: in.Segments,
		Limit: min(max(in.Limit, 0), m.client.settings.MaxRows), Ungrouped: in.Ungrouped, Timezone: timezone,
	}
	if q.Limit == 0 {
		q.Limit = m.client.settings.MaxRows
	}
	for _, f := range in.Filters {
		check(f.Member)
		if !slices.Contains(operators, any(f.Operator)) {
			return cubeQuery{}, core.Errorf("filter on %s: operator %q is not one of the list", f.Member, f.Operator)
		}
		if len(f.Values) == 1 && strings.HasSuffix(f.Operator, "nDateRange") {
			if r, ok := withToday(f.Values[0], nowWIB()).([]any); ok {
				f.Values = []string{r[0].(string), r[1].(string)}
			}
		}
		q.Filters = append(q.Filters, cubeFilter(f))
	}
	for _, t := range in.TimeDimensions {
		check(t.Dimension)
		// a phrase alone in a list is still a phrase
		if r, ok := t.DateRange.([]any); ok && len(r) == 1 {
			if phrase, ok := r[0].(string); ok && !isDate.MatchString(phrase) {
				t.DateRange = phrase
			}
		}
		switch r := t.DateRange.(type) {
		case nil:
		case string:
			t.DateRange = withToday(r, nowWIB())
		case []any:
			if len(r) != 2 {
				return cubeQuery{}, core.Errorf("date_range of %s: a phrase or two dates", t.Dimension)
			}
		default:
			return cubeQuery{}, core.Errorf("date_range of %s: a phrase or two dates", t.Dimension)
		}
		q.TimeDimensions = append(q.TimeDimensions, cubeTime(t))
	}
	if len(bad) > 0 {
		return cubeQuery{}, core.Errorf("members are cube.member in lower case, e.g. purchases.count: %s", strings.Join(bad, ", "))
	}
	// the sort: members with asc or desc only; anything else is dropped rather than failing the query
	for k, v := range in.Order {
		if memberPattern.MatchString(k) && (v == "asc" || v == "desc") {
			if q.Order == nil {
				q.Order = map[string]string{}
			}
			q.Order[k] = v
		}
	}
	return q, nil
}

func (m *Module) query(ctx context.Context, rc core.RequestContext, in queryIn) (*mcp.CallToolResult, error) {
	env, err := envFor(rc, in.RequestedEnv())
	if err != nil {
		return nil, err
	}
	q, err := m.toCube(in)
	if err != nil {
		return nil, err
	}
	if in.ShowSQL && rc.Audience == core.Developer {
		sql, err := m.client.sql(ctx, q, rc, env)
		if err != nil {
			return nil, err
		}
		return tool.JSON(map[string]any{"env": env, "query": q, "sql": sql})
	}
	rows, err := m.client.load(ctx, q, rc, env)
	if err != nil {
		return nil, err
	}
	return tool.JSON(map[string]any{"env": env, "rows": orEmpty(rows), "row_count": len(rows), "query": q})
}
