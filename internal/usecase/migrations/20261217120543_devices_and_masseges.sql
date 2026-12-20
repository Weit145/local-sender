-- +goose Up
CREATE TABLE devices (
    id TEXT NOT NULL PRIMARY KEY,
    address TEXT NOT NULL
);

CREATE TABLE messages (
    id TEXT NOT NULL PRIMARY KEY,
    device_id TEXT NOT NULL,
    outgoing BOOLEAN NOT NULL DEFAULT FALSE,
    msg TEXT NOT NULL,
    create_at DATETIME NOT NULL,
    CONSTRAINT fk_device_id
        FOREIGN KEY (device_id) REFERENCES devices(id)
        ON DELETE CASCADE
        ON UPDATE RESTRICT
);

CREATE INDEX messages_device_history_idx
    ON messages (device_id, create_at, id);

-- +goose Down
DROP TABLE messages;
DROP TABLE devices;
