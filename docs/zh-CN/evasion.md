# Evasion 技术

> **其他语言**: [English](../en/evasion.md)

## 实现状态

本页只记录 evasion 相关代码的高层状态。Youmu 目前已有的内容主要是有限的流量形态辅助代码和构建选项。进程规避、保护绕过和内存隐藏技术仍属于路线图或实验内容，除非文档明确标记为已完成。

| 领域 | 状态 | 说明 |
|------|------|------|
| 构建参数 | 作为构建配置已记录 | 项目记录了常规 Go 构建参数和可选 garble 用法。garble 是外部手动步骤。 |
| Procedural HTTP 路径 | 辅助级别 | 请求路径变化用于流量形态调整，不是完整 evasion 系统。 |
| User-Agent 轮换 | 辅助级别 | implant 可以从配置选择中切换客户端元数据。 |
| Sleep + Jitter | Beacon timing 已实现 | 时间变化属于正常 beacon 通信行为。 |
| 进程规避 | 路线图 | PPID spoofing、module stomping、ETW 调整、AMSI 调整和 unhooking 都不是已实现功能。 |
| Sleep Mask | 实验性辅助代码 | 当前范围见 fileless 文档。 |
| Syscall 层 | 部分平台支持 | syscall wrapper 和 resolver 用于学习与平台抽象，本页不把它描述为保护绕过能力。 |

## 范围

当前实现应理解为通信形态和构建配置工作。它不声明完整隐蔽能力、终端防护绕过能力或生产可用的 evasion 能力。

## 当前已有内容

- 流量路径变化辅助代码。
- User-Agent 选择支持。
- Sleep 和 jitter timing 行为。
- 可选构建参数文档。

## 尚未实现

- 父进程伪装。
- Module stomping。
- ETW 或 AMSI patching。
- NTDLL unhooking。
- 完整内存隐藏系统。

## 相关文档

- [Syscall 层](syscall.md)
- [内存马](fileless.md)
- [Malleable C2](profile.md)
