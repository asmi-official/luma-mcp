// Package config reads the server's own settings from environment variables, with
// an optional .env file for local development. Real environment variables take
// precedence. Names follow samb-dev-mcp where the setting is the same. A module's
// settings belong to the module (e.g. data.LoadSettings), read with String and Int.
package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"luma-mcp/internal/core"
)

type Config struct {
	DatabaseURL  string // LUMA_DATABASE_URL: the knowledge index
	KnowledgeDir string // LUMA_KNOWLEDGE_DIR: what luma-index reads
	SemanticDir  string // LUMA_SEMANTIC_DIR: the Cube model luma-index checks (./semantic/cubes)
	HTTPAddr     string // LUMA_HTTP_ADDR: where -transport http listens

	// HTTP: the API key (header X-Api-Key) decides who asks, never a parameter. The
	// assistant backend has the user key; each developer has one key ("name:key").
	UserAPIKey       string   // MCP_USER_API_KEY
	DeveloperAPIKeys []string // MCP_DEVELOPER_API_KEYS, comma separated
	// LumaContextSecret verifies X-Luma-Context (LUMA_CONTEXT_SECRET, shared with Luma's backend). Set: a user's
	// business and environment come only from that signed token. Empty: from X-Owner-Id / X-App-Env.
	LumaContextSecret string

	Modules []string // MCP_MODULES: modules to serve; empty serves all
	// Audience over stdio (one client on this machine). Over HTTP the token decides.
	StdioAudience core.Audience // MCP_AUDIENCE: developer (default) or user
	// DefaultEnv answers calls naming no environment; empty: prod for users, dev for developers.
	DefaultEnv core.Env // MCP_DEFAULT_ENV

	ContextServices []string      // CONTEXT_SERVICES: services to serve; empty serves all
	ReloadEvery     time.Duration // LUMA_RELOAD_SECONDS: how often to check for a new index
}

func Load() (Config, error) {
	if err := loadDotEnv(".env"); err != nil {
		return Config{}, err
	}
	c := Config{
		DatabaseURL:       os.Getenv("LUMA_DATABASE_URL"),
		KnowledgeDir:      String("LUMA_KNOWLEDGE_DIR", "./knowledge"),
		SemanticDir:       String("LUMA_SEMANTIC_DIR", "./semantic/cubes"),
		HTTPAddr:          String("LUMA_HTTP_ADDR", "127.0.0.1:8090"),
		UserAPIKey:        os.Getenv("MCP_USER_API_KEY"),
		DeveloperAPIKeys:  csv(os.Getenv("MCP_DEVELOPER_API_KEYS")),
		LumaContextSecret: os.Getenv("LUMA_CONTEXT_SECRET"),
		Modules:           csv(os.Getenv("MCP_MODULES")),
		ContextServices:   csv(os.Getenv("CONTEXT_SERVICES")),
	}
	var errs []error
	switch a := core.Audience(String("MCP_AUDIENCE", string(core.Developer))); a {
	case core.Developer, core.User:
		c.StdioAudience = a
	default:
		errs = append(errs, fmt.Errorf("MCP_AUDIENCE=%q: want developer or user", a))
	}
	if v := os.Getenv("MCP_DEFAULT_ENV"); v != "" {
		e, ok := core.ParseEnv(v)
		if !ok {
			errs = append(errs, fmt.Errorf("MCP_DEFAULT_ENV=%q: want dev, uat or prod", v))
		}
		c.DefaultEnv = e
	}
	if c.LumaContextSecret != "" && len(c.LumaContextSecret) < 32 {
		errs = append(errs, errors.New("LUMA_CONTEXT_SECRET must be 32 characters or more"))
	}
	seconds, err := Int("LUMA_RELOAD_SECONDS", 30)
	errs = append(errs, err)
	c.ReloadEvery = time.Duration(seconds) * time.Second
	return c, errors.Join(errs...)
}

// DefaultEnvFor is MCP_DEFAULT_ENV, else prod for users and dev for developers.
func (c Config) DefaultEnvFor(a core.Audience) core.Env {
	if c.DefaultEnv != "" {
		return c.DefaultEnv
	}
	if a == core.User {
		return core.EnvProd
	}
	return core.EnvDev
}

func (c Config) RequireDatabase() error {
	if c.DatabaseURL == "" {
		return errors.New("LUMA_DATABASE_URL is not set (see .env.example)")
	}
	return nil
}

// String is the variable key, def when it is not set.
func String(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// Int is the variable key as a whole number, 1 or more; def when it is not set.
func Int(key string, def int) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return def, nil
	}
	var n int
	if _, err := fmt.Sscan(v, &n); err != nil || n < 1 {
		return def, fmt.Errorf("%s=%q: want a whole number, 1 or more", key, v)
	}
	return n, nil
}

func csv(s string) []string {
	var out []string
	for p := range strings.SplitSeq(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func loadDotEnv(path string) error {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.Trim(strings.TrimSpace(val), `"'`)
		if _, set := os.LookupEnv(key); !set {
			os.Setenv(key, val)
		}
	}
	return sc.Err()
}
