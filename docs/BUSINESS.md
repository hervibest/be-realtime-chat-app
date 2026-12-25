# Business & Domain Documentation

## 1. Product Goal

Provide a scalable, low-latency realtime chat platform where authenticated users can create chat rooms, join active rooms over WebSockets, exchange messages in real time, and search historical conversations.

---

## 2. Core Domain Entities

| Entity | Owner Service | Storage | Key Attributes |
| --- | --- | --- | --- |
| **User** | `user-svc` | PostgreSQL + Redis | `id` (ULID/UUID), `username`, `email`, hashed password, active session token |
| **Room** | `room-svc` | PostgreSQL + Redis | `id` (ULID), `uuid`, `name`, `user_id` (owner), active/closed lifecycle |
| **Message** | `chat-command-cql-svc` / `chat-command-elastic-svc` | ScyllaDB + Elasticsearch | `id` (ULID), `uuid`, `room_id`, `user_id`, `username`, `content`, `created_at` |

---

## 3. Core User Journeys & Business Rules

### 3.1 Authentication (`user-svc`)
- **Register**: New users sign up with username, email, and password (bcrypt-hashed).
- **Login**: Returns a JWT; session/credentials are cached in Redis for fast validation.
- **Session Validation**: Protected endpoints across all services validate the bearer token via `user-svc` gRPC (`AuthenticateUser`).
- **Logout**: Invalidates the active session in Redis.

### 3.2 Room Management (`room-svc`)
- **Create Room**: Any authenticated user can create a room and becomes its owner (`user_id`).
- **Browse Rooms**: Authenticated users can list all active rooms or only rooms they own (`/owned`).
- **Delete / Close Room**: Only the room owner can delete their room. Deleting a room publishes a room-closed event (`RoomStatusEnumClosed`) to NATS so all active WebSocket participants are notified (`room_deleted`) and disconnected cleanly.

### 3.3 Realtime Messaging (`chat-realtime-svc`)
- **Join Room**:
  - Requires a valid user session and a valid ULID `roomID` that exists in `room-svc`.
  - Upon connecting, the user immediately receives up to the **10 latest messages** from ScyllaDB (via `chat-query-svc`) for context.
- **Send & Receive**:
  - Messages sent over WebSocket are stamped with a sortable ULID, UUID, sender identity (`user_id`, `username`), and timestamp.
  - Messages are fanned out immediately to all users subscribed to the same room via NATS.
- **Persistence Guarantee**:
  - Realtime delivery is decoupled from database writes so slow storage does not block live chat.
  - Messages are persisted asynchronously to both ScyllaDB (indexed by room and by user) and Elasticsearch (for search).

### 3.4 Chat History & Search (`chat-query-svc`)
- **Latest Messages**: Internal gRPC query (`GetTenLatestMessage`) reads from ScyllaDB for fast room-join hydration.
- **Search History**: Authenticated users can query historical messages in a valid room via REST (`GET /api/v1/room/:roomID/message`), backed by Elasticsearch.

---

## 4. Non-Functional Requirements & Roadmap

- **Scalability**: Stateless HTTP/WS services with NATS fanout, Kafka partitioning, and Consul service discovery.
- **Backpressure**: `chat-ingestion-svc` buffers NATS traffic before producing to Kafka.
- **Planned Enhancements** (see `readme.md` milestones):
  - Containerizing all services (Dockerfiles).
  - Redis-based rate limiting and UX chat delay.
  - Batch/bulk indexing for Elasticsearch.
  - Unit, integration, and k6 load testing.
