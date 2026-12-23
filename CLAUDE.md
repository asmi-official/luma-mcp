# luma-mcp

MCP knowledge server for the Luma system (Luma CRM + Middleware AI): a Go port of **samb-dev-mcp** (TypeScript/Bun), same audiences, knowledge
format and tools, with the knowledge indexed in PostgreSQL instead of embedded in the binary.
Design doc (Indonesian): https://docs.google.com/document/d/16_nXz4siTxXs2DugG4EF2Jg7PUZDV91ra09LEVhbw4I/edit

When porting more of samb-dev-mcp, read its source first and keep behavior the same unless there is a reason to differ.

## Layout

Server (`cmd/luma-mcp`):
- `internal/core`: `Env` (dev/uat/prod), `Audience` (user/developer), `RequestContext` (`EnvFor`, `OwnerID` from
  X-Owner-Id), the `Module` interface, `ToolError`.
- `internal/config`: the server's own settings (`.env` + environment); `config.String` / `config.Int` for modules.
- `internal/lumactx`: `X-Luma-Context`, an HS256 token Luma's backend signs per user request (owner_id, env, email;
  iss luma-backend, aud luma-mcp, ≤ 10 min). With `LUMA_CONTEXT_SECRET` set (`RequestContext.Strict`), a user's
  business and environment come only from it (`RequestContext.Signed`); X-Owner-Id / X-App-Env are ignored.
- `internal/apikey`: header `X-Api-Key` → audience (`MCP_USER_API_KEY`, `MCP_DEVELOPER_API_KEYS` as `name:key`),
  constant-time. The `Authorization` header is not used.
- `internal/server`: one MCP server per caller from the enabled modules (`MCP_MODULES`), per-audience instructions,
  the audit middleware (`internal/audit`, arguments masked by `internal/redact`). HTTP is stateless.
- `internal/tool`: how every module registers tools: `tool.Add` (schema from the input struct; `tool.EnvArg` is an enum
  for developers and removed for users, like `tool.DeveloperOnly` fields; read-only annotation; ToolError vs logged
  failure), `tool.JSON`, `tool.Text`, `tool.Limit`.
- `internal/modules`: `All(Deps)` lists the modules; `modules_test.go` checks the rules over all of them.
  - `servicecontext/`: knowledge tools (catalog, search, graph, routes, explain_response, compare_envs), ported from
    samb-dev-mcp. `Source` hot reloads the index.
  - `data/`: `data_model`, `data_query` through Cube (`cube.go`: HS256 token per call with env, audience, owner_id).
    Users: prod only, X-Owner-Id (a uuid) required, `middleware_*` cubes hidden. Settings in `settings.go`.

Knowledge (`knowledge/`, `cmd/luma-index`, `cmd/luma-routes`, `cmd/luma-knowledge`):
- `knowledge/`: the Luma system (4 repos, `main` for every env; list in `knowledge/README.md`). UI is multi-app.
- `internal/knowledge`: layout (`model.go`), loader, `relasi` parser, glossary, sections.
- `internal/store`: Postgres. `kb_snapshot` (the whole base as JSONB, with a version) and `kb_sections` (full-text).
- `internal/routes`: writes `knowledge/proxy/<env>/<app>/<service>.json` (app = `"app"` in service.json, the system
  it belongs to, e.g. luma) from the backends' code (Express by regex, Gin by Go AST). There is no service-proxy here; never hand-edit routes files.
- `internal/knowledgejob`: the knowledge job (`status`, `update`), a port of samb-dev-mcp's `knowledge:update`: per
  target and env (prod → uat → dev) skip / update from diff / copy / write whole, by Claude Code headless following
  `prompts/` (keep them). `internal/repos`: the clones (`LUMA_REPOS_DIR`).
- `internal/testkit`: a small fixture knowledge base in `t.TempDir()` (the repo keeps no fixture folders).

Semantic layer (`semantic/`, Cube Core; conventions in `semantic/README.md`):
- `cube.js`: the access rules (user → prod + `owner_id` filter on every cube touched, row caps, `middleware_*`
  developer only, read-only sessions).
- `cubes/<env>/<service>/*.yml`: the model per environment, like knowledge (prod first, copied to uat/dev while they
  run the same code; AI-written later). `internal/semantic` checks it (`luma-index -check`, tests): one primary key,
  `owner_id` or developer only, `meta.service` = folder, joins inside one data source, no secret column as a member.
- Data sources: default = Luma (`CUBEJS_DB_*_<ENV>`), `middleware` (`CUBEJS_DS_MIDDLEWARE_*_<ENV>`).

Deploy: `Dockerfile` (luma-mcp + luma-index + knowledge/), `semantic/Dockerfile`, `docker-compose.yml` (local build:
index → mcp, cube, cubestore). The VPS runs `deploy/docker-compose.yml` (GHCR images, memory limits, no Cube Store,
networks data-net/proxy-net) in /opt/luma-mcp with `.env` and `cube.env` there. `.github/workflows/ci-cd.yml`: test on
every push/PR; on `main` build both images and deploy over SSH (secrets VPS_HOST, VPS_USER, VPS_SSH_KEY,
VPS_KNOWN_HOSTS). Only the `main` branch: environments live in the data, not in branches. Secrets never in git.

VPS controls (`vps-mcp/`, its own Go module and MCP server; see `vps-mcp/README.md`): status, logs, restart and rollback for
the owner only. `serve` (container, OAuth, no Docker access) talks to `agent` (root on the host) over a unix socket; every
action and container is allowlisted. Kept out of luma-mcp because that one serves app users and is read-only. Installed by
hand with the workflow `vps-mcp.yml`. Its tests: `cd vps-mcp && go test ./...`.

## Adding a module

1. `internal/modules/<name>/`: a type implementing `core.Module` (`Name` kebab-case, `Title`, `Instructions` per
   audience, `Register`). Register each tool with `tool.Add`: an input struct (embed `tool.EnvArg` when it answers per
   environment), a handler returning `tool.JSON(...)` or a `core.Errorf` the caller can fix.
2. Its settings in the package (`LoadSettings()` with `config.String` / `config.Int`), documented in `.env.example`.
3. One entry in `modules.All`; `go test ./internal/modules` then checks read-only tools and user schemas.
4. A user's environment and tenant come from `core.RequestContext`, never from an argument.

Knowledge is written from the code: read the module (service, model, types, controller) and the matching frontend page,
then write the usecase doc in the samb-dev-mcp format with exact messages. Write for prod, then copy to dev/uat while all
envs run `main`. Security findings (auth gaps, data leaks) do NOT go into `knowledge/` (users read it): report them to
the user instead.

## Commands

```
go test ./...                         # unit tests, including tools through an MCP client per audience
go vet ./... && gofmt -l .
go run ./cmd/luma-index -check
go run ./cmd/luma-index               # needs LUMA_DATABASE_URL (from .env)
go run ./cmd/luma-mcp                 # stdio as MCP_AUDIENCE
go run ./cmd/luma-knowledge status    # which documents are behind their branch
go run ./cmd/luma-knowledge update -dry-run
docker compose up -d --build         # index, mcp, cube, cubestore (needs .env and semantic/.env)
```

The job's tests use the test binary as a fake `claude` (`internal/knowledgejob/job_test.go`); they never call Claude.

Store integration tests run only with `LUMA_TEST_DATABASE_URL` set, and they replace the index in that database.

## Rules

- The API key (`X-Api-Key`) decides the audience, never a tool argument. A user's business comes from
  `X-Luma-Context` signed by Luma's backend (Middleware AI only carries it), never from a header a client can set. A user's environment is `X-App-Env` (refused without it);
  `env` is removed from user tool schemas by `tool.Add`. Developers pass `env` freely.
- Tools are read-only (`core.ReadOnly()`). Data access goes through Cube only (module `data`): no SQL from the AI, no
  business-data credentials in this server. A user's data is prod of their own business (X-Owner-Id), enforced in Go
  and again in `semantic/cube.js`.
- Answers point at sources: results carry service/doc and env.
- Logs go to stderr (stdout is the stdio transport). Redact arguments before logging.
- `knowledge/` in git is the source of truth; the index is disposable. Schema changes are new files in
  `internal/store/migrations/`.
- Full-text search first. Add pgvector only when the eval set shows it is needed.
- Instructions and tool descriptions are in English (for the AI), like samb-dev-mcp; knowledge docs and user-facing
  prompts are Indonesian.
- Never commit `.env`. It holds the database credentials.

## Not ported yet

Modules `k8s`, `logs`, `work`; MCP resources (`platform://`, `service://`); the knowledge-writing
scripts (catalog sync, nightly update from diffs). Keycloak OAuth per person is in the design doc; for now tokens are
static as in samb-dev-mcp.
