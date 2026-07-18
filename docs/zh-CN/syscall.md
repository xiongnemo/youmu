# Syscall 层

> **其他语言**: [English](../en/syscall.md)

## 实现状态

本页记录平台 syscall wrapper 的当前状态。syscall 层用于隔离底层平台调用，并帮助学习操作系统接口。不应把它理解为项目已经具备终端防护绕过能力。

| 领域 | 状态 | 说明 |
|------|------|------|
| Windows wrappers | 部分实现 | Windows 专用文件定义了 Nt 相关 wrapper 和 resolver 脚手架。覆盖范围只限于项目当前研究的调用。 |
| Windows resolver | 部分 / 实验性 | resolver 代码用于学习和平台探索。行为会受构建目标影响，不是通用兼容性保证。 |
| 汇编入口 | 部分实现 | 实验性 wrapper 层需要的位置有架构特定 stub。 |
| Linux wrappers | 部分实现 | Linux 代码使用标准库 syscall 支持选定的内存和进程相关调用。 |
| macOS 与 FreeBSD | 基础 / 部分实现 | 平台文件用于编译期拆分，功能覆盖有限。 |

## 范围

syscall package 是内部抽象层。它集中管理平台特定名称、调用形状和 build tags，避免上层包到处散落操作系统细节。

## 当前已有内容

- `pkg/syscall` 下按平台拆分的 Go 文件。
- Windows resolver 和 PE parsing 学习代码。
- 被实验性 loader 和 process 工作使用的部分 wrapper 函数。
- 面向支持操作系统的 build tag 拆分。

## 尚未实现

- 每个平台的完整 syscall 覆盖。
- 面向外部调用者的稳定公开 API。
- 绕过流程文档。
- 跨所有 OS 版本的行为保证。

## 相关文档

- [架构设计](architecture.md)
- [内存马](fileless.md)
- [Evasion](evasion.md)
