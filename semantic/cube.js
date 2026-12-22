// One Cube for the environments, and who may see what, applied to every query whatever the AI asked for. The MCP server
// (module data) signs a token per call with CUBEJS_API_SECRET; its claims are the security context:
//   env       "dev", "uat" or "prod": the model (cubes/<env>/<service>/*.yml) and the databases (CUBEJS_DB_*_<ENV>)
//   audience  "developer" (every business, every environment) or "user" (a user of the Luma web app)
//   owner_id  the user's business (X-Owner-Id from the assistant backend), required for "user"
// A user reads prod only. Every Luma cube has an owner_id dimension (convention of this model), so a user's query is
// filtered on it for each cube it touches, and its rows are capped. The middleware_* cubes (Middleware AI's database,
// per Middleware AI account, not per business) are for developers only. The Go check (internal/semantic) holds the
// model to these conventions, so keep DEVELOPER_ONLY the same as its developerOnlyPrefixes.
// Read only: every database session starts with default_transaction_read_only=on, whatever user the .env names.
const { FileRepository } = require("@cubejs-backend/server-core");

const ENVS = ["dev", "uat", "prod"];
const MAX_ROWS = { developer: 5000, user: 500 };
const DEVELOPER_ONLY = /^middleware_/;
// owner_id is a uuid column: anything else is refused here, not by the database
const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

// node-postgres sends PGOPTIONS when it opens a session: no transaction may write. (How long a query may run is
// CUBEJS_DB_QUERY_TIMEOUT: Cube sets statement_timeout itself.)
const READ_ONLY = "-c default_transaction_read_only=on";
if (!(process.env.PGOPTIONS || "").includes(READ_ONLY)) {
  process.env.PGOPTIONS = [process.env.PGOPTIONS, READ_ONLY].filter(Boolean).join(" ");
}

// the environment of a request; a token without a valid one gets nothing
function envOf(securityContext) {
  const env = securityContext && securityContext.env;
  if (!ENVS.includes(env)) throw new Error("no env (dev, uat, prod) in the security context");
  return env;
}

// every member a query names, as cube.member
function membersOf(query) {
  const fromFilters = (filters) =>
    (filters || []).flatMap((f) => (f.member || f.dimension ? [f.member || f.dimension] : fromFilters(f.and || f.or)));
  return [
    ...(query.measures || []),
    ...(query.dimensions || []),
    ...(query.segments || []),
    ...(query.timeDimensions || []).map((t) => t.dimension),
    ...Object.keys(query.order && !Array.isArray(query.order) ? query.order : {}),
    ...(Array.isArray(query.order) ? query.order.map((o) => o[0]) : []),
    ...fromFilters(query.filters),
  ];
}

module.exports = {
  // each environment is its own app: its own compiled model, cache and query queue
  contextToAppId: ({ securityContext }) => `CUBE_APP_${envOf(securityContext)}`,
  contextToOrchestratorId: ({ securityContext }) => `CUBE_ORCH_${envOf(securityContext)}`,

  repositoryFactory: ({ securityContext }) => new FileRepository(`cubes/${envOf(securityContext)}`),

  // background work (refreshing pre-aggregations) runs once per environment that has a database, as a developer
  scheduledRefreshContexts: async () =>
    ENVS.filter((env) => process.env[`CUBEJS_DB_HOST_${env.toUpperCase()}`]).map((env) => ({
      securityContext: { env, audience: "developer" },
    })),

  // the databases of the environment. "default": Luma (luma-backend-projek); "middleware": Middleware AI
  // (middleware-skill-mcp-9router-ai), its settings CUBEJS_DS_MIDDLEWARE_* (HOST, PORT, NAME, USER, PASS) per env
  driverFactory: ({ securityContext, dataSource }) => {
    const env = envOf(securityContext);
    const suffix = env.toUpperCase();
    const prefix = !dataSource || dataSource === "default" ? "CUBEJS_DB" : `CUBEJS_DS_${dataSource.toUpperCase()}`;
    const setting = (key) => process.env[`${prefix}_${key}_${suffix}`];
    if (!setting("HOST")) throw new Error(`${env} has no database for data source ${dataSource || "default"} (${prefix}_HOST_${suffix})`);
    return {
      type: process.env[`${prefix}_TYPE`] || "postgres",
      host: setting("HOST"),
      port: setting("PORT"),
      database: setting("NAME"),
      user: setting("USER"),
      password: setting("PASS"),
      ssl: setting("SSL") === "true",
    };
  },

  queryRewrite: (query, { securityContext }) => {
    const env = envOf(securityContext);
    const audience = securityContext.audience;
    if (audience !== "developer" && audience !== "user") throw new Error("no audience in the security context");

    if (audience === "user") {
      if (env !== "prod") throw new Error("a user reads prod data only");
      const owner = securityContext.owner_id;
      if (!owner) throw new Error("a user's query needs owner_id in the security context");
      if (!UUID.test(String(owner))) throw new Error("owner_id is not a uuid");
      const cubes = [...new Set(membersOf(query).map((m) => m.split(".")[0]))];
      const refused = cubes.filter((cube) => DEVELOPER_ONLY.test(cube));
      if (refused.length) throw new Error(`for developers only: ${refused.join(", ")}`);
      query.filters = [
        ...(query.filters || []),
        ...cubes.map((cube) => ({ member: `${cube}.owner_id`, operator: "equals", values: [String(owner)] })),
      ];
    }

    query.limit = Math.min(query.limit || MAX_ROWS[audience], MAX_ROWS[audience]);
    return query;
  },
};
