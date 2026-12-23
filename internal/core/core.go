// Package core holds what every module uses: who is asking (audience), for which
// environment, and the shape of a module.
package core

import (
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Env is an environment of the web app and the services. DEV and UAT are used by
// developers, QA, PO and the product team; PROD by everyone else. Knowledge, routes
// and data are kept per environment, so an answer never describes what is not
// deployed where the asker works.
type Env string

const (
	EnvDev  Env = "dev"
	EnvUAT  Env = "uat"
	EnvProd Env = "prod"
)

var Envs = []Env{EnvDev, EnvUAT, EnvProd}

func ParseEnv(s string) (Env, bool) {
	e := Env(strings.ToLower(strings.TrimSpace(s)))
	return e, slices.Contains(Envs, e)
}

// Audience is who asks. It comes from the API key of the request (MCP_AUDIENCE over
// stdio), never from a tool argument.
type Audience string

const (
	// Developer: developers and the IT team. Every business, every environment, code and tables.
	Developer Audience = "developer"
	// User: business users of the web app, through the assistant backend. Locked to
	// the environment of their app (X-App-Env) for knowledge, to their business
	// (X-Owner-Id) and to prod for data.
	User Audience = "user"
)

// RequestContext is who is calling, for the modules whose answers depend on it.
type RequestContext struct {
	Audience Audience
	// Person is the name of a developer API key ("name:key"), or the OS user over stdio.
	Person string
	// Headers of the HTTP request; nil over stdio.
	Headers http.Header
	// DefaultEnv answers calls that name no environment (MCP_DEFAULT_ENV, else prod
	// for users and dev for developers).
	DefaultEnv Env
	// Signed is a user's context verified from X-Luma-Context (internal/lumactx):
	// signed by Luma's backend, so it decides the user's business and environment.
	Signed *Signed
	// Strict is set when LUMA_CONTEXT_SECRET is: a user's business and environment
	// then come only from Signed, never from the plain X-Owner-Id / X-App-Env headers.
	Strict bool
}

// Signed is what Luma's backend vouches for in X-Luma-Context.
type Signed struct {
	OwnerID string
	Env     Env
	Email   string
}

// ToolError is a mistake the caller can fix (not found, invalid input). Its text
// goes back to the client as the tool's error.
type ToolError struct{ Msg string }

func (e *ToolError) Error() string { return e.Msg }

func Errorf(format string, args ...any) error { return &ToolError{Msg: fmt.Sprintf(format, args...)} }

// EnvFor is the environment a call is answered for. A user's is the web app they
// are in: the assistant backend sets X-App-Env from the app's domain and the AI
// cannot pick another. A developer's is the one asked for, else X-App-Env, else the default.
func (rc RequestContext) EnvFor(requested string) (Env, error) {
	header, headerOK := Env(""), false
	if rc.Headers != nil {
		header, headerOK = ParseEnv(rc.Headers.Get("X-App-Env"))
	}
	if rc.Audience == User {
		if rc.Signed != nil {
			return rc.Signed.Env, nil
		}
		if rc.Headers == nil { // stdio: a local test
			return rc.DefaultEnv, nil
		}
		if rc.Strict {
			return "", Errorf("no X-Luma-Context on the request: a user's environment comes from the context Luma's backend signs")
		}
		if !headerOK {
			return "", Errorf("no X-App-Env (dev, uat or prod) on the request: the assistant backend sets it from the app's domain")
		}
		return header, nil
	}
	if requested != "" {
		e, ok := ParseEnv(requested)
		if !ok {
			return "", Errorf("env %q: want dev, uat or prod", requested)
		}
		return e, nil
	}
	if headerOK {
		return header, nil
	}
	return rc.DefaultEnv, nil
}

// OwnerID is the user's business (owner_id in the Luma database: the id of the
// Owner account): from X-Luma-Context when Luma's backend signed one, else from
// the X-Owner-Id header unless Strict. Empty over stdio and when there is none.
func (rc RequestContext) OwnerID() string {
	if rc.Signed != nil {
		return rc.Signed.OwnerID
	}
	if rc.Headers == nil || rc.Strict {
		return ""
	}
	return strings.TrimSpace(rc.Headers.Get("X-Owner-Id"))
}

// AppEnv is the environment of the user's app as the request states it (the
// signed context, else X-App-Env), for the audit log; empty when it states none.
func (rc RequestContext) AppEnv() string {
	if rc.Signed != nil {
		return string(rc.Signed.Env)
	}
	if rc.Headers == nil {
		return ""
	}
	return rc.Headers.Get("X-App-Env")
}

// Module is one feature of the server: its tools and prompts, and what a client
// should know to use them. A new feature is a package under internal/modules
// returning a Module, listed in internal/modules.All; its tools are registered
// with internal/tool.
type Module interface {
	// Name is kebab-case and unique; what MCP_MODULES names.
	Name() string
	Title() string
	// Instructions is this module's part of the server instructions for who asks;
	// empty when it has nothing for that audience.
	Instructions(Audience) string
	Register(*mcp.Server, RequestContext)
}

// ReadOnly annotates tools that only read.
func ReadOnly() *mcp.ToolAnnotations {
	f := false
	return &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &f}
}
