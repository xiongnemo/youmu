# Phase 12+ 计划

## 当前状态

当前本地 wiring 已验证：Server 挂载 REST `/api/v1/sessions`、`/api/v1/tasks`、`/api/v1/status`，Youmu 支持有效的 `Build*` ldflags 配置注入。Phase 9-11 仍有未完成项，详见 `PLAN.md`。

## Phase 12: 端到端集成测试

**目标**：验证完整的工作流（Server → Youmu → 命令执行 → 结果回传）

- [ ] 集成测试：启动 Server → 启动 Youmu → 验证上线 → 发送 shell 命令 → 验证结果
- [ ] 测试所有命令类型（shell/upload/download/ls/ps/kill）
- [ ] 测试多 Youmu 并发连接
- [ ] 测试 Sleep + Jitter 心跳
- [ ] 测试 Kill Date 过期
- [ ] 测试 TLS 连接
- [ ] 测试 REST API（/api/v1/sessions, /tasks, /status）

**测试脚本**：
```bash
# 启动 Server
go run ./cmd/server/ -addr :8443 &

# 编译 Youmu
go build -ldflags "-X youmu/pkg/youmu.BuildServerURL=http://localhost:8443" -o youmu.exe ./cmd/youmu/

# 运行 Youmu
./youmu.exe

# 测试 REST API
curl -H "Authorization: Bearer <rest-api-key>" http://localhost:8443/api/v1/sessions
curl -H "Authorization: Bearer <rest-api-key>" -X POST http://localhost:8443/api/v1/tasks -d '{"session_id":1,"cmd_type":78,"args":"whoami"}'
```

## Phase 13: 命令扩展

**目标**：扩展命令集，覆盖更多 post-exploitation 场景

### 13.1 进程注入（Windows）
- [ ] `inject <pid> <shellcode>` — NtOpenProcess + NtAllocateVirtualMemory + NtWriteVirtualMemory + NtCreateThreadEx
- [ ] `spawn <exe>` — CreateProcess(SUSPENDED) + 注入 + NtResumeThread
- [ ] PPID Spoofing — UpdateProcThreadAttribute
- [ ] BlockDll — PROC_THREAD_ATTRIBUTE_MITIGATION_POLICY

### 13.2 进程注入（Linux/macOS）
- [ ] `inject <pid> <shellcode>` — ptrace + process_vm_writev
- [ ] `spawn <exe>` — fork + execve

### 13.3 Token 操作（Windows）
- [ ] `steal_token <pid>` — OpenProcessToken + DuplicateTokenEx
- [ ] `make_token <user> <pass>` — LogonUser + DuplicateTokenEx
- [ ] `rev2self` — RevertToSelf
- [ ] `getsystem` — Named pipe impersonation

### 13.4 凭据收集
- [ ] `hashdump` — LSASS dump（需要管理员权限）
- [ ] `logonpasswords` — mimikatz 集成
- [ ] `dcsync` — DCSync 攻击

### 13.5 键盘记录 + 截图
- [ ] `keylogger start/stop/dump` — SetWindowsHookEx
- [ ] `screenshot` — BitBlt + PNG 编码

## Phase 14: Evasion 完善

**目标**：过主流 EDR

### 14.1 Sleep Mask 集成
- [ ] 将 Sleep Mask 集成到 Youmu 主循环
- [ ] Sleep 时加密 .text + .data + heap
- [ ] 使用 GetQueuedCompletionStatus 替代 Sleep（更隐蔽）

### 14.2 ETW/AMSI Patch（Windows）
- [ ] ETW Patch — 修改 EtwEventWrite 前字节
- [ ] AMSI Patch — 修改 AmsiScanBuffer 前字节

### 14.3 Unhook NTDLL
- [ ] 从磁盘加载干净 ntdll.dll
- [ ] 覆盖内存中的 .text section

### 14.4 Module Stomping
- [ ] LoadLibrary 合法 DLL
- [ ] 覆盖 .text section
- [ ] 修复 relocations

### 14.5 UAC Bypass（Windows）
- [ ] fodhelper 注册表劫持
- [ ] eventvwr 注册表劫持
- [ ] SilentCleanup 计划任务

## Phase 15: 生产化完善

**目标**：可靠性和可扩展性

### 15.1 数据持久化
- [ ] SQLite 存储 sessions/tasks/results/credentials
- [ ] 日志系统（所有操作记录）

### 15.2 REST API 完善
- [ ] JWT 认证
- [ ] RBAC（admin/operator/viewer）
- [ ] WebSocket 实时通知
- [ ] OpenAPI 文档

### 15.3 Web 面板
- [ ] Vue 3 管理界面
- [ ] Session 列表 + 详情
- [ ] 命令终端
- [ ] 结果查看

### 15.4 多操作者协作
- [ ] Multi-player 模式
- [ ] Session 共享
- [ ] Shell 锁机制
- [ ] 操作者 handle 标记

## Phase 16: 高级功能

**目标**：生产级 C2 框架

### 16.1 动态 Payload 生成
- [ ] 运行时编译（Go template + go build）
- [ ] 多格式（EXE/DLL/Shellcode/Service）
- [ ] 交叉编译（Windows/Linux/macOS × amd64/386/arm64）

### 16.2 Stager 完善
- [ ] C stager（最小体积）
- [ ] Rust stager
- [ ] Nim stager
- [ ] PowerShell stager

### 16.3 DNS 信道完善
- [ ] DNS TXT record 数据传输
- [ ] DNS AAAA record 数据传输
- [ ] Base58 编码（更高效）

### 16.4 SMB Named Pipe
- [ ] Windows named pipe 服务器/客户端
- [ ] Peer-to-peer beacon 级联
- [ ] 通过 parent beacon 隧道通信

### 16.5 BOF 完善
- [ ] 完整的 GOT 构建
- [ ] Beacon API 回调（BeaconPrintf, BeaconOutput 等）
- [ ] 异步 BOF 执行

## 优先级

```
Phase 12 (集成测试)  ← 最重要，验证现有功能
Phase 13 (命令扩展)  ← 实用价值
Phase 14 (Evasion)   ← 过 EDR
Phase 15 (生产化)    ← 团队协作
Phase 16 (高级功能)  ← 完善
```
