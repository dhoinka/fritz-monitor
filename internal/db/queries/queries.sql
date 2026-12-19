-- name: InsertReading :exec
INSERT INTO readings (
    create_at, model, firmware, wan_status, ip, uptime, wan_seconds,
    received, sent, hosts, download, upload, warnings
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: Recent :many
SELECT * FROM readings ORDER BY create_at DESC, id DESC LIMIT ?;

-- name: Page :many
SELECT * FROM readings
WHERE (create_at, id) > (sqlc.arg(after_ns), sqlc.arg(after_id))
  AND create_at <= sqlc.arg(end_ns)
ORDER BY create_at, id LIMIT 512;
