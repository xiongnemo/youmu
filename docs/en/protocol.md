# Communication Protocol

This page describes the protocol surfaces that are currently mounted or implemented. It also labels helper code that exists but is partial, experimental, or not mounted by the default server.

## Binary Frame Format

Youmu and the server use the same encrypted binary frame for task and result traffic:

```
[4B send_len] [AES_CBC([4B counter][4B data_len+4][4B reply_type][data])] [16B HMAC]
```

| Field | Size | Meaning |
|-------|------|---------|
| `send_len` | 4B | `len(encrypted) + 16`, including the HMAC length. |
| `counter` | 4B | Monotonic frame counter. |
| `data_len+4` | 4B | `len(data) + 4`, including `reply_type`. |
| `reply_type` | 4B | Callback type, such as output, file, or error. |
| `data` | Variable | Frame payload. |
| `encrypted` | Variable | AES-CBC encrypted `[counter][data_len][reply_type][data]`. |
| `HMAC` | 16B | HMAC-SHA256 over `encrypted`, truncated to 16 bytes. |

## Mounted HTTP Beacon Routes

The default server mounts the main HTTP handler at `/`. That handler serves the configured GET and POST paths, which default to these values:

| Route | Method | Current behavior |
|-------|--------|------------------|
| `/load` | `GET` | Handles first check-in metadata and later task polling. |
| `/submit.php` | `POST` | Accepts encrypted task result frames. Prefix matches are accepted for this submit path. |

Unknown paths under the main handler return a simple `OK` decoy response.

### First Check-In

The first GET request to `/load` carries RSA-encrypted metadata in the `session` cookie. The server decrypts the metadata and registers a session when the metadata is valid.

### Task Polling

Later GET requests to `/load` carry an encrypted check-in frame in the `session` cookie. The server tries active session keys, updates the matching session, and returns pending tasks as an encrypted frame when tasks are queued.

### Result Submission

POST requests to `/submit.php` carry an encrypted frame in the request body. The server tries active session keys, stores a decoded result when one matches, and returns HTTP 200.

## Mounted REST API

`pkg/server.NewServer()` mounts the REST handler at `/api/v1/` before the catch-all HTTP handler. REST is Bearer-protected by default. If no API key is supplied, the server generates one. Unauthenticated REST is only allowed when configuration explicitly enables it on a loopback listener.

| Route | Method | Current behavior |
|-------|--------|------------------|
| `/api/v1/sessions` | `GET` | Lists sessions. |
| `/api/v1/sessions/{id}` | `GET` | Returns one session summary. |
| `/api/v1/tasks` | `POST` | Queues a task by numeric command type and string args. |
| `/api/v1/tasks/{id}/result` | `GET` | Returns one stored result when present. |
| `/api/v1/status` | `GET` | Returns server status and session counts. |

REST tasking uses a server-side allowlist before tasks enter a session queue. `SessionManager.EnqueueTask` enforces the same server task policy for non-REST callers before task creation. The allowlist covers currently safe direct commands only; reserved roadmap IDs for injection, BOF execution, peer links, transport mode changes, and other partial Phase 7-11 work are rejected by task creation. Local SOCKS helper commands are not REST-queueable because they can initiate direct TCP connections from the Youmu process.

`/api/v1/status` also reports safe control-plane metadata: `task_policy` is `server-task-allowlist`, `allowed_task_count` is the number of queueable command IDs, `reserved_task_count` is the number of explicitly reserved command IDs, and `rest_auth_required` shows whether Bearer auth is active for this server instance.

### Payload Generation REST Status

`/api/v1/youmu/generate` is a Phase 11 roadmap endpoint and is not mounted by `NewServer()` today. The default REST API must not call payload generation or staged delivery code; requests to this path return the normal REST JSON 404.

## Staged Handler Status

`pkg/server/stager.go` defines a staged payload handler type, but `NewServer()` does not mount it by default. Treat staged behavior as partial and not mounted unless separate code attaches that handler to an HTTP mux.

## DNS Helper Status

`pkg/youmu/dns.go` contains a partial DNS helper. It can query an A record to decide whether tasks may be available and includes subdomain encode and decode helpers. The default server does not mount or run a DNS listener, and DNS is not a complete task transport in the current code.

## TCP Peer Beacon Helper Status

`pkg/youmu/pipe.go` contains an experimental TCP peer beacon helper with bind and reverse connection methods. Incoming frame handling is still a TODO, and the dispatcher does not register `link` or `unlink`. Treat TCP peer beaconing as partial helper code, not an implemented command path.

## SOCKS Helper Status

The command dispatcher registers `socks_start` and `socks_stop`. The helper starts a local SOCKS4 or SOCKS5 listener and opens direct TCP connections from the Youmu process. It is limited helper behavior, not a full team-server SOCKS multiplexing protocol.

## Related Documents

- [Command Reference](commands.md), implemented command handlers versus reserved IDs.
- [Crypto Protocol](crypto.md), key derivation and encryption details.
