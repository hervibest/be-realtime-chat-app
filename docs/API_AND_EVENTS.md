# API, gRPC & Event Reference

For full request/response examples, see the Postman documentation linked in `readme.md`.

---

## 1. REST & WebSocket Endpoints

### `user-svc` (`:8001`)
| Method | Path | Auth | Description |
| --- | --- | --- | --- |
| `POST` | `/api/v1/user/register` | Public | Register a new user |
| `POST` | `/api/v1/user/login` | Public | Authenticate and receive JWT |
| `GET` | `/api/v1/users/current` | Bearer | Get current authenticated user |
| `POST` | `/api/v1/users/logout` | Bearer | Logout and invalidate session |

### `room-svc` (`:8002`)
| Method | Path | Auth | Description |
| --- | --- | --- | --- |
| `POST` | `/api/v1/room/` | Bearer | Create a new chat room |
| `GET` | `/api/v1/room/` | Bearer | List all active rooms |
| `GET` | `/api/v1/room/owned` | Bearer | List active rooms owned by current user |
| `DELETE` | `/api/v1/room/:roomUUID` | Bearer | Delete an owned room (broadcasts close event) |

### `chat-realtime-svc` (`:8003`)
| Method | Path | Auth | Description |
| --- | --- | --- | --- |
| `GET` (WS) | `/api/v1/chat/join/:roomID` | Bearer | Upgrade to WebSocket, receive latest 10 messages, and exchange live room messages (`roomID` must be a valid ULID) |

### `chat-query-svc` (`:8004`)
| Method | Path | Auth | Description |
| --- | --- | --- | --- |
| `GET` | `/api/v1/room/:roomID/message` | Bearer | Search historical messages in a room (Elasticsearch) |

---

## 2. Internal gRPC Contracts (`proto/`)

| Proto File | Service | RPC Method | Purpose |
| --- | --- | --- | --- |
| `proto/user.proto` | `UserService` | `AuthenticateUser(AuthenticateRequest) → AuthenticateResponse` | Validates JWT and returns `User { id, username, email }` |
| `proto/room.proto` | `RoomService` | `GetRoom(GetRoomRequest) → GetRoomResponse` | Validates room existence and returns `Room { id, uuid, name, user_id }` |
| `proto/query.proto` | `QueryService` | `GetTenLatestMessage(GetTenLatestMessageRequest) → GetTenLatestMessageResponse` | Returns up to 10 latest `Message` records from ScyllaDB |

Regenerate stubs after editing `.proto` files:
```bash
make generate-proto-user
make generate-proto-room
make generate-proto-query
```

---

## 3. Messaging & Event Contracts

### NATS Subjects
- **`room.<roomID>`**:
  - Published by `chat-realtime-svc` for live chat messages (`RoomStatus: active`).
  - Published by `room-svc` when a room is deleted (`RoomStatus: closed`).
  - Consumed by `chat-realtime-svc` (fanout to WebSockets) and `chat-ingestion-svc` (forwarding to Kafka).

### Kafka Topics
- **`message`** (produced by `chat-ingestion-svc`, consumed by `chat-command-cql-svc` and `chat-command-elastic-svc`).

### Core `Message` Event Payload
```json
{
  "id": "01J...",
  "uuid": "550e8400-e29b-41d4-a716-446655440000",
  "room_id": "01J...",
  "room_status": "active",
  "user_id": "01J...",
  "username": "alice",
  "content": "hello world",
  "created_at": "2026-12-25T13:30:00.000000Z"
}
```
