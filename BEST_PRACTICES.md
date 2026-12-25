# Best Practices & Known Issues

Minimum engineering standards and verified known issues for **be-realtime-chat-app** (Go monorepo with 7 microservices, shared `services/commoner`, and `proto/` contracts).

---

## 1. Architecture & Repo Layout

- **Monorepo structure**:
  - `proto/` — gRPC `.proto` definitions and generated `*.pb.go` stubs (`userpb`, `roompb`, `querypb`).
  - `services/commoner/` — shared utilities (Consul discovery, gRPC dialer, zap logger, validator, error helpers, constants).
  - `services/<name>-svc/` — standalone services (`user-svc`, `room-svc`, `chat-realtime-svc`, `chat-ingestion-svc`, `chat-command-cql-svc`, `chat-command-elastic-svc`, `chat-query-svc`).
- **Clean Architecture per service**:
  `cmd/` (wiring) → `internal/delivery/` (HTTP/WS/gRPC/Kafka/NATS) → `internal/usecase/` (business logic) → `internal/repository/` & `internal/adapter/` (DB, cache, external services).
- **Dependency direction**: `usecase` depends on interfaces (`repository`, `adapter`), never on concrete transport or database drivers.

---

## 2. Minimum Best Practices

### Configuration & Secrets
- Keep `.env.example` up to date at the root and in every service directory; never commit real `.env` files or production passwords.
- Load all config via `services/commoner/utils` / `internal/config` and fail fast on missing required env vars at startup.

### Error Handling & Nil Safety
- Always return or handle errors before dereferencing returned pointers (especially gRPC responses and repository results).
- When type-asserting `*helper.AppError`, always handle the `else` branch so unexpected errors are returned rather than swallowed.
- Verify every constructor assigns all injected fields (e.g., `customValidator`, `log`, `adapters`).

### Concurrency & WebSocket Safety
- Serialize all WebSocket writes and closes through a single mutex (`SafeWriteJSON` / `SafeClose`) — `gofiber/contrib/websocket` does not support concurrent writers.
- Use `context.Context` or a single owner calling `close(done)` to stop goroutines; avoid sending on unbuffered `done` channels from multiple exit paths to prevent deadlocks.

### Messaging & Persistence (NATS, Kafka, ScyllaDB, Elasticsearch)
- **Backpressure**: Keep NATS-to-Kafka ingestion bounded (buffered channel in `chat-ingestion-svc`) and handle channel saturation explicitly.
- **Timestamps**: Prefer UTC (`time.Now().UTC()`) for stored/wire timestamps (`RFC3339Nano`) and convert to local timezones only at the presentation layer.
- **Elasticsearch**: Use bulk/batch indexing in `chat-command-elastic-svc` instead of single-document inserts under load.
- **Migrations**: Keep migration filenames free of spaces and ensure both `.up` and `.down` scripts are valid and tested.

### Service Discovery & Graceful Shutdown
- Register gRPC services with Consul on startup and always deregister on `SIGINT`/`SIGTERM` before calling `app.Shutdown()` and `grpcServer.GracefulStop()`.
- Propagate `ctx` from `signal.NotifyContext` into background workers, consumers, and health-check loops.

### Code Hygiene & Testing
- Use `services/commoner/logs` (Zap) consistently instead of mixing `fmt.Println` / stdlib `log.Println` in hot paths.
- Regenerate protobufs via `Makefile` (`make generate-proto-*`) whenever `.proto` files change.
- Add unit tests (`*_test.go`) for `usecase` and `delivery` layers using mocked interfaces before adding new features.
- Avoid leaving duplicate files (`* copy.go`) or dead code in `internal/`.

---

## 3. Known Issues

| Severity | Area | Issue | Location |
| --- | --- | --- | --- |
| **High** | Build / Toolchain | `github.com/bytedance/sonic@v1.13.3` fails to compile on Go 1.24+ (`undefined: GoMapIterator`). Pin Go `1.23.9` or upgrade `sonic`. | `go.mod` |
| **High** | `chat-query-svc` | `NewQueryUseCase` does not assign `customValidator: customValidator`, causing a nil pointer dereference panic in `SearchMessages`. | `services/chat-query-svc/internal/usecase/query_usecase.go` |
| **High** | `chat-realtime-svc` | `Subscriber` logs `GetTenLatestMessage` errors without returning and immediately dereferences `latestMessagesPb.Message` (nil pointer panic). | `services/chat-realtime-svc/internal/websockets/user_client.go` |
| **High** | `chat-realtime-svc` | `Publisher` sends on unbuffered `done` channel while `JoinRoom` also calls `close(done)`; if `Subscriber` exits early, `Publisher` can deadlock. | `services/chat-realtime-svc/internal/websockets/user_client.go`, `services/chat-realtime-svc/internal/usecase/chat_usecase.go` |
| **Medium** | `chat-realtime-svc` | `JoinRoom` only returns `*helper.AppError` from `roomAdapter.GetRoom`; any other error falls through and panics on `room.Room.GetId()`. | `services/chat-realtime-svc/internal/usecase/chat_usecase.go` |
| **Medium** | Infra / Search | `elasticsearch` and `kibana` are commented out in `docker-compose.yaml`; `chat-command-elastic-svc` currently does single-doc inserts instead of batching. | `docker-compose.yaml`, `services/chat-command-elastic-svc/internal/usecase/persist.go` |
| **Low** | Tooling / Hygiene | `room-migrate-down-to-zero` in `Makefile` is missing `postgres ${DB_URL} down-to 0`. | `Makefile` |
| **Low** | Tooling / Hygiene | Leftover duplicate file `message_cql_repository copy.go` and stray space in CQL migration filename `20250613090588_create_message_table .down.cql`. | `services/chat-query-svc/internal/repository/`, `services/chat-command-cql-svc/db/migrations/` |
| **Low** | Testing / Ops | No `*_test.go` unit/integration tests and no service Dockerfiles yet (tracked in `readme.md` milestones). | Repository-wide |
