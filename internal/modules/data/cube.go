package data

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"luma-mcp/internal/core"
)

const (
	// how long the token of one call is valid
	tokenTTL = 60 * time.Second
	// Cube answers "Continue wait" while a query still runs: ask again this many times
	maxWaits = 20
)

// securityContext is who asks and in which environment, decided here and never by the
// AI: the environment picks the database in Cube (semantic/cube.js); a developer sees
// every business, a user only their own business: from X-Luma-Context signed by Luma's backend (or X-Owner-Id
// while LUMA_CONTEXT_SECRET is not set).
func securityContext(rc core.RequestContext, env core.Env) (map[string]any, error) {
	if rc.Audience == core.Developer {
		return map[string]any{"env": env, "audience": "developer"}, nil
	}
	owner := rc.OwnerID()
	if owner == "" {
		if rc.Strict {
			return nil, core.Errorf("no X-Luma-Context on the request: data of a user needs the business Luma's backend signs")
		}
		return nil, core.Errorf("no X-Owner-Id on the request: data of a user needs the user's business (owner_id)")
	}
	if !uuidPattern.MatchString(owner) {
		return nil, core.Errorf("X-Owner-Id %q is not a uuid: it is owner_id of the Luma database (the id of the Owner account)", owner)
	}
	return map[string]any{"env": env, "audience": "user", "owner_id": owner}, nil
}

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

var b64 = base64.RawURLEncoding

// token is an HS256 JWT whose claims are Cube's security context.
func token(claims map[string]any, secret string, now time.Time) (string, error) {
	body := map[string]any{"iat": now.Unix(), "exp": now.Add(tokenTTL).Unix()}
	for k, v := range claims {
		body[k] = v
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return "", err
	}
	unsigned := b64.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`)) + "." + b64.EncodeToString(payload)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(unsigned))
	return unsigned + "." + b64.EncodeToString(mac.Sum(nil)), nil
}

type client struct {
	settings Settings
	http     *http.Client
	wait     time.Duration
}

func newClient(s Settings) *client {
	return &client{settings: s, http: &http.Client{Timeout: 60 * time.Second}, wait: time.Second}
}

// call asks Cube for one environment: its model and database, chosen by Cube from the
// token. A query Cube refuses (unknown member, a rule of cube.js) is a ToolError: the
// caller can fix it.
func (c *client) call(ctx context.Context, path string, rc core.RequestContext, env core.Env, body any, out any) error {
	if c.settings.URL == "" || c.settings.Secret == "" {
		return core.Errorf("the semantic layer is not set up on this server (CUBE_API_URL, CUBE_API_SECRET)")
	}
	claims, err := securityContext(rc, env)
	if err != nil {
		return err
	}
	var payload []byte
	if body != nil {
		if payload, err = json.Marshal(body); err != nil {
			return err
		}
	}
	url := strings.TrimRight(c.settings.URL, "/") + path
	for wait := 0; ; wait++ {
		tok, err := token(claims, c.settings.Secret, time.Now())
		if err != nil {
			return err
		}
		method, reader := http.MethodGet, io.Reader(nil)
		if payload != nil {
			method, reader = http.MethodPost, bytes.NewReader(payload)
		}
		req, err := http.NewRequestWithContext(ctx, method, url, reader)
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", tok)
		req.Header.Set("Content-Type", "application/json")
		resp, err := c.http.Do(req)
		if err != nil {
			return fmt.Errorf("semantic layer not reachable: %w", err)
		}
		raw, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
		resp.Body.Close()
		if err != nil {
			return err
		}
		var status struct {
			Error any `json:"error"`
		}
		_ = json.Unmarshal(raw, &status)
		if status.Error == "Continue wait" && wait < maxWaits {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(c.wait):
			}
			continue
		}
		if msg, ok := status.Error.(string); ok {
			return core.Errorf("semantic layer: %s", msg)
		}
		if resp.StatusCode != http.StatusOK {
			return core.Errorf("semantic layer: %s", resp.Status)
		}
		return json.Unmarshal(raw, out)
	}
}

type member struct {
	Name        string `json:"name"`
	Title       string `json:"title,omitempty"`
	ShortTitle  string `json:"shortTitle,omitempty"`
	Type        string `json:"type,omitempty"`
	Description string `json:"description,omitempty"`
}

type cubeMeta struct {
	Name        string `json:"name"`
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	Meta        struct {
		Service       string `json:"service,omitempty"`
		DeveloperOnly bool   `json:"developer_only,omitempty"`
		// Topics are the words an owner uses for what this cube answers ("untung", "ekspansi"), shown in the list
		Topics string `json:"topics,omitempty"`
	} `json:"meta"`
	Measures   []member `json:"measures"`
	Dimensions []member `json:"dimensions"`
	Segments   []member `json:"segments"`
}

func (c *client) meta(ctx context.Context, rc core.RequestContext, env core.Env) ([]cubeMeta, error) {
	var out struct {
		Cubes []cubeMeta `json:"cubes"`
	}
	err := c.call(ctx, "/v1/meta", rc, env, nil, &out)
	return out.Cubes, err
}

func (c *client) load(ctx context.Context, q cubeQuery, rc core.RequestContext, env core.Env) ([]map[string]any, error) {
	var out struct {
		Data []map[string]any `json:"data"`
	}
	err := c.call(ctx, "/v1/load", rc, env, map[string]any{"query": q}, &out)
	return out.Data, err
}

// sql is the SQL Cube would run for a query, without running it.
func (c *client) sql(ctx context.Context, q cubeQuery, rc core.RequestContext, env core.Env) (any, error) {
	var out struct {
		SQL struct {
			SQL any `json:"sql"`
		} `json:"sql"`
	}
	err := c.call(ctx, "/v1/sql", rc, env, map[string]any{"query": q}, &out)
	return out.SQL.SQL, err
}
