# Youmu（妖梦）— C2 Framework

> A Cobalt Strike-style C2 framework built from scratch in Go. Zero dependencies, direct syscalls, cross-platform.

**Other languages**: [简体中文](README.zh-CN.md)

## Overview

Youmu is an open-source C2 framework for learning how command-and-control infrastructure works internally. Core encryption and HTTP communication are implemented from scratch with no third-party dependencies; advanced areas such as injection, evasion, fileless loading, and BOF support are partial or experimental unless explicitly marked implemented.

**Name origin**: [境界の彼方](https://en.wikipedia.org/wiki/Beyond_the_Boundary) — entities born from human emotions, lurking at the boundary between worlds.

## Features

| Category | Capabilities |
|----------|-------------|
| **Crypto** | RSA-2048 + AES-CBC-256 + HMAC-SHA256 + key derivation |
| **Protocol** | Custom binary frames (CS-compatible) + metadata + 6 encoders |
| **Comms** | HTTP/HTTPS implemented; DNS/TCP peer helpers partial; SOCKS4/5 helper limited |
| **Commands** | Shell / Upload / Download / Ls / Pwd / Cd / Mkdir / Rm / Mv / Ps / Kill |
| **Profile** | Malleable C2 parser + HTTP transform engine |
| **Evasion** | Experimental/partial: procedural HTTP + UA rotation; garble is optional/manual |
| **Syscall** | Windows indirect syscall (Chain SSN Resolver) + Linux direct syscall |
| **Fileless** | Experimental/partial: loader and sleep-mask packages are under active development |
| **BOF** | Experimental/partial: COFF parser skeleton, execution callbacks incomplete |
| **REST** | Bearer-protected `/api/v1/sessions` + `/tasks` allowlisted by `server-task-allowlist` + `/status` mounted on the server |
| **Staged** | Experimental/partial: handler exists but staged delivery is not mounted by default |
| **Generation** | Partial: cross-compilation + valid ldflags config injection; dynamic generation is roadmap |

## Quick Start

### Install

```bash
git clone https://github.com/xiongnemo/youmu.git
cd youmu
go mod tidy  # no dependencies to download
```

### Start Server

```bash
go run ./cmd/server/ -addr :8443
```

The server generates an RSA key pair and prints the public key.

### Build Youmu (Implant)

```bash
# Standard build
go build -ldflags "-s -w -trimpath -H windowsgui \
  -X youmu/pkg/youmu.BuildServerURL=https://your-server:8443 \
  -X youmu/pkg/youmu.BuildRSAPublicKey=<public-key>" \
  -o youmu.exe ./cmd/youmu/

# Obfuscated with garble
garble -tiny -literals build -ldflags "..." -o youmu.exe ./cmd/youmu/
```

### Run

```bash
./youmu.exe -server https://your-server:8443
```

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                        Operator                              │
│  ┌──────────┐    ┌──────────┐    ┌──────────────────────┐   │
│  │ CLI      │    │ REST API │    │ Web Dashboard (TODO) │   │
│  └────┬─────┘    └────┬─────┘    └──────────┬───────────┘   │
│       └───────────────┼──────────────────────┘               │
│                       ▼                                      │
│  ┌─────────────────────────────────────────────────────────┐ │
│  │                    Team Server                           │ │
│  │  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌────────┐ │ │
│  │  │ Session  │  │  Task    │  │  REST    │  │ Stage? │ │ │
│  │  │ Manager  │  │  Queue   │  │  API     │  │ Partial│ │ │
│  │  └──────────┘  └──────────┘  └──────────┘  └────────┘ │ │
│  └─────────────────────────┬───────────────────────────────┘ │
│                             │                                │
└─────────────────────────────┼────────────────────────────────┘
                              │ HTTP/HTTPS primary (+partial DNS/TCP helpers)
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                      Youmu (Implant)                         │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌────────────┐  │
│  │ Transport│  │ Command  │  │ Traffic  │  │ Mask Lab   │  │
│  │ Layer    │  │ Dispatch │  │ Helpers  │  │ Experiment │  │
│  └──────────┘  └──────────┘  └──────────┘  └────────────┘  │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌────────────┐  │
│  │ Crypto   │  │ Protocol │  │ Syscall  │  │ Loader Lab │  │
│  │ Layer    │  │ Codec    │  │ Partial  │  │ Roadmap    │  │
│  └──────────┘  └──────────┘  └──────────┘  └────────────┘  │
└─────────────────────────────────────────────────────────────┘
```

## Project Structure

```
youmu/
├── cmd/
│   ├── server/main.go       # Server entry point
│   └── youmu/main.go        # Youmu entry point
├── shared/
│   ├── types.go             # Core types
│   └── constants.go         # Constants
├── pkg/
│   ├── crypto/              # RSA + AES + HMAC
│   ├── protocol/            # Binary frames + metadata + encoders
│   ├── server/              # HTTP handler + session + REST API
│   ├── youmu/               # Main loop + transport + evasion
│   ├── commands/            # Command implementations
│   ├── profile/             # Malleable C2
│   ├── syscall/             # Direct syscall
│   ├── reflector/           # Experimental PE/ELF loader study code
│   ├── sleepmask/           # Experimental sleep-mask helper code
│   └── bof/                 # Partial BOF/COFF parser skeleton
├── docs/
│   ├── en/                  # English documentation
│   └── zh-CN/               # Chinese documentation
├── PLAN.md                  # Implementation plan
├── AGENTS.md                # Project constraints
├── PLATFORMS.md             # Platform compatibility
├── NEXT.md                  # Next phase plan
├── build.sh                 # Build script
└── go.mod                   # Zero dependencies
```

## Platform Support

Advanced modules shown in the architecture are partial/experimental unless the feature table or detailed docs explicitly mark them implemented.

| Platform | Server | Youmu | Notes |
|----------|--------|-------|-------|
| Windows | ✅ | ✅ | Primary target, indirect syscall |
| Linux | ✅ | ✅ | Direct syscall, memfd_create |
| macOS | ✅ | ✅ | Direct syscall |
| FreeBSD | ⚠️ | ⚠️ | Basic functionality |

See [PLATFORMS.md](PLATFORMS.md) for details.

## Documentation

- [Architecture](docs/en/architecture.md) | [架构设计](docs/zh-CN/architecture.md)
- [Crypto Protocol](docs/en/crypto.md) | [加密协议](docs/zh-CN/crypto.md)
- [Communication Protocol](docs/en/protocol.md) | [通信协议](docs/zh-CN/protocol.md)
- [Command Reference](docs/en/commands.md) | [命令参考](docs/zh-CN/commands.md)
- [Malleable C2](docs/en/profile.md) | [Malleable C2](docs/zh-CN/profile.md)
- [Syscall Layer](docs/en/syscall.md) | [Syscall 层](docs/zh-CN/syscall.md)
- [Fileless Execution](docs/en/fileless.md) | [内存马](docs/zh-CN/fileless.md)
- [BOF Loader](docs/en/bof.md) | [BOF 加载器](docs/zh-CN/bof.md)
- [Evasion](docs/en/evasion.md) | [Evasion 技术](docs/zh-CN/evasion.md)
- [Building](docs/en/building.md) | [构建指南](docs/zh-CN/building.md)

## Design Principles

1. **Zero external dependencies** — `go.mod` has only the standard library
2. **Direct syscalls** — Windows: `Nt*` indirect syscalls; Linux: `syscall.Syscall()`
3. **Cross-platform** — Every platform has its own implementation or stub
4. **Learning-oriented** — Clear code, good comments, suitable for understanding every detail of C2

## Reference Projects

See [AGENTS.md](AGENTS.md) for the curated list of reference projects used for study.

## License

Licensed under the [GNU Affero General Public License v3.0](LICENSE). Use this project only for authorized security testing and education; see [AGENTS.md](AGENTS.md) for the project safety policy.
