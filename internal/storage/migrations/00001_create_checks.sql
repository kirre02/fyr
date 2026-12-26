-- +goose Up
CREATE TABLE checks (
    id          INTEGER PRIMARY KEY,
    url         TEXT    NOT NULL,
    status      TEXT    NOT NULL,
    status_code INTEGER NOT NULL,
    response_ms INTEGER NOT NULL,
    checked_at  INTEGER NOT NULL,
    error       TEXT    NOT NULL DEFAULT ''
);
CREATE INDEX checks_url_time ON checks (url, checked_at);

-- +goose Down
DROP TABLE checks;
