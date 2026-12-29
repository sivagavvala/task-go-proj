# task-go-proj — Go Microservices with gRPC & GraphQL

A task management backend built as Go microservices communicating over gRPC, fronted by a GraphQL gateway. Dockerized with PostgreSQL.

## Architecture

```
                 ┌─────────────┐
  Client ──────▶ │   Gateway   │  (GraphQL, gqlgen, :8080)
                 └──┬──────┬───┘
                    │      │
              gRPC  │      │  gRPC
                    ▼      ▼
           ┌────────┐  ┌────────┐
           │  Task   │  │  User  │
           │ Service │  │ Service│
           │ :50051  │  │ :50052 │
           └────┬────┘  └────┬───┘
                │            │
                ▼            ▼
            ┌───────────────────┐
            │    PostgreSQL     │
            │   (GORM, :5432)  │
            └───────────────────┘
```

**Gateway** — GraphQL API (gqlgen) that aggregates both services. Clients send GraphQL queries; the gateway fans out to the right gRPC service.

**Task Service** — CRUD + bulk operations, pagination, stats. Protobuf-defined contract (`api/proto/task.proto`).

**User Service** — User management + dashboard (joins user data with their task stats via a gRPC call to Task Service).

## Stack

- **Go 1.27** · gRPC · Protocol Buffers · gqlgen (GraphQL)
- **PostgreSQL** · GORM
- **Docker Compose** (3 services + DB)

## Project Structure

```
task-go-proj/
├── api/proto/              # Protobuf service definitions (source of truth)
├── api/pb/                 # Generated Go code from proto
├── cmd/server/             # Task service entrypoint
├── cmd/user-server/        # User service entrypoint
├── internal/
│   ├── models/             # GORM models (Task, User)
│   ├── repository/         # DB access layer
│   ├── service/            # Business logic
│   └── handlers/           # gRPC handler implementations
├── gateway/
│   ├── graph/schemas/      # GraphQL schemas (.graphqls)
│   ├── graph/resolvers/    # Resolver implementations
│   └── client/             # gRPC client wrappers
├── db/                     # Database connection setup
├── docker-compose.yml      # Full stack: DB + 2 services + gateway
└── Dockerfile.*            # Per-service Dockerfiles
```

## Run

```bash
# Start everything
docker compose up --build

# GraphQL playground at http://localhost:8080
```

### Example queries

```graphql
# Create a user
mutation {
  createUser(input: { name: "Siva", email: "siva@example.com" }) {
    message
    user { id name }
  }
}

# Create a task
mutation {
  createTask(input: { title: "Review PR", description: "Check the auth changes", createdBy: 1 }) {
    message
    task { id title status }
  }
}

# Dashboard — user info + task breakdown
query {
  getUserDashboard(userId: 1) {
    user { name }
    tasks { title status }
    todo
    inProgress
    done
  }
}
```

## Without Docker

```bash
# Start Postgres locally, then:
export DB_HOST=localhost DB_USER=postgres DB_PASS=postgres DB_NAME=taskdb DB_PORT=5432

go run cmd/server/main.go          # Task service on :50051
go run cmd/user-server/main.go     # User service on :50052
go run gateway/cmd/server/main.go  # Gateway on :8080
```
