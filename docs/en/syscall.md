# Syscall Layer

## Implementation status

This page tracks platform syscall wrapper status. The syscall layer exists to keep low level platform calls isolated and to support learning about OS interfaces. It should not be read as a claim that the project bypasses endpoint protections.

| Area | Status | Notes |
|------|--------|-------|
| Windows wrappers | Partial | Windows specific files define Nt oriented wrappers and resolver scaffolding. Coverage is limited to the calls the project currently studies. |
| Windows resolver | Partial / experimental | Resolver code exists for learning and platform exploration. Behavior varies by build target and isn't a general compatibility guarantee. |
| Assembly entry points | Partial | Architecture specific stubs exist where needed by the experimental wrapper layer. |
| Linux wrappers | Partial | Linux code uses standard library syscall support for selected memory and process related calls. |
| macOS and FreeBSD | Basic / partial | Platform files exist where the project needs compile time separation, with limited feature coverage. |

## Scope

The syscall package is an internal abstraction layer. It centralizes platform specific names, call shapes, and build tags so higher level packages don't spread OS specific details across the codebase.

## What exists today

- Platform split Go files under `pkg/syscall`.
- Windows resolver and PE parsing study code.
- Selected wrapper functions used by experimental loader and process work.
- Build tag separation for supported operating systems.

## What is not implemented

- Complete syscall coverage for every platform.
- A stable public API for external callers.
- A documented bypass workflow.
- Guaranteed behavior across all OS versions.

## Related docs

- [Architecture](architecture.md)
- [Fileless Execution](fileless.md)
- [Evasion](evasion.md)
