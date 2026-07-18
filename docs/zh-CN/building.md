# 构建指南

> **其他语言**: [English](../en/building.md)

## 前置条件

- Go 1.21+（推荐 1.24+）
- garble（可选）：`go install mvdan.cc/garble@latest`

## 快速构建

```bash
# Server
go build -o build/server ./cmd/server/

# Youmu（标准）
go build -ldflags "-s -w -trimpath -H windowsgui \
  -X youmu/pkg/youmu.BuildServerURL=https://your-server:8443" \
  -o build/youmu.exe ./cmd/youmu/

# Youmu（garble 混淆）
garble -tiny -literals build -ldflags "..." -o build/youmu-obf.exe ./cmd/youmu/
```

## 配置注入

所有配置通过 `-ldflags` 在编译时注入：

| 变量 | 说明 | 默认值 |
|------|------|--------|
| `BuildServerURL` | C2 服务器地址 | `http://127.0.0.1:8443` |
| `BuildRSAPublicKey` | RSA 公钥 | 空 |
| `BuildSleepMs` | 初始睡眠时间（ms） | `60000` |
| `BuildJitter` | 抖动百分比 | `30` |

## 测试

```bash
# 使用 race detector 和随机顺序运行完整测试
go test -race -shuffle=on -count=1 -timeout=5m ./...

# 运行无人值守的本机 loopback E2E 测试
go test -race -shuffle=on -count=1 -timeout=1m -tags=e2e ./...
```

E2E 测试仅在 `127.0.0.1` 的随机端口监听，只投递无害的 `EXIT` 命令；不会连接外部目标，也不会执行 shell 命令。

## 相关文档

- [加密协议](crypto.md) — 密钥生成
- [Evasion](evasion.md) — garble 混淆
