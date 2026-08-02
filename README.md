# healthpoll-cli

Small Go CLI I wrote to check a handful of local health endpoints without opening five terminal tabs. It reads a tiny INI file, calls each URL, and prints a compact table.

## What it does
- Loads endpoint names, URLs, and optional timeouts from `endpoints.ini`.
- Uses one `http.Client` per run and gives each request its own timeout.
- Prints `OK` for 2xx responses and `FAIL` for transport errors or non-2xx codes.
- Shows status code, latency in milliseconds, and the URL that was checked.
- Can run once with `--once`, or keep polling with `--interval`.

## Example config
```ini
[api]
url = http://127.0.0.1:8080/health
timeout = 2s

[worker]
url = http://127.0.0.1:9090/healthz
```

## Run
```sh
git clone https://github.com/laeushaberdnik/healthpoll-cli
cd healthpoll-cli
go run . endpoints.ini --interval 5s
```

Sample output:
```text
NAME    STATUS  CODE  LATENCY  URL
api     OK      200   14ms     http://127.0.0.1:8080/health
worker  FAIL    503   8ms      http://127.0.0.1:9090/healthz

1/2 healthy
```

## Notes and limits
- The INI parser is intentionally small: sections, `url`, `timeout`, comments with `#` or `;`.
- Unknown keys are errors so typos do not get ignored silently.
- It does not retry. If a check fails, the next polling round tries again.
- Response bodies are read up to 2 KB and then discarded; only status matters.
- The CLI exits non-zero when the config is bad, but polling failures are reported in the table.

## Tests
```sh
go test ./...
```
