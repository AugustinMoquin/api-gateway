# api-gateway

[![CI](https://github.com/AugustinMoquin/api-gateway/actions/workflows/ci.yml/badge.svg)](https://github.com/AugustinMoquin/api-gateway/actions/workflows/ci.yml)

A small reverse proxy / API gateway in Go. It forwards requests to upstream
services based on path prefixes, with API-key auth and per-client rate limiting
in front.

## Features

- Prefix-based routing to multiple upstreams (`httputil.ReverseProxy`)
- API-key auth via the `X-API-Key` header
- Per-client token-bucket rate limiting (keyed by API key, or IP if none)
- Structured request logs (`log/slog`), `/healthz` endpoint, graceful shutdown

## Config

Copy `config.example.yaml` to `config.yaml` and edit:

```yaml
listen: ":8080"
rate_limit:
  requests_per_second: 5
  burst: 10
api_keys:
  - dev-local-key
routes:
  - prefix: /httpbin/
    upstream: https://httpbin.org
```

## Run

```sh
go run ./cmd/gateway -config config.yaml
```

```sh
curl -H "X-API-Key: dev-local-key" http://localhost:8080/httpbin/get
```

## Test

```sh
go test ./...
```
