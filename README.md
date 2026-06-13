# prompt-router

`prompt-router` is a small Go HTTP service for routing prompt requests to named handlers. A rules file maps text prefixes to handler names, and the server logs every routing decision as a single line.

## Quick start

Write a rules file:

```ini
# prefix = handler
support: = support-handler
code: = code-handler
billing: = billing-handler
default = fallback-handler
```

Start the server:

```sh
go run . serve --rules routes.ini --addr 127.0.0.1:8080
```

Send a prompt:

```sh
curl -s http://127.0.0.1:8080/route \
  -H 'content-type: application/json' \
  -d '{"prompt":"code: add a unit test"}'
```

The response is JSON:

```json
{"prompt":"code: add a unit test","handler":"code-handler","prefix":"code:","length":21,"matched":true}
```

The server also prints a log line to stdout:

```text
route prompt="code: add a unit test" handler="code-handler" prefix="code:" matched=true
```

## How it works

Rules are read once at startup. Lines beginning with `#` are ignored. Each rule uses `prefix = handler`; the special `default` key is required and is used when no prefix matches. When several prefixes match, the longest one wins. The `/healthz` endpoint returns `ok`.

## Options

| Flag | Default | Purpose |
| --- | --- | --- |
| `--rules` | `routes.ini` | Path to the prefix rules file |
| `--addr` | `127.0.0.1:8080` | HTTP listen address |

The `route` command performs one lookup without starting a server:

```sh
go run . route --rules routes.ini --prompt "support: reset password"
```

## Output format

The `/route` endpoint accepts `POST` requests with a JSON body containing `prompt`. Successful responses contain `prompt`, `handler`, `prefix`, `length`, and `matched`. Empty prompts and invalid JSON return HTTP 400. A missing default route or malformed rule line stops startup with an error.

## Development

Run the tests and vet checks:

```sh
go test ./...
go vet ./...
```

Source and issues: https://github.com/ltima2k/prompt-router

## Limitations

This is a prefix router, not a classifier. Handler names are labels only; the service does not call external models. Rule changes require a restart. The server is intended for local experiments and small internal tools, so it has no authentication or TLS.
