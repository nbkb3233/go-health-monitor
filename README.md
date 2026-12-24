# Go Health Monitor

A small personal Go learning project that checks whether a web service responds with HTTP 200.

## What I am practicing

- Variables and simple functions
- HTTP GET requests
- If/else decisions
- Basic error handling and exit codes
- A simple unit test

## Run locally

Requires Go 1.22 or newer. Start a local web server in one terminal (Python 3 required):

```bash
python -m http.server 8080 --bind 127.0.0.1
```

In a second terminal, from this repository:

```bash
go run .
go test ./...
```

Expected output when the server is responding:

```text
Service is healthy
```

Stop the web server and run the Go program again. It should report a connection failure. You can pass another endpoint, such as `go run . https://example.com`.

## How it works

The program sends a GET request with a five-second timeout. If the response code is 200, it prints a healthy message. Otherwise, it reports the failure and returns a nonzero exit code. The unit test checks the status-code decision.

This is an introductory personal demo, not a production monitoring system. The included GitHub Actions workflow runs Go tests and go vet after upload.
