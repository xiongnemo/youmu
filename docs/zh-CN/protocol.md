# 通信协议

> **其他语言**: [English](../en/protocol.md)

本文描述当前已经挂载或已经实现的协议面，并标注只存在辅助代码、仍属部分实现、实验性质或默认未挂载的内容。

## 二进制帧格式

Youmu 和 server 使用同一种加密二进制帧承载任务和结果流量：

```
[4B send_len] [AES_CBC([4B counter][4B data_len+4][4B reply_type][data])] [16B HMAC]
```

| 字段 | 大小 | 说明 |
|------|------|------|
| `send_len` | 4B | `len(encrypted) + 16`，包含 HMAC 长度。 |
| `counter` | 4B | 单调递增帧计数器。 |
| `data_len+4` | 4B | `len(data) + 4`，包含 `reply_type`。 |
| `reply_type` | 4B | 回调类型，例如输出、文件或错误。 |
| `data` | 变长 | 帧载荷。 |
| `encrypted` | 变长 | AES-CBC 加密后的 `[counter][data_len][reply_type][data]`。 |
| `HMAC` | 16B | 对 `encrypted` 计算 HMAC-SHA256，并截断到 16 字节。 |

## 已挂载的 HTTP Beacon 路由

默认 server 将主 HTTP 处理器挂载在 `/`。该处理器服务配置中的 GET 和 POST 路径，默认值如下：

| 路由 | 方法 | 当前行为 |
|------|------|----------|
| `/load` | `GET` | 处理首次上线 metadata，以及后续任务轮询。 |
| `/submit.php` | `POST` | 接收加密任务结果帧。该提交路径使用前缀匹配。 |

主处理器下的未知路径会返回简单的 `OK` 诱饵响应。

### 首次上线

首次发往 `/load` 的 GET 请求在 `session` cookie 中携带 RSA 加密 metadata。server 解密 metadata，并在内容有效时注册会话。

### 任务轮询

后续发往 `/load` 的 GET 请求在 `session` cookie 中携带加密 check-in 帧。server 会尝试使用活跃会话密钥解码，命中后更新会话，并在有排队任务时返回加密任务帧。

### 结果提交

发往 `/submit.php` 的 POST 请求在请求体中携带加密帧。server 会尝试使用活跃会话密钥解码，命中后存储结果，并返回 HTTP 200。

## 已挂载的 REST API

`pkg/server.NewServer()` 会先把 REST 处理器挂载到 `/api/v1/`，再挂载兜底 HTTP 处理器。REST 默认使用 Bearer 保护。未提供 API key 时，server 会生成一个。只有配置明确开启，并且监听地址是 loopback 时，才允许无认证 REST。

| 路由 | 方法 | 当前行为 |
|------|------|----------|
| `/api/v1/sessions` | `GET` | 列出会话。 |
| `/api/v1/sessions/{id}` | `GET` | 返回单个会话摘要。 |
| `/api/v1/tasks` | `POST` | 按数字命令类型和字符串参数排队任务。 |
| `/api/v1/tasks/{id}/result` | `GET` | 在结果存在时返回单个已存储结果。 |
| `/api/v1/status` | `GET` | 返回 server 状态和会话计数。 |

REST 任务下发使用 server 端 allowlist，任务进入会话队列前会先校验命令类型。`SessionManager.EnqueueTask` 会执行同一套 server task policy，非 REST 调用者在创建任务前也会被校验。allowlist 只覆盖当前安全的直接命令；注入、BOF 执行、peer link、传输模式切换以及其他 Phase 7-11 的部分/路线图命令 ID 会被任务创建拒绝。本地 SOCKS 辅助命令不会通过 REST 排队，因为它们可以从 Youmu 进程直接发起 TCP 连接。

`/api/v1/status` 还会返回安全的控制面 metadata：`task_policy` 为 `server-task-allowlist`，`allowed_task_count` 表示可排队的命令 ID 数量，`reserved_task_count` 表示显式保留的命令 ID 数量，`rest_auth_required` 表示当前 server 实例是否启用 Bearer 认证。

### Payload Generation REST 状态

`/api/v1/youmu/generate` 是 Phase 11 路线图端点，`NewServer()` 默认不会挂载。默认 REST API 不会调用 payload 生成或 staged delivery 代码；请求该路径会返回常规 REST JSON 404。

## Staged Handler 状态

`pkg/server/stager.go` 定义了 staged payload 处理器类型，但 `NewServer()` 默认不会挂载它。除非额外代码把该处理器接到 HTTP mux 上，否则 staged 行为应视为部分实现且未挂载。

## DNS 辅助状态

`pkg/youmu/dns.go` 包含部分 DNS 辅助代码。它可以查询 A 记录来判断是否可能有任务，并包含子域名编码和解码辅助函数。默认 server 没有挂载或运行 DNS 监听器，DNS 在当前代码中还不是完整任务传输。

## TCP Peer Beacon 辅助状态

`pkg/youmu/pipe.go` 包含实验性的 TCP peer beacon 辅助代码，提供 bind 和 reverse 连接方法。入站帧处理仍是 TODO，调度器也没有注册 `link` 或 `unlink`。因此 TCP peer beaconing 应视为部分辅助代码，而不是已经实现的命令路径。

## SOCKS 辅助状态

命令调度器注册了 `socks_start` 和 `socks_stop`。该辅助实现会启动本地 SOCKS4 或 SOCKS5 监听器，并由 Youmu 进程直接建立 TCP 连接。它是有限辅助行为，不是完整的 team server SOCKS 复用协议。

## 相关文档

- [命令参考](commands.md)，已实现命令处理器和保留 ID 的区别。
- [加密协议](crypto.md)，密钥派生和加密细节。
