# Folio

A GraphQL API for managing articles through an editorial publishing workflow — create drafts, iterate, publish.

Built with Go, GraphQL, and PostgreSQL. Runs entirely via Docker.

---

## Stack

| Layer      | Technology                        |
|------------|-----------------------------------|
| Language   | Go 1.22                           |
| API        | GraphQL (`graph-gophers/graphql-go`) |
| Database   | PostgreSQL 16                     |
| Container  | Docker + Docker Compose           |

---

## Quick start

```bash
git clone https://github.com/itsjohnsaurabh/folio.git
cd folio
docker compose up --build
```

API: `http://localhost:8080/graphql`  
Health: `http://localhost:8080/health`

No Go installation required — the Dockerfile handles the build inside a `golang:1.22-alpine` container and produces a minimal Alpine runtime image.

---

## API reference

All requests are `POST /graphql` with `Content-Type: application/json`.

### Schema

```graphql
type Query {
  articles(status: Status): [Article!]!
  article(id: ID!): Article
}

type Mutation {
  createArticle(input: CreateArticleInput!): Article!
  updateArticle(id: ID!, input: UpdateArticleInput!): Article!
  publishArticle(id: ID!): Article!
  deleteArticle(id: ID!): Boolean!
}

type Article {
  id:        ID!
  title:     String!
  body:      String!
  author:    String!
  status:    Status!
  tags:      [String!]!
  createdAt: String!
  updatedAt: String!
}

enum Status { DRAFT  PUBLISHED }

input CreateArticleInput {
  title:  String!
  body:   String!
  author: String!
  tags:   [String!]
}

input UpdateArticleInput {
  title: String
  body:  String
  tags:  [String!]
}
```

### Examples

**Create an article**
```graphql
mutation {
  createArticle(input: {
    title:  "The Future of Open Source"
    body:   "Open source has transformed how software is built..."
    author: "Jane Smith"
    tags:   ["tech", "open-source"]
  }) {
    id
    status
    createdAt
  }
}
```

**List all drafts**
```graphql
query {
  articles(status: DRAFT) {
    id
    title
    author
    tags
  }
}
```

**Publish an article** (DRAFT → PUBLISHED, one-way)
```graphql
mutation {
  publishArticle(id: "your-uuid") {
    id
    status
    updatedAt
  }
}
```

**Update title and tags**
```graphql
mutation {
  updateArticle(id: "your-uuid", input: {
    title: "Revised Title"
    tags:  ["tech", "golang", "graphql"]
  }) {
    id
    title
    updatedAt
  }
}
```

**Delete**
```graphql
mutation {
  deleteArticle(id: "your-uuid")
}
```

### curl

```bash
# Create
curl -s -X POST http://localhost:8080/graphql \
  -H "Content-Type: application/json" \
  -d '{
    "query": "mutation { createArticle(input: { title: \"Hello\" body: \"World\" author: \"Jane\" tags: [\"news\"] }) { id status } }"
  }'

# List published
curl -s -X POST http://localhost:8080/graphql \
  -H "Content-Type: application/json" \
  -d '{"query": "{ articles(status: PUBLISHED) { id title author } }"}'
```

---

## Project structure

```
folio/
├── cmd/
│   └── server/
│       └── main.go          # Entry point — HTTP server, DB init, routing
├── internal/
│   ├── graph/
│   │   ├── schema.go        # GraphQL SDL (schema definition)
│   │   └── resolver.go      # Query and mutation resolvers
│   └── store/
│       └── store.go         # All PostgreSQL queries
├── migrations/
│   └── 001_init.sql         # Tables + trigger — applied automatically on startup
├── Dockerfile               # Multi-stage: golang:1.22-alpine → alpine:3.19
├── docker-compose.yml       # App + PostgreSQL with healthcheck
└── .env.example             # Environment variable reference
```

---

## Data model

```
articles
  id          UUID PRIMARY KEY   (gen_random_uuid())
  title       TEXT NOT NULL
  body        TEXT NOT NULL
  author      TEXT NOT NULL
  status      TEXT               DRAFT | PUBLISHED
  created_at  TIMESTAMPTZ        default NOW()
  updated_at  TIMESTAMPTZ        auto-updated via trigger

article_tags
  article_id  UUID  →  articles.id  (CASCADE DELETE)
  tag         TEXT
  PRIMARY KEY (article_id, tag)
```

Status is one-way: `DRAFT → PUBLISHED`. There is no unpublish — deliberate, to reflect standard editorial practice.

---

## Design decisions

**Why `graph-gophers/graphql-go` over `gqlgen`?**  
`gqlgen` requires a code-generation step (`go generate`) which complicates Docker builds and local setup. `graph-gophers/graphql-go` is schema-first with zero codegen — the schema string is the source of truth and resolvers are plain Go structs. Simpler dependency graph, same expressiveness.

**Why run migrations from the binary?**  
For a service this size, a migration runner adds a dependency and a deployment step for no gain. The migration SQL uses `CREATE TABLE IF NOT EXISTS` and `CREATE OR REPLACE`, making it idempotent — safe to run on every startup.

**Why a separate `article_tags` table over a PostgreSQL array?**  
A junction table keeps tags first-class: they're indexable, filterable by SQL, and don't require array operator knowledge to query. The tradeoff is an extra round-trip per article fetch, acceptable at this scale.

---

## Running without Docker

Requires Go 1.22+ and PostgreSQL.

```bash
cp .env.example .env
# set DATABASE_URL in .env

go run ./cmd/server
```

---

## Environment variables

| Variable       | Default | Description                    |
|----------------|---------|--------------------------------|
| `DATABASE_URL` | —       | PostgreSQL DSN (required)      |
| `PORT`         | `8080`  | Port the HTTP server binds to  |
