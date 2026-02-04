# CMPE 273 Week 1 — Lab 1 (Go HTTP)

This folder contains two independent Go services demonstrating a tiny distributed system.

## Services
- Service A (Echo) — localhost:8080
  - GET /health → {"status":"ok"}
  - GET /echo?msg=hello → {"echo":"hello"}

- Service B (Client) — localhost:8081
  - GET /health → {"status":"ok"}
  - GET /call-echo?msg=hello → calls Service A and returns combined JSON

## Logging
- Both services log: service name, endpoint (path+query), status, latency

## Timeouts & Failure
- Service B uses an HTTP client timeout (800ms) when calling Service A.
- If Service A is stopped, Service B returns HTTP 503 and logs the error.

## How to run (two separate terminals)

Terminal 1 — run Service A:
```bash
cd "./go-http/serviceA"
go run main.go
```

Terminal 2 — run Service B:
```bash
cd "./go-http/serviceB"
go run main.go
```

## Testing

Success (both running):

Request:
```bash
curl "http://127.0.0.1:8081/call-echo?msg=hello"
```

Example response:
```json
{"service":"service-b","echo_from_a":"hello"}
```

Failure (stop Service A with Ctrl+C), then run the same curl:

Request:
```bash
curl -i "http://127.0.0.1:8081/call-echo?msg=hello"
```

Example response (Service A down):
```http
HTTP/1.1 503 Service Unavailable
Content-Type: application/json

{"error":"upstream unavailable"}
```

## What makes this distributed?

This system has two independent processes running on separate ports that communicate over the network using HTTP. Each service can be started, stopped, and deployed independently; Service B depends on Service A at runtime via remote calls, demonstrating networked interaction and independent failure modes.

## Screenshot

![run screenshot](go-http/screenshot.png)
