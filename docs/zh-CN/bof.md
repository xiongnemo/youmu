# BOF 加载器

> **其他语言**: [English](../en/bof.md)

## 实现状态

本页只用高层方式说明当前 BOF 工作状态。项目已有面向 parser 的骨架，但完整的进程内 BOF 执行和 Beacon 兼容 callback 尚未完成。

| 领域 | 状态 | 说明 |
|------|------|------|
| COFF 解析 | 骨架 / 部分实现 | `pkg/bof` 包含用于学习和未来 loader 开发的结构解析代码。 |
| Relocation 处理 | 部分实现 | relocation 相关代码尚不完整，不应视为受支持执行路径。 |
| Import 解析 | 部分实现 | import 处理还不是完整 Win32 或跨平台 resolver。 |
| BOF 执行 | 未完成 | 项目目前没有支持在 beacon 进程内运行 BOF 的完整流程。 |
| Beacon callbacks | 未完成 | callback 兼容性仍是路线图内容。 |

## 范围

BOF 支持目前属于学习和架构区域。现有代码可用于理解 COFF 结构和未来 loader 边界，不代表项目已具备完整 Beacon Object File 支持。

## 当前已有内容

- COFF 相关数据结构。
- 早期 parser 和 loader 脚手架。
- import、relocation 和 callback 的占位区域。

## 尚未实现

- 完整 BOF 执行。
- 完整 Beacon callback 兼容。
- 支持的 BOF 运行结果操作命令路径。
- 跨平台 BOF runtime 支持。

## 相关文档

- [Syscall 层](syscall.md)
- [命令参考](commands.md)
