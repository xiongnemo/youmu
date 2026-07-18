# 命令参考

> **其他语言**: [English](../en/commands.md)

本文区分当前调度器已经注册的命令处理器，以及 `shared/constants.go` 中仅保留的 CS 兼容 ID。

## 已实现的调度器命令

`pkg/commands.NewDispatcher()` 当前注册 shell、exit、文件、进程和 SOCKS 处理器。下表只列出当前 Youmu 调度器会处理的命令。

| 命令 | ID | 当前行为 | 参数格式 | 平台说明 |
|------|----|----------|----------|----------|
| `shell` | 78 | 通过平台 shell 运行命令，并返回合并输出。 | 命令字符串 | Windows 使用 `cmd.exe /c`，其他平台使用 `/bin/sh -c`。 |
| `exit` | 3 | 返回主循环识别的退出标记。 | 无 | 全平台。 |
| `upload` | 10 | 将一个完整文件载荷写入磁盘。 | `[4B name_len][name][data]` | 全平台。分块上传未注册。 |
| `download` | 11 | 读取文件，并以 `CALLBACK_FILE` 返回。 | 文件路径 | 全平台。 |
| `ls` | 53 | 列出一个目录。 | 目录路径，或留空表示当前目录 | 全平台。 |
| `pwd` | 39 | 返回当前工作目录。 | 无 | 全平台。 |
| `cd` | 5 | 切换进程工作目录。 | 目录路径 | 全平台。 |
| `mkdir` | 54 | 创建目录路径。 | 目录路径 | 全平台。 |
| `rm` | 55 | 删除一个文件路径。 | 文件路径 | 全平台。 |
| `mv` | 58 | 重命名或移动一个路径。 | `old\x00new` | 全平台。 |
| `ps` | 32 | 在平台辅助实现存在时列出进程。 | 无 | Linux 使用 `/proc`，macOS/BSD 和 Windows 辅助实现仍是占位。 |
| `kill` | 38 | 按 PID 发送进程终止请求。 | PID 字符串 | 通过 Go 的 `os.Process` 实现。 |
| `socks_start` | 43 | 启动当前 SOCKS 辅助实现。 | `port [version]` | 有限实现，见下方 SOCKS 说明。 |
| `socks_stop` | 44 | 停止当前 SOCKS 辅助实现。 | 无 | 有限实现，见下方 SOCKS 说明。 |

## 保留常量和路线图 ID

`shared/constants.go` 保留了比当前调度器更多的 CS 兼容命令 ID。这些常量用于兼容和规划，但除非出现在上面的表格中，否则并不是已经实现的调度器命令。

| 常量 | ID | 当前状态 |
|------|----|----------|
| `CMD_TYPE_SHELL_ANSI` | 79 | 保留，未注册。 |
| `CMD_TYPE_SLEEP` | 4 | 保留，未注册。 |
| `CMD_TYPE_UPLOAD_CHUNK` | 67 | 保留，未注册。 |
| `CMD_TYPE_CANCEL_DOWNLOAD` | 56 | 保留，未注册。 |
| `CMD_TYPE_CP` | 57 | 保留，未注册。 |
| `CMD_TYPE_INJECT` | 9 | 路线图保留 ID，未注册。 |
| `CMD_TYPE_SPAWN` | 34 | 路线图保留 ID，未注册。 |
| `CMD_TYPE_SPAWNAS` | 36 | 路线图保留 ID，未注册。 |
| `CMD_TYPE_SPAWNU` | 35 | 路线图保留 ID，未注册。 |
| `CMD_TYPE_KEYLOGGER_START` | 30 | 路线图保留 ID，未注册。 |
| `CMD_TYPE_KEYLOGGER_STOP` | 31 | 路线图保留 ID，未注册。 |
| `CMD_TYPE_KEYLOGGER_DUMP` | 92 | 路线图保留 ID，未注册。 |
| `CMD_TYPE_SCREENSHOT` | 88 | 路线图保留 ID，未注册。 |
| `CMD_TYPE_STEAL_TOKEN` | 19 | 路线图保留 ID，未注册。 |
| `CMD_TYPE_MAKE_TOKEN` | 20 | 路线图保留 ID，未注册。 |
| `CMD_TYPE_REV2SELF` | 21 | 路线图保留 ID，未注册。 |
| `CMD_TYPE_GETSYSTEM` | 14 | 路线图保留 ID，未注册。 |
| `CMD_TYPE_HASHDUMP` | 17 | 路线图保留 ID，未注册。 |
| `CMD_TYPE_PORTSCAN` | 61 | 路线图保留 ID，未注册。 |
| `CMD_TYPE_NET_VIEW` | 51 | 路线图保留 ID，未注册。 |
| `CMD_TYPE_JOB_LIST` | 70 | 路线图保留 ID，未注册。 |
| `CMD_TYPE_JOB_KILL` | 71 | 路线图保留 ID，未注册。 |
| `CMD_TYPE_BOF_EXECUTE` | 100 | 路线图保留 ID，未注册。 |
| `CMD_TYPE_INLINE_EXECUTE` | 101 | 路线图保留 ID，未注册。 |
| `CMD_TYPE_EXEC_ASM` | 89 | 路线图保留 ID，未注册。 |
| `CMD_TYPE_LINK` | 48 | Peer beacon 保留 ID，未注册。 |
| `CMD_TYPE_UNLINK` | 49 | Peer beacon 保留 ID，未注册。 |
| `CMD_TYPE_MODE` | 46 | 传输模式保留 ID，未注册。 |

`link` 和 `unlink` 目前只是保留常量。只有代码注册对应处理器后，才应把它们写成已实现的调度器命令。

## 回调类型

| 类型 | ID | 当前用途 |
|------|----|----------|
| `CALLBACK_OUTPUT` | 0 | 标准命令输出。 |
| `CALLBACK_FILE` | 2 | 文件下载数据。 |
| `CALLBACK_POST_ERROR` | 13 | 保留回调常量。 |
| `CALLBACK_PROCESS_LIST` | 17 | 保留回调常量。 |
| `CALLBACK_ERROR` | 31 | 错误输出。 |
| `CALLBACK_OUTPUT_UTF8` | 32 | UTF-8 输出常量。 |

## SOCKS 说明

调度器注册了 `socks_start` 和 `socks_stop`，但当前辅助实现是有限的。它在 Youmu 进程内启动本地 SOCKS4 或 SOCKS5 监听器，并由该进程直接建立 TCP 连接。它还不是完整的 team server 复用 SOCKS 传输。

server task policy 会保留 SOCKS 命令 ID，因此默认不能通过 REST 或 `SessionManager.EnqueueTask` 排队。应把它们视为本地调度器辅助覆盖，而不是 server 任务下发表面。

## 相关文档

- [通信协议](protocol.md)，帧格式和 HTTP 路由细节。
- [架构设计](architecture.md)，项目布局和组件关系。
