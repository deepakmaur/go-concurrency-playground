# Concurrent Analytics Service

A lightweight in-memory analytics service written in **Go**, designed to demonstrate safe concurrent programming with Go’s synchronization primitives.

This project is not about production scalability — it’s about **learning concurrency the right way**.

---

##  Why This Project?

Concurrency is one of Go’s superpowers. This project shows how to:

- Safely share state between goroutines
- Use `sync.RWMutex` to protect maps
- Use `sync/atomic` for lock-free counters
- Synchronize goroutines with `sync.WaitGroup`
- Pass messages with channels

---

##  Project Layout

```
concurrent-analytics/
├── main.go          # Entry point, load simulation + HTTP server
├── cache/           # RWMutex-protected map
│   └── cache.go
├── counter/         # Atomic global counter
│   └── counter.go
├── logger/          # Channel-based logger
│   └── logger.go
├── handlers/        # HTTP handlers
│   └── handlers.go
├── utils/           # Helpers for JSON & error responses
│   └── utils.go
```

---

##  Concurrency Primitives in Action

###  RWMutex (Cache)
Protects a shared `map[string]int`:
- `Lock()` for writes
- `RLock()` for reads
- Multiple readers allowed, but only one writer at a time

### ⚡ Atomic Counter
Global request counter using:
```go
atomic.AddInt64()
atomic.LoadInt64()
```
- Lock-free
- Perfect for simple numeric counters

### ⏳ WaitGroup
Simulates concurrent load:
- Spawns N goroutines
- Waits until all complete
- Ensures correctness under stress

### 📡 Channel Logger
Background goroutine listens on a channel:
```go
logChan <- "message"
```
- Demonstrates message passing
- Decouples logging from request handling

---

## 🌐 Endpoints

### `GET /home?url=/example`
Increments:
- Per-URL counter (RWMutex)
- Global counter (atomic)

Response:
```json
{
  "updatedCounter": 5,
  "updatedGlobalCounter": 12
}
```

### `GET /visits`
Returns:
- Global request count
- All cached URL visit counts
```json
{
    "All cached data with there count": {
        "/home": 20000
    },
    "Global Atomic Value": 10000
}
```
---

## 🧪 Load Simulation

Before serving requests, the project simulates concurrent traffic:

```go
simulateLoad(100)
```

This validates:
- RWMutex correctness
- Atomic counter correctness
- Race condition safety


---

##  Running the Project

```bash
go mod tidy
go run .
```

Server runs at:
```
http://localhost:8080
```

---

## Learning's

- Why maps are not thread-safe in Go
- How `RWMutex` allows safe concurrent reads/writes
- When atomic operations are better than locks
- How goroutines interact with shared memory
- Why `WaitGroup` is essential for lifecycle synchronization
- How channels enable safe communication between goroutines

---

##  Future Improvements (In progress)

- Add `TopN()` endpoint with sorting
- Benchmark with `testing.B`
- Add real HTTP load testing (`hey`, `wrk`, `vegeta`)
- Graceful shutdown with `context`
- Persistent storage (e.g., PostgreSQL, Redis)
- Prometheus metrics endpoint

---