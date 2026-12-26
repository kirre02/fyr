# Fyr

A self-hosted uptime monitor written in Go. Fyr checks your URLs on an interval and shows their status on a web page that updates live.

## Features

- Concurrent checks with per-request timeouts
- Live updates using Server-Sent Events and htmx
- Status code, response time and uptime for the last 24 hours
- History stored in SQLite, with embedded goose migrations
- Graceful shutdown

A URL counts as **up** when the final response (after redirects) has a 2xx or 3xx status.

## Configuration

Create `fyr-config.json`:

```json
{
  "urls": ["https://go.dev", "https://github.com"],
  "interval": "10s",
  "timeout": "5s"
}
```

Durations use Go's format, such as `30s` or `1m`. Unknown fields are rejected. Restart Fyr after changing the file.

| Variable | Description | Default |
| --- | --- | --- |
| `FYR_CONFIG` | Path to the config file | `fyr-config.json` |
| `FYR_ADDR` | Listen address | `localhost:8080` |
| `FYR_DB_PATH` | Path to the SQLite database | `fyr/fyr.db` in your user config directory |

## Run with Go

Requires the Go version listed in `go.mod`.

```bash
go run ./cmd/fyr
```

Then open <http://localhost:8080>.

## Run with Docker

```bash
docker build -t fyr .
docker run --rm \
  -p 127.0.0.1:8080:8080 \
  -v "$(pwd)/fyr-config.json:/config/fyr-config.json:ro" \
  -v fyr-data:/data \
  fyr
```

To monitor a service running on your own machine, use `host.docker.internal` instead of `localhost`. On Linux, also add `--add-host=host.docker.internal:host-gateway`.

## Security

Fyr has no authentication. Keep it bound to `127.0.0.1` unless you put it behind something that handles access control.

The web page loads htmx from jsDelivr, so the browser needs internet access for live updates.

## Development

```bash
go vet ./...
go test -race ./...
```

| Path | Contents |
| --- | --- |
| `cmd/fyr` | Application entry point |
| `internal/checker` | Checks a single URL |
| `internal/scheduler` | Runs checks on an interval |
| `internal/config` | Loads and validates the config file |
| `internal/store` | Latest result per URL, in memory |
| `internal/storage` | Check history in SQLite |
| `internal/server` | Web page and event stream |