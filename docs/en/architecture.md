# Architecture

> **Other languages**: [简体中文](../zh-CN/architecture.md)

## Overview

Youmu uses a classic three-tier C2 architecture:

```
Operator (CLI/REST)  ←→  Team Server  ←→  Youmu (Implant)
```

### Team Server

The server is the core of the C2, responsible for:
- Accepting Youmu HTTP connections
- Managing sessions
- Maintaining task queues
- Providing REST API for operators
- Generating payloads

### Youmu (Implant)

Youmu is the agent component, currently responsible for:
- Periodically heartbeating to the server (check-in)
- Fetching and executing tasks
- Returning execution results
- Applying limited traffic-shaping helpers; advanced evasion remains partial or roadmap work

## Communication Model

```
Youmu                           Server
  │                               │
  │  GET /load (encrypted meta)   │  ← First check-in
  │──────────────────────────────>│
  │                               │
  │  GET /load (heartbeat)        │  ← Periodic heartbeat
  │──────────────────────────────>│
  │  ← encrypted tasks            │  ← Task delivery
  │<──────────────────────────────│
  │                               │
  │  POST /submit.php (results)   │  ← Result submission
  │──────────────────────────────>│
  │                               │
```

## Data Flow

1. **First check-in**: Youmu generates metadata → RSA public key encryption → Base64 → HTTP Cookie
2. **Heartbeat**: AES encrypted empty frame → HTTP Cookie → Server returns encrypted tasks
3. **Execution**: Youmu decrypts task → dispatches to command handler → executes → AES encrypts result
4. **Submission**: Encrypted result → HTTP POST body → Server decrypts and stores

## Key Design Decisions

### Why binary frames instead of JSON?

- Smaller size (suitable for DNS and other low-bandwidth channels)
- Harder to detect (no JSON structure signatures)
- Compatible with CS protocol

### Why RSA + AES instead of TLS?

- TLS only protects the transport layer, not the application layer
- RSA + AES ensures data remains encrypted even if TLS is MITM'd
- Compatible with CS protocol

### Why isolate syscall wrappers?

- Low-level platform calls vary by operating system and build target
- Isolating syscall wrappers keeps platform-specific code out of higher-level packages
- Windows resolver and syscall work is partial/experimental and should not be read as a completed bypass capability

## Related Documents

- [Crypto Protocol](crypto.md) — RSA + AES + HMAC details
- [Communication Protocol](protocol.md) — Binary frame format
- [Syscall Layer](syscall.md) — Platform wrapper status
- [Platform Compatibility](../../PLATFORMS.md) — Per-platform support
