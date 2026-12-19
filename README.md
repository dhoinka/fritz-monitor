# FRITZ!Box monitor

A self-hosted dashboard and Prometheus exporter for FRITZ!Box WAN traffic and router status. The monitor reads data over TR-064 and stores readings in SQLite.

Enable TR-064 application access on the router and use a FRITZ!Box account with permission to read router information.

## Run with Docker

Copy [`.env.example`](.env.example) to `.env` and set your router credentials. For Docker's `--env-file`, enter values without surrounding quotes (Docker passes quotes literally). Set `FRITZ_URL` if your router uses a different address; it must be reachable from the container.

```sh
docker build -t fritz-monitor .
docker volume create fritz-monitor-data
docker run --rm --name fritz-monitor --env-file .env \
  -p 127.0.0.1:8080:8080 \
  -v fritz-monitor-data:/data fritz-monitor
```

Open [http://127.0.0.1:8080/](http://127.0.0.1:8080/). The named volume preserves readings when the container is removed. If you substitute a bind mount, make it writable by the container's UID/GID `10001:10001`. The dashboard and APIs have no login; keep the loopback port mapping unless you put them behind authenticated access.

## Run from source

Use the Go version in [`go.mod`](go.mod). Run `go run ./cmd/fritz-monitor` from the project root. The monitor loads an optional `.env` from the working directory at startup. Existing environment variables take precedence. Restart after editing the file.

```dotenv
FRITZ_USER=your-username
FRITZ_PASSWORD='your-password'
# FRITZ_URL=http://192.168.178.1:49000
```

Alternatively, use this zsh prompt to supply credentials for one run.

```zsh
(
  read 'FRITZ_USER?Router username: '
  read -rs 'FRITZ_PASSWORD?Router password: '
  echo
  export FRITZ_USER FRITZ_PASSWORD
  go run ./cmd/fritz-monitor
)
```

Open http://127.0.0.1:8080/ or fetch the latest JSON from `/api/status`. Set `FRITZ_LISTEN_ADDR` to override the default listening address (`127.0.0.1:8080` from source, `0.0.0.0:8080` inside the container). Stop with Ctrl+C. Restart after correcting an access denial.

The default FRITZ_URL is http://192.168.178.1:49000. HTTP Digest leaves monitoring data unencrypted. Use only on a trusted LAN or set FRITZ_URL to an HTTPS origin such as https://fritz.box:49443 with a trusted, matching certificate.

One collector polls every five seconds. Rates in decimal Mbps need two successful samples. Known hosts include inactive entries. Every successful poll is saved to SQLite. The dashboard displays the latest 100 readings. Slow polls skip overlapping runs. `/api/status` returns only the latest snapshot and error field. During startup or a polling error it returns HTTP 503 with an error message and the last good snapshot if available.

Run `go test ./...` for tests with a simulated router. See [AVM interfaces](https://avm.de/schnittstellen/) for TR-064 service specifications.

## SQLite storage

The monitor creates `fritz-monitor.db` in the working directory when run from source, or in `/data` in Docker. Set `FRITZ_DB_PATH` to change the path. Readings survive restarts and are never automatically deleted. Allow for up to 17,280 readings per day. The database includes your WAN IP address. Keep the file and SQLite sidecars private.

After editing SQL in `internal/db/migrations/` or `internal/db/queries/`, run `sqlc generate` from the repository root (tested with sqlc 1.31.1). The `internal/db` package contains generated queries and handwritten SQLite setup in `sqlite.go`. The sibling `internal/storage` package maps rows to router readings and provides insert, recent and history operations.

### GET /api/metrics

Returns all retained snapshots as a JSON array, oldest first. Optionally filter by duration with `GET /api/metrics?range=24h`. The `range` parameter accepts positive Go durations such as `30s`, `5m` or `24h`. Empty or invalid values return HTTP 400.

Without a range, the server streams the entire database history. Use a range to reduce transfer size. During an outage, matching readings remain available. No matches returns `[]`.

### GET /api/prometheus

Prometheus can scrape the latest in-memory reading from the same host.

```yaml
scrape_configs:
  - job_name: fritz-monitor
    metrics_path: /api/prometheus
    scrape_interval: 5s
    static_configs:
      - targets: ["127.0.0.1:8080"]
```

The endpoint returns HTTP 200 even during router outages. `fritz_up` reports poll success and `fritz_wan_connected` reports WAN connectivity. Failed polls suppress stale measurements but retain `fritz_last_success_timestamp_seconds` when available. Traffic rates use bits per second. The raw byte counters can wrap or reset.

## License

[MIT](LICENSE)
