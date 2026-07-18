# AGENTS.md — Youmu（妖梦）C2 框架

## 项目概述

用 Go 从零实现一个 Cobalt Strike 风格的 Youmu（植入体）+ Team Server 框架。目标是深入理解 C2 框架的每一个细节，包括加密、通信、进程注入、内存加载、规避等。

## 项目目标

1. **学习导向**：通过实现理解 C2 框架的每个组件，而非直接使用现有工具
2. **零依赖**：`go.mod` 只有标准库，所有功能自己实现
3. **直接 syscall**：Windows 端敏感操作走 `Nt*` 间接 syscall，Linux/BSD 走 `syscall.Syscall()`
4. **跨平台**：Windows（主要）+ Linux + macOS + FreeBSD
5. **内存优先**：支持文件less执行（Reflective PE Loader + Stager + Sleep Mask）

## 硬性约束

### 零外部依赖
- **禁止** `go get` 任何第三方包
- 加密用 `crypto/*` 标准库
- HTTP 用 `net/http`
- 二进制帧手写（不用 Protobuf）
- CLI 用 `bufio` + `os.Stdin`
- Profile 解析手写（参考 `goMalleable` 但不引入）

### 直接 Syscall
- **Windows**：自建 syscall 层（`pkg/syscall/`）
  - Chain SSN Resolver: Hell's Gate → Tartarus' Gate → Halo's Gate → 磁盘 ntdll
  - 汇编 stub: `resolve_amd64.s`（间接 syscall）
  - API hash 解析（无明文函数名）
  - 不依赖 `golang.org/x/sys/windows`
- **Linux/BSD**：`syscall.Syscall(SYS_XXX, ...)` 直接调用
  - 不依赖 `golang.org/x/sys/unix`

### 安全
- 仅用于授权的安全测试和学习
- 不包含针对特定目标的攻击载荷
- 不包含持久化后门

## 项目结构

```
beacon/
├── cmd/
│   ├── server/main.go          # Server 入口
│   └── youmu/main.go           # Youmu 入口
├── pkg/
│   ├── syscall/                # 直接 Syscall 层
│   │   ├── syscall_windows.go
│   │   ├── syscall_linux.go
│   │   ├── syscall_darwin.go
│   │   ├── syscall_freebsd.go
│   │   ├── resolve_windows.go  # Chain SSN Resolver
│   │   ├── pe_windows.go       # PE 导出表解析
│   │   ├── resolve_amd64.s     # 汇编 stub
│   │   └── hash_windows.go     # API hash 解析
│   ├── crypto/                 # 加密层（标准库）
│   ├── protocol/               # 自定义二进制帧
│   ├── server/                 # Server 核心
│   ├── youmu/                  # Youmu 核心
│   ├── reflector/              # Reflective PE/ELF Loader
│   ├── sleepmask/              # Sleep Mask
│   ├── stager/                 # 多语言 Stager
│   ├── commands/               # 命令实现
│   └── profile/                # Malleable C2 解析
├── shared/                     # 共享类型
├── reference/                  # 参考项目和文档
└── PLAN.md                     # 实现计划
```

## 实现阶段

详见 `PLAN.md`。简要里程碑：

1. **M1（Phase 0-4）**：最小可用 — Server + Youmu + 加密通信 + shell 命令
2. **M2（Phase 5-6）**：核心功能 — 文件操作 + 进程注入 + Malleable Profile
3. **M3（Phase 7-8）**：进阶 — 多协议 + Evasion
4. **M4（Phase 9）**：内存马 — Reflective Loader + Stager + Sleep Mask（Youmu 不落地）
5. **M5（Phase 10-11）**：生产化 — BOF + REST API + Payload 生成

## 参考资源

| 目录 | 内容 |
|------|------|
| `reference/golang_c2/` | 最小 C2 模板（入门） |
| `reference/geacon/` | CS 协议逆向（核心参考） |
| `reference/geacon_plus/` | 完整命令集 |
| `reference/ShardC2/` | 完整模块化架构 |
| `reference/carved/` | BOF 加载器 + 间接 syscall |
| `reference/sliver/` | 生产级 C2（按需查阅） |
| `reference/syscall-tables/` | Windows x64/x86 syscall 表（35 个版本） |
| `reference/undocumented-apis/` | Undocumented NT API + Token 操作 |
| `reference/uac-bypass/` | UAC 绕过技术 |
| `reference/UACME/` | 70+ UAC bypass 源码 |
| `reference/sleepmask-vs/` | CS Sleep Mask 实现 |
| `reference/meltloader/` | Go Reflective PE Loader |
| `reference/donut/` | PE→Shellcode |

## 编码规范

### 命名
- 包名：小写单词，如 `crypto`、`protocol`、`syscall`
- 导出函数：PascalCase，如 `ResolveSSN`、`EncryptAES`
- 内部函数：camelCase，如 `parseExportTable`
- 常量：全大写下划线，如 `CMD_TYPE_SHELL`

### 文件组织
- 每个逻辑单元一个文件
- 平台特定代码用 `_windows.go` / `_linux.go` 后缀
- 汇编文件用 `_amd64.s` 后缀
- 测试文件用 `_test.go` 后缀

### 注释
- 导出函数必须有 godoc 注释
- 复杂算法需要注释说明原理
- 不加无意义的注释（如 `// 设置变量`）

### 错误处理
- 返回 `error`，不 panic
- 错误信息要有上下文
- 不忽略错误

## 工作流程

1. **先读再写**：修改任何文件前先 `view` 确认当前内容
2. **测试驱动**：写完代码立即测试
3. **增量推进**：按 PLAN.md 的 Phase 顺序，每完成一个 Phase 验证一次
4. **参考但不复制**：参考项目看思路，代码全部自己写
5. **零依赖检查**：每次 `go build` 前确认 `go.mod` 没有新增依赖
