# Youmu（妖梦）— C2 框架实现计划

## 核心原则

### 零外部依赖
- **`go.mod` 只有标准库**：不引入任何第三方模块
- 加密：用 `crypto/rsa`、`crypto/aes`、`crypto/cipher`、`crypto/hmac`、`crypto/sha256`（Go 标准库自带）
- HTTP：用 `net/http` 标准库
- JSON：用 `encoding/json`
- CLI：用 `bufio` + `os.Stdin` 手写
- Protobuf：**不用**，用自定义二进制帧格式（参考 geacon）

### 直接 Syscall（按平台区分）

**Windows beacon 端**（需要自建 syscall 层）：
- **能 syscall 就 syscall**：进程操作、内存分配、注入相关全部走 `Nt*` syscall
- **不依赖 `golang.org/x/sys/windows`**：它底层用 `LazyDLL` → `LoadLibraryExW`，会被 EDR hook
- **自己解析 ntdll.dll 导出表获取 SSN**（System Service Number）
- **间接 syscall**：通过 `jmp [addr]` 跳转到 ntdll 中的 `syscall; ret` gadget，避免直接 `syscall` 指令被检测
- **实现方式**：Go `asm_amd64.s` 汇编 stub

**Linux / BSD beacon 端**（标准库 `syscall` 包就够了）：
- 直接用 `syscall.Syscall(SYS_XXX, ...)` 调用内核，没有中间层
- Linux/BSD 的 syscall 号是**固定的**（不像 Windows SSN 每个版本不同），不需要解析
- 不存在 userland hook 问题，不需要间接 syscall
- 进程操作：`SYS_PTRACE`、`SYS_PROCESS_VM_WRITEV`、`SYS_PROCESS_VM_READV`
- 内存操作：`SYS_MMAP`、`SYS_MPROTECT`、`SYS_MUNMAP`
- 用 `golang.org/x/sys/unix` 还是纯 `syscall`？**用纯 `syscall`**，不引入外部包

### Syscall 实现方案

```
pkg/
├── syscall_windows.go        # Windows: 间接 syscall 入口
├── syscall_linux.go          # Linux: 直接 syscall.Syscall(SYS_XXX, ...)
├── syscall_darwin.go         # macOS: 同 Linux
├── syscall_freebsd.go        # FreeBSD: 同 Linux
├── resolve_windows.go        # Windows: Chain SSN Resolver（Hell's→Tartarus→Halo→磁盘 ntdll）
├── pe_windows.go             # Windows: PE 导出表解析
├── resolve_amd64.s           # Windows: 汇编 stub（间接 syscall：mov r10,rcx; mov eax,SSN; jmp gadget）
└── hash_windows.go           # Windows: API hash 解析（djb2/rot13，运行时无明文字符串）
```

**Windows 解析 SSN 的方法**（运行时，不硬编码）：

SSN 每个 Windows 版本都不同（`NtCreateFile` 在 Win10 21H1=0x55, 22H2=0x57, Win11 24H2=0x58），**必须运行时从 ntdll 导出表解析**。

采用三层 fallback 策略（Chain Resolver）：

```
优先级 1: Hell's Gate   — 直接读 ntdll 中 Nt* 函数前字节的 SSN（未被 hook 时最快）
    ↓ 失败（函数被 hook）
优先级 2: Tartarus' Gate — 跟进 EDR 的 jmp trampoline，从 trampoline 中恢复 SSN
    ↓ 失败（trampoline 不含 mov eax, SSN）
优先级 3: Halo's Gate   — 从相邻未 hook 函数推算（SSN 是连续的，±N）
    ↓ 失败（所有相邻函数都被 hook）
优先级 4: 从磁盘加载干净 ntdll — CreateFileMapping 映射原始 ntdll.dll，重新解析
```

实现步骤：
1. `CreateFileMapping` + `MapViewOfFile` 将 ntdll.dll 映射到内存
2. 解析 PE 导出表：`AddressOfNames` + `AddressOfNameOrdinals` + `AddressOfFunctions`
3. 对目标 `Nt*` 函数，Chain Resolver 尝试提取 SSN
4. 缓存结果（同一个 beacon 生命周期内 SSN 不变）
5. 通过 PEB 获取 OS Build Number（`fs:[0x30] + 0xAC`），可选用于日志/调试

**需要封装的函数**（SSN 从 `reference/syscall-tables/nt_x64.csv` 查得）：

**核心（Phase 1-5 必须）**：
| 函数 | Win10 22H2 | Win11 24H2 | 用途 |
|------|-----------|-----------|------|
| `NtAllocateVirtualMemory` | 0x0018 | 0x0018 | 内存分配 |
| `NtProtectVirtualMemory` | 0x0050 | 0x0050 | 修改内存保护 |
| `NtWriteVirtualMemory` | 0x003a | 0x003a | 内存写入 |
| `NtReadVirtualMemory` | 0x003f | 0x003f | 内存读取 |
| `NtFreeVirtualMemory` | 0x001e | 0x001e | 内存释放 |
| `NtOpenProcess` | 0x0026 | 0x0026 | 打开进程句柄 |
| `NtCreateThreadEx` | 0x00c2 | 0x00c9 | 创建远程线程 |
| `NtClose` | 0x000f | 0x000f | 关闭句柄 |
| `NtResumeThread` | 0x0052 | 0x0052 | 恢复线程 |
| `NtSuspendThread` | 0x01be | 0x01cf | 挂起线程 |

**进程注入（Phase 5）**：
| 函数 | Win10 22H2 | Win11 24H2 | 用途 |
|------|-----------|-----------|------|
| `NtCreateProcessEx` | 0x004d | 0x004d | 从 section 创建进程（hollowing） |
| `NtCreateUserProcess` | 0x00c9 | 0x00d1 | 创建用户进程 |
| `NtCreateSection` | 0x004a | 0x004a | 创建 section（模块 stomping） |
| `NtMapViewOfSection` | 0x0028 | 0x0028 | 映射 section 视图 |
| `NtQueueApcThread` | 0x0045 | 0x0045 | APC 注入 |
| `NtGetContextThread` | 0x00f3 | 0x00fb | 获取线程上下文 |
| `NtSetContextThread` | 0x018d | 0x019a | 设置线程上下文（劫持） |
| `NtContinue` | 0x0043 | 0x0043 | 恢复到指定 CONTEXT |

**Token / 权限（Phase 5 + UAC bypass）**：
| 函数 | Win10 22H2 | Win11 24H2 | 用途 |
|------|-----------|-----------|------|
| `NtOpenProcessToken` | 0x0129 | 0x0133 | 打开进程 token |
| `NtAdjustPrivilegesToken` | 0x0041 | 0x0041 | 启用/禁用特权 |
| `NtQueryInformationToken` | 0x0021 | 0x0021 | 查询 token 信息 |
| `NtSetInformationToken` | 0x019d | 0x01ad | 修改 token 属性 |
| `NtDuplicateToken` | 0x0042 | 0x0042 | 复制 token |
| `NtFilterToken` | 0x00e5 | 0x00ed | 创建受限 token |
| `NtCreateToken` | 0x00c5 | 0x00cd | **伪造 token**（SeCreateTokenPrivilege） |
| `NtImpersonateThread` | 0x00fe | 0x0106 | 线程 impersonation |
| `NtImpersonateAnonymousToken` | 0x00fd | 0x0105 | 匿名 impersonation |

**信息查询（反调试 + 侦察）**：
| 函数 | Win10 22H2 | Win11 24H2 | 用途 |
|------|-----------|-----------|------|
| `NtQueryInformationProcess` | 0x0019 | 0x0019 | 进程信息（PEB、反调试） |
| `NtSetInformationProcess` | 0x001c | 0x001c | 进程属性设置 |
| `NtSetInformationThread` | 0x000d | 0x000d | `ThreadHideFromDebugger` |
| `NtQuerySystemInformation` | 0x0036 | 0x0036 | 系统信息（句柄表、模块列表） |
| `NtCreateDebugObject` | 0x00a6 | 0x00ab | 创建调试对象 |
| `NtDebugActiveProcess` | 0x00ce | 0x00d6 | 附加到进程（UAC bypass #59） |

**不走 syscall 的**（标准库够用且不涉及敏感操作）：
- HTTP 通信（`net/http`）
- 文件 I/O（`os`）
- Shell 命令执行（`os/exec`）
- DNS 查询（`net`）

## 项目结构

```
beacon/
├── cmd/
│   ├── server/main.go          # Server 入口
│   └── youmu/main.go           # Youmu 入口
├── pkg/
│   ├── syscall/                # 直接 Syscall 层（平台分离）
│   │   ├── syscall_windows.go  # Windows: 间接 syscall 入口
│   │   ├── syscall_linux.go    # Linux: 直接 syscall.Syscall(SYS_XXX)
│   │   ├── syscall_darwin.go   # macOS: 同 Linux
│   │   ├── syscall_freebsd.go  # FreeBSD: 同 Linux
│   │   ├── resolve_windows.go  # Windows: Chain SSN Resolver
│   │   ├── pe_windows.go       # Windows: PE 导出表解析
│   │   ├── resolve_amd64.s     # Windows: 汇编 stub（间接 syscall）
│   │   └── hash_windows.go     # Windows: API hash 解析
│   ├── crypto/                 # 加密层（标准库）
│   │   ├── rsa.go              # RSA 密钥管理
│   │   ├── aes.go              # AES-CBC/GCM 加解密
│   │   ├── hmac.go             # HMAC 完整性校验
│   │   └── keys.go             # 密钥生成/存储/加载
│   ├── protocol/               # 协议层（自定义二进制帧）
│   │   ├── frame.go            # 帧编解码
│   │   ├── metadata.go         # Youmu metadata 编解码
│   │   ├── commands.go         # 命令类型定义
│   │   ├── callbacks.go        # 回调类型定义
│   │   └── codec.go            # 编码器（Base64/NetBIOS/Mask/Hex）
│   ├── server/                 # Server 核心
│   │   ├── server.go           # Server 主结构
│   │   ├── listener.go         # Listener 管理
│   │   ├── session.go          # Session 管理
│   │   ├── task.go             # 任务队列
│   │   ├── handler.go          # HTTP 请求处理器
│   │   ├── operator.go         # 操作者管理
│   │   └── store.go            # 数据持久化
│   ├── youmu/                  # Youmu 核心
│   │   ├── youmu.go            # Youmu 主循环
│   │   ├── transport.go        # 传输层抽象
│   │   ├── dispatcher.go       # 命令分发器
│   │   └── config.go           # 编译时配置注入
│   ├── reflector/              # Reflective PE/ELF Loader
│   │   ├── pe_windows.go       # Windows PE reflective loader
│   │   ├── elf_linux.go        # Linux ELF reflective loader
│   │   ├── reloc.go            # Relocation 处理
│   │   └── imports.go          # Import 解析（hash-based）
│   ├── sleepmask/              # Sleep Mask
│   │   ├── mask_windows.go     # Windows: XOR 加密 + FOLIAGE
│   │   ├── mask_linux.go       # Linux: mprotect(PROT_NONE)
│   │   └── crypto.go           # XOR/RC4 加密实现
│   ├── stager/                 # Stager（多语言小 loader）
│   │   ├── c/                  # C stager
│   │   ├── rust/               # Rust stager
│   │   ├── nim/                # Nim stager
│   │   ├── zig/                # Zig stager
│   │   └── powershell/         # PowerShell stager
│   ├── commands/               # 命令实现
│   │   ├── shell.go            # shell 命令执行
│   │   ├── file.go             # 文件上传/下载
│   │   ├── process.go          # 进程操作（syscall）
│   │   ├── inject.go           # 进程注入（syscall）
│   │   └── bof.go              # BOF 加载执行（syscall）
│   └── profile/                # Malleable C2
│       ├── parser.go           # Profile 解析器（手写）
│       ├── transform.go        # HTTP 变换引擎
│       └── default.go          # 默认 profile
├── shared/                     # 共享类型
│   ├── types.go                # Beacon/Task/Result 类型
│   └── constants.go            # 常量定义
├── reference/                  # 参考项目（已拉取）
└── go.mod
```

---

## Phase 0: 项目初始化

**目标**：搭建项目骨架，定义核心类型

- [ ] `go mod init youmu`（**不添加任何 require**）
- [ ] 定义共享类型：`BeaconMeta`、`Task`、`TaskResult`、`Frame`
- [ ] 定义命令常量和回调常量
- [ ] 配置注入机制（`-ldflags` 注入 server 地址、密钥等）

**参考**：`golang_c2/proto/message.proto`（消息设计）、`geacon/cmd/config/config.go`（配置注入）、`shared/proto/types.go`（类型设计）

---

## Phase 1: 加密层 + Syscall 层

**目标**：实现 youmu ↔ server 的安全通信基础 + Windows 直接 syscall 框架

### 1.1 RSA 密钥管理
- [ ] 生成 RSA-2048 密钥对
- [ ] PEM 格式序列化/反序列化
- [ ] 密钥持久化（`.beacon_keys` 文件）
- [ ] 公钥编译时注入 youmu（`-ldflags`）

### 1.2 对称加密
- [ ] AES-CBC-256 加解密（静态 IV `"abcdefghijklmnop"`，兼容 CS 协议）
- [ ] AES-GCM-256 加解密（更安全，用于自定义协议）
- [ ] PKCS7 填充/去填充

### 1.3 HMAC 完整性
- [ ] HMAC-SHA256 签名（16 字节截断）
- [ ] 签名验证

### 1.4 混合加密流程
- [ ] Youmu 端：生成随机 16 字节 global key → SHA256 派生 AES key + HMAC key → RSA 公钥加密 global key + metadata
- [ ] Server 端：RSA 私钥解密 → 提取 AES/HMAC key → 后续通信用 AES + HMAC

**参考**：`geacon/util/aes.go`、`geacon/util/rsa.go`、`golang_c2/src/cryptography/crypto.go`、`ShardC2/pkg/crypto/envelope.go`

### 1.5 Syscall 框架（跨平台）

**Windows**（最复杂，SSN 每个版本不同，必须运行时解析）：
- [ ] PE 导出表解析：映射 ntdll → 解析 `AddressOfNames` + `AddressOfNameOrdinals` + `AddressOfFunctions`
- [ ] Hell's Gate：直接读 `mov eax, SSN` 前字节（未被 hook 时最快）
- [ ] Tartarus' Gate：被 hook 时跟进 EDR jmp trampoline 恢复 SSN
- [ ] Halo's Gate：从相邻未 hook 函数推算（SSN 连续，±N）
- [ ] 磁盘 ntdll fallback：从 `C:\Windows\System32\ntdll.dll` 加载干净副本解析
- [ ] Chain Resolver：按优先级依次尝试 Hell's → Tartarus → Halo → 磁盘 ntdll
- [ ] SSN 缓存：同一 beacon 生命周期内解析一次，缓存复用
- [ ] API Hash 解析：运行时用 djb2/rot13 hash 而非明文字符串查找函数
- [ ] 汇编 stub：`resolve_amd64.s` 实现间接 syscall（`mov r10, rcx; mov eax, SSN; jmp ntdll_gadget`）
- [ ] 封装：`NtAllocateVirtualMemory`、`NtWriteVirtualMemory`、`NtProtectVirtualMemory`、`NtCreateThreadEx`、`NtOpenProcess`、`NtClose`

**Linux / BSD**（标准库够用）：
- [ ] `syscall_linux.go`：直接 `syscall.Syscall(SYS_MMAP, ...)` 等
- [ ] `syscall_freebsd.go`：同上，syscall 号不同
- [ ] 进程注入：`SYS_PTRACE` attach → `SYS_PROCESS_VM_WRITEV` 写入 → `SYS_CLONE` 创建线程
- [ ] 进程列表：读 `/proc/` 目录（Linux）/ `sysctl`（BSD）

**测试**：每个平台单独测试：分配内存 → 写入 → 改保护 → 验证

**参考**：`carved/implant/pkg/modules/loader/loader.go`（Windows 间接 syscall）、`sleepmask-vs/`（BeaconGate syscall）

---

## Phase 2: 协议层

**目标**：定义并实现 youmu ↔ server 的消息格式

### 2.1 消息帧（自定义二进制，不用 Protobuf）
- [ ] 二进制帧格式：`[4B total_len][AES_CBC([4B counter][4B data_len][4B reply_type][data])][16B HMAC]`
- [ ] Counter 单调递增（防重放）
- [ ] Reply type 定义（OUTPUT=0, FILE=2, ERROR=31, OUTPUT_UTF8=32 等）

### 2.2 Metadata
- [ ] 编码 metadata：`[16B AES_KEY][2B charset][4B beacon_id][4B pid][2B port][4B flags][2B os_major][2B os_minor][2B os_build][4B ptr_x64][4B ptr_gmh][4B ptr_gpa][4B internal_ip][NTS computer][NTS username][NTS process_name]`
- [ ] RSA 加密 → Base64 编码
- [ ] 支持 CS 4.0 和 4.1+ 两种 metadata 格式

### 2.3 命令定义
- [ ] 命令类型枚举（至少覆盖 Phase 3 范围）
- [ ] 命令参数 TLV 编解码：`[4B type][4B len][data]`
- [ ] 批量命令打包：`[4B total][cmd1][cmd2]...`

**参考**：`geacon/packet/packet.go`、`geacon_plus/command/misc.go`、`dissect.cobaltstrike`（metadata 字段定义）

---

## Phase 3: Server 最小可用

**目标**：Server 能接受 youmu 上线、管理会话、下发命令、接收结果

### 3.1 HTTP Handler
- [ ] GET handler：解析 Cookie 中的 metadata（Base64 解码 → RSA 解密 → 注册/心跳）
- [ ] POST handler：接收加密的命令结果（AES 解密 → 存储）
- [ ] 响应加密任务（AES 加密 → Base64 → HTTP body）
- [ ] TLS 支持（自签名证书）

### 3.2 Session 管理
- [ ] Session 注册：首次 GET → 解析 metadata → 分配 beacon ID → 存储
- [ ] Session 列表：内存存储（`sync.Map`），字段：ID、用户、计算机、IP、PID、架构、上次 check-in、sleep/jitter
- [ ] Session 超时：超过 N 倍 sleep 时间未 check-in 标记为 dead

### 3.3 任务队列
- [ ] Per-beacon 任务队列（`chan *Task` 或 `[]*Task` + mutex）
- [ ] 入队：操作者提交任务 → 写入队列
- [ ] 出队：beacon check-in → 取出所有待执行任务 → 打包下发
- [ ] 结果存储：task ID → result 映射

### 3.4 操作者接口（CLI）
- [ ] 交互式 CLI（`prompt>` 风格）
- [ ] `sessions` - 列出所有 session
- [ ] `use <id>` - 选择 session
- [ ] `shell <cmd>` - 提交 shell 命令
- [ ] `sleep <seconds> [jitter%]` - 设置心跳间隔
- [ ] `exit` - 终止 youmu
- [ ] 结果异步打印（beacon 下次 check-in 时显示）

**参考**：`golang_c2/src/server/server.go`、`ShardC2/internal/server/handlers/bot.go`、`ShardC2/internal/server/handlers/command.go`

---

## Phase 4: Youmu 最小可用

**目标**：Youmu 能上线、领取任务、执行命令、回传结果

### 4.1 主循环
- [ ] 启动 → FirstBlood（RSA 加密 metadata 发送）→ 进入心跳循环
- [ ] 心跳：GET 请求 → 收到任务 → 解密 → 执行 → POST 结果 → sleep + jitter
- [ ] Jitter：`sleep_time += rand(jitter%) - jitter/2`
- [ ] Kill date 检查：到期自动退出

### 4.2 传输层
- [ ] HTTP GET/POST（默认）
- [ ] TLS 跳过验证（`InsecureSkipVerify`）
- [ ] 自定义 User-Agent
- [ ] Cookie/Header 中携带加密 metadata

### 4.3 命令执行
- [ ] `shell`：`exec.Command("cmd.exe", "/c", cmd)` → stdout+stderr → 回传
- [ ] `sleep`：更新 sleep/jitter 配置
- [ ] `exit`：进程退出

### 4.4 配置注入
- [ ] 编译时通过 `-ldflags` 注入：Server URL、RSA 公钥、Sleep 时间、Jitter、Kill Date
- [ ] 运行时零配置（无配置文件落地）

**参考**：`geacon/cmd/main.go`、`geacon/packet/http.go`、`carved/implant/cmd/main.go`、`ShardC2/internal/agent/agent.go`

---

## Phase 5: 文件操作 + 进程管理

**目标**：扩展核心命令集

### 5.1 文件操作
- [ ] `upload`：server → youmu 文件传输（分块，base64 编码在协议中）
- [ ] `download`：youmu → server 文件传输（分块回传）
- [ ] `ls`：目录列表

### 5.2 进程操作
- [ ] `ps`：进程列表（PID、架构、用户、进程名）
- [ ] `kill <pid>`：终止进程

### 5.3 进程注入（基础，全部走 syscall）
- [ ] `inject <pid> <shellcode>`：shellcode 注入到指定进程
  - `NtOpenProcess` → `NtAllocateVirtualMemory` → `NtWriteVirtualMemory` → `NtProtectVirtualMemory` → `NtCreateThreadEx`
  - 全部间接 syscall，不调用 `VirtualAllocEx`/`WriteProcessMemory`/`CreateRemoteThread`
- [ ] `spawn <exe>`：spawn 临时进程并注入 shellcode
  - `NtCreateProcess` 或 `CreateProcessA`（CREATE_SUSPENDED）→ 注入 → `NtResumeThread`

**参考**：`geacon_plus/command/exec_*.go`、`carved/implant/pkg/modules/loader/loader.go`、`process-inject-kit/`

---

## Phase 6: Malleable C2 Profile

**目标**：流量可配置伪装

### 6.1 Profile 解析（手写，不依赖 goMalleable）
- [ ] 手写 Malleable C2 profile 解析器（参考 `goMalleable` 的结构设计，但自己实现）
- [ ] 解析 http-get、http-post、http-stager、metadata 块
- [ ] 提取：URI path、User-Agent、Header、prepend/append、编码方式
- [ ] 参考 `goMalleable/profile.go` 的数据结构，但用纯标准库实现

### 6.2 HTTP 变换引擎
- [ ] 请求变换：metadata → 编码（Base64/NetBIOS/Mask）→ prepend/append → 放入 Cookie/Header/URI
- [ ] 响应变换：body → 去除 prepend/append → 解码 → AES 解密
- [ ] POST 变换：结果 → 编码 → 放入 body（支持 id 参数附加到 URI）

### 6.3 默认 Profile
- [ ] 提供一个开箱即用的默认 profile（jQuery 风格或 Google 风格）

**参考**：`goMalleable/`、`geacon_plus/config/c2profile.go`、`OpenMalleableC2/`、`Malleable-C2-Profiles/normal/reference.profile`

---

## Phase 7: 进阶通信

**目标**：多协议、peer-to-peer

### 7.1 DNS 信道
- [ ] DNS Beacon：用 A/TXT record 检查任务可用性
- [ ] 数据编码到子域名（Base32/Base58）
- [ ] 有任务时切换到 HTTP 数据通道

### 7.2 SMB Peer-to-Peer
- [ ] Named Pipe 服务器（child beacon 等待连接）
- [ ] Named Pipe 客户端（parent beacon 连接 child）
- [ ] 任务/结果通过 pipe 双向传输
- [ ] `link`/`unlink` 命令

### 7.3 TCP Beacon
- [ ] TCP bind beacon（监听端口等待连接）
- [ ] TCP reverse beacon（连接到 parent）

### 7.4 SOCKS Proxy
- [ ] 在 server 端开启 SOCKS4/5 代理
- [ ] 通过 beacon 隧道转发 TCP 连接
- [ ] 需要 interactive mode（sleep 0）

---

## Phase 8: Evasion（规避）

**目标**：绕过基础 AV/EDR 检测

### 8.1 编译时
- [ ] garble 混淆：`garble -tiny -literals build`
- [ ] 符号剥离：`-s -w -trimpath -buildid=`
- [ ] `-H windowsgui`（Windows 无窗口）
- [ ] Per-binary Curve25519 密钥对（参考 Sliver）

### 8.2 运行时
- [ ] Sleep Mask：sleep 期间 XOR 加密 beacon 内存区域
- [ ] 间接 syscall：通过 `Nt*` syscall 代替 WinAPI（需 asm stub）
- [ ] PPID Spoofing：`UpdateProcThreadAttribute` 伪造父进程
- [ ] BlockDll：`PROC_THREAD_ATTRIBUTE_MITIGATION_POLICY` 阻止非微软 DLL

### 8.3 流量
- [ ] Procedural HTTP：每次请求随机 URL path + 扩展名 + 编码器
- [ ] 多编码器轮换（参考 Sliver：Base64/Hex/Gzip/English/PNG）
- [ ] Nonce 作为 cache-busting query parameter

---

## Phase 9: 内存马（Memory-Only / Fileless Execution）

**目标**：youmu 永远不写入磁盘，完全在内存中加载运行

### 9.1 Reflective PE Loader（自写，不用 Donut）

自实现 PE 加载器，从内存字节流加载 Go 编译的 EXE，零磁盘 I/O。

**加载流程**：
1. 从 C2 下载 youmu.exe 原始 bytes（或 stager 已下载到内存）
2. 解析 PE header：DOS header → NT headers → Optional header → Section headers
3. `NtAllocateVirtualMemory` 分配 RW 内存（大小 = SizeOfImage）
4. 拷贝每个 section 到正确的 VirtualAddress 偏移（`NtWriteVirtualMemory`）
5. 处理 relocations：遍历 `.reloc` section，对 `IMAGE_REL_BASED_DIR64` 类型修正地址
6. 解析 import table：遍历 `IMAGE_IMPORT_DESCRIPTOR`，hash-based 解析函数名（无明文 API 字符串）
7. 处理 TLS callbacks（如果存在）
8. 改内存保护：每个 section 按 Characteristics 设置（`.text` → RX，`.data` → RW）
9. 可选：擦除 PE header（前 4096 字节清零，防内存扫描）
10. `NtCreateThreadEx` 跳转到 entry point 执行

**平台差异**：

| | Windows | Linux | macOS / BSD |
|---|---|---|---|
| 格式 | PE (EXE/DLL) | ELF | Mach-O / ELF |
| 分配 | `NtAllocateVirtualMemory` | `SYS_MMAP` | `SYS_MMAP` |
| 写入 | `NtWriteVirtualMemory` | 直接 memcpy（同进程） | 直接 memcpy |
| 执行 | `NtCreateThreadEx` | `SYS_CLONE` / `SYS_MPROTECT` | `SYS_MPROTECT` + 跳转 |
| header 擦除 | 必须（PE signature 是强特征） | 可选（ELF 特征较弱） | 可选 |
| Relocation | `.reloc` section（IMAGE_REL_BASED_DIR64） | PIE + `.rela.dyn` | `LC_DYLD_INFO` |

**Go 二进制特殊处理**：
- Go binary 的 import table 很大（`kernel32.dll`、`ntdll.dll`、`ws2_32.dll` 等），需要用 hash-based 解析避免明文字符串
- Go runtime 需要 `NtCurrentTeb()` 访问 TEB（线程环境块），loader 需确保 TEB 正确初始化
- 考虑用 `-buildmode=c-shared` 编译为 DLL，降低 loader 复杂度（DLL 的 entry point 是 `DllMain`）

**参考**：`carved/implant/pkg/modules/loader/pe-loader.go`、`carved4/meltloader`、`ayoul3/reflect-pe`、`carved4/pure-go-http-memexec`

### 9.2 Stager（多语言小 loader）

Stager 是唯一可能接触磁盘的组件，目标是尽可能小（几 KB）。

**Stager 职责**：
1. 连接 C2（HTTP/HTTPS/TCP）
2. 下载 beacon 的 shellcode（加密传输）
3. 内存中解密
4. 执行 reflective loader

**Stager 实现**（每种语言独立实现，参考 `carved/stager/`）：

| 语言 | 编译大小 | 特点 | 用途 |
|------|---------|------|------|
| C | ~2KB | 最小、最可控 | 标准 EXE stager |
| Rust | ~5KB | 内存安全、无 CRT | 隐蔽 stager |
| Nim | ~3KB | 编译为 C、极小 | 隐蔽 stager |
| Zig | ~3KB | 无依赖、直接 syscall | 隐蔽 stager |
| PowerShell | ~1KB | 不需要编译 | 初始投递 |
| Go | ~1MB | 大但跨平台 | Linux/macOS stager |

**Stager 投递格式**：
- EXE（直接执行）
- DLL（rundll32 / regsvr32 加载）
- Shellcode（注入到其他进程）
- VBS/JS（Office 宏）
- HTA（HTML Application）
- LNK（快捷方式）

**参考**：`carved/stager/`（C/Rust/Nim/Zig 四种实现）

### 9.3 Sleep Mask（内存加密）

Youmu sleep 期间加密自身内存，防内存扫描器。

**实现**（Windows，全部走 syscall）：
1. 获取 beacon 自身代码段的地址和大小（通过 PEB → LDR → 模块列表）
2. `NtProtectVirtualMemory` 改为 RW
3. XOR 加密整个 `.text` section（用随机生成的 32 字节 key）
4. 加密 heap 中的关键数据（配置、密钥等）
5. 调用 `Sleep`（或 `WaitForSingleObject` / `GetQueuedCompletionStatus` 更隐蔽）
6. 醒来后解密：XOR 解密 → `NtProtectVirtualMemory` 改回 RX

**进阶技术**：
- **FOLIAGE**：sleep 时将代码段改为 `PAGE_NOACCESS`，醒来时改回 `PAGE_EXECUTE_READ`（无需加密，但访问即触发异常 → 由 beacon handler 恢复）
- **Heap 加密**：用 `RtlCreateHeap` 创建独立 heap，sleep 前加密 heap 内容
- **BeaconGate 联动**：调用 WinAPI 前先解密 → 调用 → 再加密（API 调用期间 beacon 也是加密的）

**Linux / macOS**：
- `mprotect(PROT_NONE)` 禁止所有访问（等效 FOLIAGE）
- `mprotect(PROT_READ | PROT_EXEC)` 恢复

**参考**：`sleepmask-vs/`（CS 官方实现）、`AceLdr`（社区最佳实践）、`carved4/meltloader`（RC4 加密 + sleep）

### 9.4 Module Stomping / Module Overloading

将 beacon 注入到合法 DLL 的内存空间，伪装成合法模块。

**Module Stomping 流程**：
1. `LoadLibrary` 加载一个合法 DLL（如 `pla.dll`、`amsi.dll`、`taskschd.dll`）
2. 找到该 DLL 的 `.text` section 地址和大小
3. 用 beacon 的代码覆盖 `.text`（`NtWriteVirtualMemory`）
4. 修复 beacon 的 relocations 和 imports
5. 跳转到 beacon 的 entry point

**Module Overloading 流程**（更隐蔽）：
1. `NtCreateSection` + `NtMapViewOfSection` 创建 section
2. 将 beacon DLL 映射到 section 中（只映射，不加载）
3. 用合法 DLL 的 PE header 覆盖 beacon 的 header
4. 内存中只有合法 DLL 的 header + beacon 的 code

**参考**：`sleepmask-vs/`（CS 的 `module_x64` 选项）、`BokuLoader`、`TitanLdr`

### 9.5 PE Header 擦除

启动后清除 PE signature，防内存扫描。

- [ ] 清零 DOS header 前 64 字节（`MZ` signature + DOS stub）
- [ ] 清零 NT headers（`PE\0\0` signature + FileHeader + OptionalHeader）
- [ ] 可选：清零整个 header 区域（前 4096 字节）
- [ ] 用 `NtProtectVirtualMemory` 先改 RW → 清零 → 改回 RX
- [ ] 可选：用合法 DLL 的 header 覆盖（Module Overloading）

### 9.6 完整的内存马投递链路

```
攻击者                    Stager                      C2 Server
  │                         │                            │
  │  投递 stager（EXE/宏/脚本）                           │
  │────────────────────────>│                            │
  │                         │  HTTPS GET /stage.woff     │
  │                         │───────────────────────────>│
  │                         │  ← 加密的 beacon shellcode │
  │                         │<───────────────────────────│
  │                         │                            │
  │                         │  解密 shellcode            │
  │                         │  VirtualAlloc(RW)          │
  │                         │  memcpy shellcode          │
  │                         │  VirtualProtect(RX)        │
  │                         │  CreateThread → 执行       │
  │                         │                            │
  │                         │  ┌─ Reflective Loader ──┐  │
  │                         │  │ 解析 PE              │  │
  │                         │  │ 分配内存（RW）        │  │
  │                         │  │ 拷贝 sections        │  │
  │                         │  │ 处理 relocations     │  │
  │                         │  │ 解析 imports         │  │
  │                         │  │ 改保护（RX/RW）      │  │
  │                         │  │ 擦除 PE header       │  │
  │                         │  │ 执行 entry point     │  │
  │                         │  └──────────────────────┘  │
  │                         │                            │
  │                         │  ┌─ Youmu 运行 ────────┐  │
  │                         │  │ RSA 加密 metadata    │  │
  │                         │  │ HTTPS POST /checkin  │──│──>│
  │                         │  │                      │  │   │
  │                         │  │ Sleep:               │  │   │
  │                         │  │  XOR 加密 .text      │  │   │
  │                         │  │  XOR 加密 heap       │  │   │
  │                         │  │  Sleep(60s)          │  │   │
  │                         │  │  XOR 解密 .text      │  │   │
  │                         │  │  XOR 解密 heap       │  │   │
  │                         │  │                      │  │   │
  │                         │  │ HTTPS GET /tasks     │──│──>│
  │                         │  │ ← 加密的任务         │  │<──│
  │                         │  │ 执行 → HTTPS POST    │──│──>│
  │                         │  └──────────────────────┘  │
```

**参考**：`carved4/go-crypter`（加密 loader + shellcode/PE 执行）、`carved4/meltloader`（reflective DLL loader + RC4 内存加密）、`monoxgas/sRDI`（sRDI 原始实现）、`Binject/go-donut`（Go Donut 实现）、`TheWover/donut`（Donut 原始实现）

---

## Phase 10: BOF 加载器

**目标**：支持 Beacon Object File 扩展

### 10.1 COFF 解析
- [ ] 解析 COFF header（machine type、section count、symbol table）
- [ ] 解析 section headers（`.text`、`.data`、`.bss`）
- [ ] 解析 symbol table + string table
- [ ] 处理 relocations（`AMD64_REL32`、`ADDR64`、`ADDR32NB`）

### 10.2 动态链接
- [ ] `__imp_` 前缀符号 → `GetProcAddress` 解析 Win32 API
- [ ] `DLL$Function` 命名约定解析
- [ ] 构建 GOT（Global Offset Table）

### 10.3 Beacon API
- [ ] 提供给 BOF 的回调函数：`BeaconPrintf`、`BeaconOutput`、`BeaconDataParse` 等
- [ ] 参数打包/解包（format string based）
- [ ] 输出捕获（预分配 buffer）

### 10.4 执行
- [ ] 分配可执行内存（`VirtualAlloc`）
- [ ] 拷贝 sections、应用 relocations
- [ ] 调用 entry point

**参考**：`carved/implant/pkg/modules/loader/coff.go`、`bof-vs/`、`geacon_plus/` 的 BOF 实现

---

## Phase 11: 生产化

**目标**：可靠性、可扩展性、可观测性

### 11.1 数据持久化
- [ ] SQLite 存储：sessions、tasks、results、credentials、files
- [ ] 日志：所有操作记录

### 11.2 REST API
- [ ] `/api/v1/sessions` - 会话管理
- [ ] `/api/v1/tasks` - 任务下发/查询
- [ ] `/api/v1/youmu/generate` - payload 生成
- [ ] JWT 认证 + RBAC

### 11.3 Staged Payload
- [ ] Stage listener：小 stager shellcode 下载完整 youmu
- [ ] HTTP staging（`.woff` 扩展名）
- [ ] AES-CBC 加密 stage

### 11.4 Payload 生成
- [ ] 动态编译：生成 Go 源码 → 注入配置 → `go build` 交叉编译
- [ ] 多格式：EXE、DLL、Shellcode（sRDI）、Service EXE
- [ ] 输出：Windows/Linux/macOS × amd64/386/arm64

---

## 实现优先级

```
Phase 0 + 1 + 2 + 3 + 4       ← 最小可用（先跑通）
        ↓
Phase 5 + 6                    ← 核心功能
        ↓
Phase 7 + 8                    ← 进阶能力
        ↓
Phase 9 (内存马)               ← 文件less 执行（核心竞争力）
        ↓
Phase 10 (BOF) + 11 (生产化)   ← 扩展 + 产品化
```

**第一个里程碑**：Phase 0-4 完成后，应该能做到：
1. 启动 server
2. 编译 youmu（编译时注入 server 地址 + RSA 公钥）
3. 运行 youmu → 自动上线
4. 在 CLI 中 `shell whoami` → 看到结果

**第二个里程碑**：Phase 9 完成后，应该能做到：
1. Server 生成加密的 youmu shellcode
2. Stager 下载 shellcode → 内存中加载 youmu → 零落地
3. Youmu sleep 时自身内存加密
4. PE header 启动后擦除
5. Linux 上通过 `memfd_create` 文件less 执行

这是最小 viable 产品，之后每个 phase 都是增量扩展。
