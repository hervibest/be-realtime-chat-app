# System Architecture

## 1. High-Level Overview

**be-realtime-chat-app** is an event-driven, CQRS-inspired microservices backend for realtime room-based chat.

- **Realtime fanout path** (low latency): WebSocket (`chat-realtime-svc`) ↔ **NATS** (`room.<roomID>`).
- **Async persistence path** (high throughput & durability): **NATS** → `chat-ingestion-svc` (buffered backpressure) → **Kafka** → `chat-command-cql-svc` (**ScyllaDB**) & `chat-command-elastic-svc` (**Elasticsearch**).
- **Read / Query path**: `chat-query-svc` serves the latest 10 room messages via **gRPC** from ScyllaDB, and historical/search queries via **REST** from Elasticsearch.
- **Control plane**: `user-svc` (auth/sessions) and `room-svc` (room lifecycle) backed by **PostgreSQL** and **Redis**, with **Consul** for gRPC service discovery.

```mermaid
flowchart LR
  Client["Client (HTTP / WebSocket)"]

  subgraph ControlPlane["Control Plane"]
    UserSvc["user-svc\n:8001 HTTP / :50051 gRPC"]
    RoomSvc["room-svc\n:8002 HTTP / :50052 gRPC"]
    PG[("PostgreSQL")]
    Redis[("Redis")]
    Consul["Consul :8500"]
  end

  subgraph RealtimeAndWrite["Realtime & Async Write Path"]
    ChatRT["chat-realtime-svc\n:8003 HTTP+WS"]
    NATS[["NATS Core\nroom.<roomID>"]]
    Ingest["chat-ingestion-svc\n(Worker)"]
    Kafka[["Kafka\nmessage topic"]]
    CmdCQL["chat-command-cql-svc\n(Worker)"]
    CmdES["chat-command-elastic-svc\n(Worker)"]
  end

  subgraph ReadPath["Query Path"]
    QuerySvc["chat-query-svc\n:8004 HTTP / :50054 gRPC"]
    Scylla[("ScyllaDB")]
    ES[("Elasticsearch")]
  end

  Client -->|REST| UserSvc
  Client -->|REST| RoomSvc
  Client -->|WebSocket| ChatRT
  Client -->|REST Search| QuerySvc

  UserSvc --> PG
  UserSvc --> Redis
  RoomSvc --> PG
  RoomSvc --> Redis
  RoomSvc -.->|Room closed event| NATS

  ChatRT -->|gRPC Auth / Room / Latest 10| UserSvc
  ChatRT -->|gRPC| RoomSvc
  ChatRT -->|gRPC| QuerySvc
  ChatRT <-->|Pub/Sub| NATS

  NATS --> Ingest --> Kafka
  Kafka --> CmdCQL --> Scylla
  Kafka --> CmdES --> ES

  QuerySvc --> Scylla
  QuerySvc --> ES
  QuerySvc -->|gRPC Auth / Room| UserSvc
  QuerySvc -->|gRPC| RoomSvc
```

---

## 2. Service Topology

| Service | Delivery | Ports | Primary Stores / Brokers | Responsibility |
| --- | --- | --- | --- | --- |
| `user-svc` | REST + gRPC | `8001` / `50051` | PostgreSQL, Redis | User registration, login, logout, JWT + Redis session validation |
| `room-svc` | REST + gRPC | `8002` / `50052` | PostgreSQL, Redis, NATS | Room CRUD, active/owned room listing, broadcasts room-closed events to NATS |
| `chat-realtime-svc` | REST + WebSocket | `8003` | NATS, gRPC clients | Upgrades room joins to WebSocket, sends latest 10 messages, fans out live messages via NATS |
| `chat-ingestion-svc` | Worker | — | NATS, Kafka | Subscribes to NATS room subjects, buffers messages for backpressure, produces to Kafka |
| `chat-command-cql-svc` | Worker | — | Kafka, ScyllaDB | Consumes Kafka messages and persists to ScyllaDB (`messages_by_room` & `messages_by_user`) |
| `chat-command-elastic-svc` | Worker | — | Kafka, Elasticsearch | Consumes Kafka messages and indexes into Elasticsearch for search & history |
| `chat-query-svc` | REST + gRPC | `8004` / `50054` | ScyllaDB, Elasticsearch | Serves latest 10 messages (gRPC/ScyllaDB) and historical search (REST/Elasticsearch) |

---

## 3. End-to-End Message Flow

1. **Authenticate**: User registers/logs in via `user-svc`, receiving a JWT cached in Redis.
2. **Create / Discover Room**: User creates or lists active rooms via `room-svc`.
3. **Join Room (WebSocket)**:
   - Client connects to `GET /api/v1/chat/join/:roomID` on `chat-realtime-svc`.
   - Middleware authenticates the token via `user-svc` (gRPC).
   - `chat-realtime-svc` validates the room via `room-svc` (gRPC), subscribes to NATS `room.<roomID>`, fetches the latest 10 messages from `chat-query-svc` (gRPC), and streams them to the client.
4. **Send & Fanout**:
   - Client sends a WebSocket message → `chat-realtime-svc` assigns a ULID + UUID + timestamp and publishes to NATS `room.<roomID>`.
   - All connected subscribers in that room receive the message over WebSocket.
5. **Async Persistence**:
   - `chat-ingestion-svc` consumes from NATS through a buffered channel and produces to Kafka.
   - `chat-command-cql-svc` writes to ScyllaDB (for fast latest-N reads and per-user message views).
   - `chat-command-elastic-svc` indexes into Elasticsearch (for full-text/historical search).
6. **Room Closure**:
   - When an owner deletes a room in `room-svc`, a `closed` room event is published to NATS `room.<roomID>`, instructing `chat-realtime-svc` to notify and close active WebSocket connections.

---

## 4. Internal Service Structure

Every service follows a consistent Clean Architecture layout:

```text
services/<service-name>/
├── cmd/
│   ├── web/main.go        # HTTP/gRPC server bootstrap & graceful shutdown
│   └── worker/main.go     # NATS/Kafka worker bootstrap
├── db/migrations/         # SQL (goose) or CQL migrations
└── internal/
    ├── config/            # DB, Redis, NATS, Kafka, Fiber, Server config
    ├── delivery/          # HTTP controllers/routes/middleware, gRPC handlers, consumers
    ├── usecase/           # Business logic & orchestration
    ├── repository/        # Data access (PostgreSQL, ScyllaDB, Elasticsearch)
    ├── adapter/           # External gRPC clients, NATS/Kafka/Redis/JWT adapters
    ├── entity/            # Storage entities
    └── model/             # Request/response DTOs, converters, event payloads
```

Shared cross-cutting code lives in `services/commoner/` (Consul registry, gRPC dialer, Zap logger, validator, Fiber/AppError helpers, constants).
