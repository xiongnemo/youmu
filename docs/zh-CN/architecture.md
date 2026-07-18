# 架构设计

> **其他语言**: [English](../en/architecture.md)

## 整体架构

Youmu 采用经典的 C2 三层架构：

```
操作者 (CLI/REST)  ←→  Team Server  ←→  Youmu（植入体）
```

### Team Server

Server 是 C2 的核心，负责：
- 接受 Youmu 的 HTTP 连接
- 管理 Session（会话）
- 维护任务队列
- 提供 REST API 给操作者
- 生成 Payload

### Youmu（植入体）

Youmu 是 agent 组件，目前负责：
- 定期向 Server 心跳（check-in）
- 领取并执行任务
- 回传执行结果
- 应用有限的流量形态辅助能力；高级 evasion 仍属于部分实现或路线图工作

## 通信模型

```
Youmu                           Server
  │                               │
  │  GET /load (加密 metadata)    │  ← 首次上线
  │──────────────────────────────>│
  │                               │
  │  GET /load (心跳)             │  ← 定期心跳
  │──────────────────────────────>│
  │  ← 加密任务                   │  ← 下发任务
  │<──────────────────────────────│
  │                               │
  │  POST /submit.php (结果)      │  ← 回传结果
  │──────────────────────────────>│
  │                               │
```

## 数据流

1. **首次上线**：Youmu 生成 metadata → RSA 公钥加密 → Base64 编码 → HTTP Cookie
2. **心跳**：AES 加密空帧 → HTTP Cookie → Server 返回加密任务
3. **执行**：Youmu 解密任务 → 分发到命令处理器 → 执行 → AES 加密结果
4. **回传**：加密结果 → HTTP POST body → Server 解密存储

## 关键设计决策

### 为什么用二进制帧而不是 JSON？

- 更小的体积（适合 DNS 等低带宽通道）
- 更难被检测（没有 JSON 结构特征）
- 与 CS 协议兼容

### 为什么用 RSA + AES 而不是 TLS？

- TLS 只保护传输层，不保护应用层
- RSA + AES 确保即使 TLS 被中间人解密，数据仍然是加密的
- 与 CS 协议兼容

### 为什么隔离 syscall wrapper？

- 底层平台调用会因操作系统和构建目标而变化
- 隔离 syscall wrapper 可以避免上层包到处散落平台特定代码
- Windows resolver 和 syscall 工作仍是部分/实验状态，不应理解为已经完成的绕过能力

## 相关文档

- [加密协议](crypto.md) — RSA + AES + HMAC 详解
- [通信协议](protocol.md) — 二进制帧格式
- [Syscall 层](syscall.md) — 平台 wrapper 状态
- [平台兼容性](../../PLATFORMS.md) — 各平台支持情况
