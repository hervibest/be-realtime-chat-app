CREATE TABLE messaging_service.messages_by_user (
    user_id text,
    created_at timeuuid,
    message_id text,
    room_id text,
    content text,
    is_read boolean,
    read_at timestamp,
    PRIMARY KEY ((user_id), created_at, message_id)
) WITH CLUSTERING ORDER BY (created_at DESC);