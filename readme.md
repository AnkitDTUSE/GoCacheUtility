# Cache Utility (Redis-Inspired Local Cache)

A lightweight Redis-inspired key-value cache built in Go.

This project was created as a learning exercise to understand how in-memory databases like Redis work under the hood. It implements a simple in-memory key-value store with persistence, append-only logging, and manual log compaction.

## Features

* In-memory key-value storage
* Fast key lookup using Go maps
* Persistent storage using CSV files
* Startup recovery from previous cache state
* Append-only write strategy
* Manual log compaction
* Thread-safe operations using `sync.RWMutex`
* Interactive command-line interface

## How It Works

### In-Memory Storage

All data is stored in a Go map while the application is running.

```go
map[string]string
```

This provides near O(1) average lookup and insertion time.

### Persistence

Every `SET` operation is appended to a CSV file.

Example:

```csv
user1,John
user2,Alice
user1,Bob
```

During startup, the cache replays the file from top to bottom and reconstructs the latest state.

### Recovery

When the application starts and an existing database file is found, the user can choose:

* `P` → Persistent Mode (load previous data)
* `C` → Clear Cache (truncate database file)

### Compaction

Since updates are appended rather than overwritten, multiple entries for the same key may exist.

Example:

```csv
name,John
name,Bob
name,Charlie
```

Running:

```text
COMPACT
```

rewrites the file using only the latest values stored in memory:

```csv
name,Charlie
```

This mimics the log compaction approach used by many storage systems.

## Supported Commands

### SET

Store a key-value pair.

```text
SET <KEY> <VALUE>
```

Example:

```text
SET user1 John
```

### GET

Retrieve a value by key.

```text
GET <KEY>
```

Example:

```text
GET user1
```

Output:

```text
key: user1 Value: John
```

### COMPACT

Rewrites the database file using the current in-memory state.

```text
COMPACT
```

### EXIT

Safely exit the application.

```text
EXIT
```

## Example Session

```text
Cache util

HIT 'P' to enter persistent mode or 'C' to clear cache

P
Retrieving Prior data

->SET name John
Value Setted

->GET name
key: name Value: John

->COMPACT
Compaction done

->EXIT
Saving and exiting
```

## Project Structure

```text
.
├── main.go
├── cache.go
├── db.csv
└── README.md
```

## Concepts Learned

This project helped explore:

* Go Maps
* File Handling
* CSV Read/Write Operations
* Concurrency with Mutexes
* Data Persistence
* Append-Only Logging
* Log Compaction
* Command Line Interfaces
* Basic Database Design

## Redis Inspiration

This project is **not a Redis clone**, but it borrows some foundational ideas:

| Redis              | This Project |
| ------------------ | ------------ |
| In-memory storage  | ✅            |
| Key-value database | ✅            |
| Persistence        | ✅            |
| Append-only writes | ✅            |
| Compaction         | ✅            |
| Networking         | ❌            |
| Pub/Sub            | ❌            |
| Replication        | ❌            |
| Clustering         | ❌            |
| Expiry/TTL         | ❌            |

The goal was to understand the core mechanics behind a cache/database system before moving toward more advanced distributed systems concepts.

## Future Improvements

* DELETE command
* Key expiration (TTL)
* Background compaction
* Snapshot support
* HTTP API
* TCP server support
* Concurrent client connections
* Benchmarking and profiling
* Custom storage engine
* Unit tests

## Running the Project

Clone the repository:

```bash
git clone <your-repository-url>
cd <repository-name>
```

Run:

```bash
go run .
```

## Author
```bash
ANKIT PANCHAL
```
Built in Go as a systems programming and database internals project inspired by Redis.
