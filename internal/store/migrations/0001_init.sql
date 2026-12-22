-- Knowledge index. The source of truth is knowledge/ in git; luma-index rebuilds
-- these tables in one transaction, and they can be dropped and rebuilt any time.

-- The whole knowledge base as luma-index read it. The server loads it into memory
-- (relation graph, routes, error templates) and reloads when version changes.
CREATE TABLE kb_snapshot (
    id          int PRIMARY KEY CHECK (id = 1),
    version     bigint      NOT NULL,
    indexed_at  timestamptz NOT NULL DEFAULT now(),
    base        jsonb       NOT NULL
);

-- Documents cut at their headings, for search_service_docs.
-- env is '' for platform documents, which are the same in every environment.
CREATE TABLE kb_sections (
    env      text NOT NULL,
    owner    text NOT NULL,  -- 'platform', 'ui', or a service name
    doc      text NOT NULL,  -- '01-ringkasan', 'usecase/po-buat'
    ord      int  NOT NULL,
    heading  text NOT NULL,
    body     text NOT NULL,
    tsv      tsvector GENERATED ALWAYS AS (
        setweight(to_tsvector('indonesian'::regconfig, heading), 'A') ||
        setweight(to_tsvector('indonesian'::regconfig, body), 'B')
    ) STORED,
    PRIMARY KEY (env, owner, doc, ord)
);
CREATE INDEX kb_sections_tsv_idx ON kb_sections USING gin (tsv);
