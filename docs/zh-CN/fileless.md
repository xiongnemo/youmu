# 内存马（Fileless Execution）

> **其他语言**: [English](../en/fileless.md)

## 实现状态

本页只同步 fileless 相关工作的当前状态。它不是操作指南，也不记录可直接运行的内存执行流程。

| 领域 | 状态 | 说明 |
|------|------|------|
| 反射加载 | 路线图 / 部分学习笔记 | `pkg/reflector` 包含早期加载器研究代码和按平台拆分的实验。端到端反射执行尚未完成。 |
| Staging | 服务端部分开发中 | `pkg/server/stager` 已存在，但 staged delivery 默认不是完整生产路径。 |
| Fileless execution | 路线图 | implant 目前没有完整的不落地加载并运行路径。 |
| Sleep Mask | 实验性辅助代码 | `pkg/sleepmask` 包含辅助实验代码，不代表项目已具备端到端 fileless 能力。 |

## 范围

这一部分以学习为目标，用来记录加载器、staging 和内存保护概念未来如何接入架构。除非具体功能页或测试标记为已实现，否则相关代码都应视为未完成脚手架。

## 当前已有内容

- 加载器相关实验的包结构。
- 实验性的 sleep mask 辅助代码。
- 正在开发的服务端 staging 代码。
- 面向未来设计说明的文档占位。

## 尚未实现

- 从 staged payload 完成反射 PE 或 ELF 执行。
- 端到端 fileless implant 启动。
- 支持的 staging 或纯内存执行操作流程。
- 跨平台生产可用的 sleep masking。

## 相关文档

- [Syscall 层](syscall.md)
- [Evasion](evasion.md)
- [构建指南](building.md)
