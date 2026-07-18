# Youmu（妖梦）— C2 Framework

> 用 Go 从零实现的 Cobalt Strike 风格 C2 框架。零外部依赖，直接 syscall，跨平台。

**其他语言**: [English](README.md)

## 概述

Youmu 是一个用于学习 C2 框架内部原理的开源项目。核心加密和 HTTP 通信均为零第三方依赖实现；注入、规避、内存加载、BOF 等高级模块仍属于部分实现或实验状态，除非文档明确标记为已实现。

**名字来源**：《境界の彼方》中的妖梦 — 从人类负面感情中诞生的存在，潜伏在境界之中。

## 特性

| 类别 | 功能 |
|------|------|
| **加密** | RSA-2048 + AES-CBC-256 + HMAC-SHA256 + 密钥派生 |
| **协议** | 自定义二进制帧（CS 兼容）+ Metadata + 6 种编码器 |
| **通信** | HTTP/HTTPS 已实现；DNS/TCP peer 辅助为部分实现；SOCKS4/5 辅助能力有限 |
| **命令** | Shell / Upload / Download / Ls / Pwd / Cd / Mkdir / Rm / Mv / Ps / Kill |
| **Profile** | Malleable C2 解析器 + HTTP 变换引擎 |
| **Evasion** | 实验/部分实现：Procedural HTTP + User-Agent 轮换；garble 需手动安装 |
| **Syscall** | Windows 间接 syscall (Chain SSN Resolver) + Linux 直接 syscall |
| **内存马** | 实验/部分实现：loader 和 sleep-mask 包仍在完善中 |
| **BOF** | 实验/部分实现：COFF 解析骨架已存在，执行回调未完整 |
| **REST** | Server 已挂载并默认启用 Bearer 保护的 `/api/v1/sessions` + `/tasks` 受 `server-task-allowlist` allowlist 约束 + `/status` |
| **Staged** | 实验/部分实现：handler 已存在，但默认不挂载 staged 分发 |
| **生成** | 部分实现：交叉编译 + 有效 ldflags 配置注入；动态生成仍在路线图中 |

## 快速开始

### 安装

```bash
git clone https://github.com/xiongnemo/youmu.git
cd youmu
go mod tidy  # 应该没有任何依赖需要下载
```

### 启动 Server

```bash
go run ./cmd/server/ -addr :8443
```

Server 会生成 RSA 密钥对并打印公钥。

### 编译 Youmu（植入体）

```bash
# 标准编译
go build -ldflags "-s -w -trimpath -H windowsgui \
  -X youmu/pkg/youmu.BuildServerURL=https://your-server:8443 \
  -X youmu/pkg/youmu.BuildRSAPublicKey=<公钥>" \
  -o youmu.exe ./cmd/youmu/

# 使用 garble 混淆
garble -tiny -literals build -ldflags "..." -o youmu.exe ./cmd/youmu/
```

### 运行

```bash
./youmu.exe -server https://your-server:8443
```

Youmu 会自动上线，Server 端可以看到 session。

## 架构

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
│  │  │ Manager  │  │  Queue   │  │  API     │  │ 部分   │ │ │
│  │  └──────────┘  └──────────┘  └──────────┘  └────────┘ │ │
│  └─────────────────────────┬───────────────────────────────┘ │
│                             │                                │
└─────────────────────────────┼────────────────────────────────┘
                              │ HTTP/HTTPS 主路径（DNS/TCP 辅助仍是部分实现）
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                      Youmu (Implant)                         │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌────────────┐  │
│  │ Transport│  │ Command  │  │ Traffic  │  │ Mask Lab   │  │
│  │ Layer    │  │ Dispatch │  │ 辅助     │  │ 实验     │  │
│  └──────────┘  └──────────┘  └──────────┘  └────────────┘  │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌────────────┐  │
│  │ Crypto   │  │ Protocol │  │ Syscall  │  │ Loader Lab │  │
│  │ Layer    │  │ Codec    │  │ 部分     │  │ 路线图   │  │
│  └──────────┘  └──────────┘  └──────────┘  └────────────┘  │
└─────────────────────────────────────────────────────────────┘
```

## 项目结构

```
youmu/
├── cmd/
│   ├── server/main.go       # Server 入口
│   └── youmu/main.go        # Youmu 入口
├── shared/
│   ├── types.go             # 核心类型
│   └── constants.go         # 常量定义
├── pkg/
│   ├── crypto/              # RSA + AES + HMAC
│   ├── protocol/            # 二进制帧 + Metadata + 编码器
│   ├── server/              # HTTP handler + Session + REST API
│   ├── youmu/               # 主循环 + 传输层 + Evasion
│   ├── commands/            # 命令实现
│   ├── profile/             # Malleable C2
│   ├── syscall/             # 直接 syscall
│   ├── reflector/           # 实验性 PE/ELF loader 学习代码
│   ├── sleepmask/           # 实验性 sleep-mask 辅助代码
│   └── bof/                 # 部分 BOF/COFF parser 骨架
├── docs/                    # 文档
├── reference/               # 参考项目
├── PLAN.md                  # 实现计划
├── AGENTS.md                # 项目约束
├── PLATFORMS.md             # 平台兼容性
├── build.sh                 # 构建脚本
└── go.mod                   # 零依赖
```

## 平台支持

架构图中的高级模块均为部分/实验状态，除非功能表或详细文档明确标记为已实现。

| 平台 | Server | Youmu | 说明 |
|------|--------|-------|------|
| Windows | ✅ | ✅ | 主要目标，间接 syscall |
| Linux | ✅ | ✅ | 直接 syscall，memfd_create |
| macOS | ✅ | ✅ | 直接 syscall |
| FreeBSD | ⚠️ | ⚠️ | 基础功能 |

详见 [PLATFORMS.md](PLATFORMS.md)。

## 设计原则

1. **零外部依赖** — `go.mod` 只有标准库
2. **直接 syscall** — Windows 走 `Nt*` 间接 syscall，Linux 走 `syscall.Syscall()`
3. **跨平台** — 每个平台都有对应的实现或 stub
4. **学习导向** — 代码清晰，注释到位，适合理解 C2 框架的每个细节

## 文档

- [架构设计](docs/zh-CN/architecture.md) | [Architecture](docs/en/architecture.md)
- [加密协议](docs/zh-CN/crypto.md) | [Crypto Protocol](docs/en/crypto.md)
- [通信协议](docs/zh-CN/protocol.md) | [Communication Protocol](docs/en/protocol.md)
- [命令参考](docs/zh-CN/commands.md) | [Command Reference](docs/en/commands.md)
- [Malleable C2](docs/zh-CN/profile.md) | [Malleable C2](docs/en/profile.md)
- [Syscall 层](docs/zh-CN/syscall.md) | [Syscall Layer](docs/en/syscall.md)
- [内存马](docs/zh-CN/fileless.md) | [Fileless Execution](docs/en/fileless.md)
- [BOF 加载器](docs/zh-CN/bof.md) | [BOF Loader](docs/en/bof.md)
- [Evasion 技术](docs/zh-CN/evasion.md) | [Evasion](docs/en/evasion.md)
- [构建指南](docs/zh-CN/building.md) | [Building](docs/en/building.md)

## 参考项目

用于学习的参考项目清单见 [AGENTS.md](AGENTS.md)。

## 许可证

本项目采用 [GNU Affero General Public License v3.0](LICENSE) 许可证。仅用于授权的安全测试和学习；项目安全策略详见 [AGENTS.md](AGENTS.md)。
