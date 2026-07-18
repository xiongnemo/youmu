# 构建指南

## 前置条件

- Go 1.21+（推荐 1.24+）
- garble（可选，用于混淆）：`go install mvdan.cc/garble@latest`
- MinGW（可选，用于 Windows DLL 交叉编译）

## 快速构建

### Server

```bash
# Linux
go build -o build/server ./cmd/server/

# Windows
GOOS=windows GOARCH=amd64 go build -ldflags "-H windowsgui" -o build/server.exe ./cmd/server/
```

### Youmu（标准）

```bash
# Windows
go build -ldflags "-s -w -trimpath -H windowsgui \
  -X youmu/pkg/youmu.BuildServerURL=https://your-server:8443 \
  -X youmu/pkg/youmu.BuildRSAPublicKey='MIIB...'" \
  -o build/youmu.exe ./cmd/youmu/

# Linux
GOOS=linux GOARCH=amd64 go build -ldflags "-s -w -trimpath \
  -X youmu/pkg/youmu.BuildServerURL=https://your-server:8443" \
  -o build/youmu ./cmd/youmu/

# macOS
GOOS=darwin GOARCH=arm64 go build -ldflags "-s -w -trimpath" -o build/youmu-arm ./cmd/youmu/
```

### Youmu（garble 混淆）

```bash
garble -tiny -literals build -ldflags "-s -w -trimpath -H windowsgui \
  -X youmu/pkg/youmu.BuildServerURL=https://your-server:443" \
  -o build/youmu-obf.exe ./cmd/youmu/
```

## 使用构建脚本

```bash
# 构建所有目标
./build.sh all

# 只构建 server
./build.sh server linux amd64

# 只构建混淆的 youmu
./build.sh obf windows amd64

# 生成 RSA 密钥对
./build.sh keys

# 清理
./build.sh clean
```

## 配置注入

所有配置通过 `-ldflags` 在编译时注入，运行时零配置：

| 变量 | 说明 | 默认值 |
|------|------|--------|
| `BuildServerURL` | C2 服务器地址 | `http://127.0.0.1:8443` |
| `BuildRSAPublicKey` | RSA 公钥（PEM） | 空 |
| `BuildSleepMs` | 初始睡眠时间（ms） | `60000` |
| `BuildJitter` | 抖动百分比 | `30` |
| `BuildUserAgent` | HTTP User-Agent | Chrome UA |
| `BuildGetURI` | GET 请求路径 | `/load` |
| `BuildSubmitURI` | POST 请求路径 | `/submit.php` |
| `BuildKillDate` | 过期时间（RFC3339） | 空 |

## 交叉编译

Go 原生支持交叉编译，只需设置环境变量：

```bash
# Windows amd64
GOOS=windows GOARCH=amd64 go build ...

# Linux arm64
GOOS=linux GOARCH=arm64 go build ...

# macOS arm64 (Apple Silicon)
GOOS=darwin GOARCH=arm64 go build ...

# FreeBSD amd64
GOOS=freebsd GOARCH=amd64 go build ...
```

## Testing

```bash
# Run the full test suite with race detection and fresh ordering
go test -race -shuffle=on -count=1 -timeout=5m ./...

# Run the unattended loopback E2E suite
go test -race -shuffle=on -count=1 -timeout=1m -tags=e2e ./...

# Run a specific package
go test ./pkg/crypto/ -v
go test ./pkg/protocol/ -v
go test ./pkg/server/ -v
go test ./pkg/commands/ -v
go test ./pkg/profile/ -v
```

The E2E suite binds only to `127.0.0.1` on a random port and queues only the benign `EXIT` command. It does not contact external targets or execute shell commands.

## 注意事项

- **零依赖**：`go.mod` 应该只有 `module youmu` 和 `go 1.x.x`，没有 `require` 块
- **garble 需要安装**：`go install mvdan.cc/garble@latest`
- **Windows 交叉编译**：需要 CGO_ENABLED=0（纯 Go，不依赖 C 库）
- **Linux 测试**：某些功能（如 memfd_create）需要 Linux 3.17+
