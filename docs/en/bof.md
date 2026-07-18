# BOF Loader

## Implementation status

This page describes the current BOF work at a high level. The project has a parser oriented skeleton, but complete in process BOF execution and Beacon compatible callbacks are not finished.

| Area | Status | Notes |
|------|--------|-------|
| COFF parsing | Skeleton / partial | `pkg/bof` contains structural parsing work used for learning and future loader development. |
| Relocation handling | Partial | Relocation related code is incomplete and shouldn't be treated as a supported execution path. |
| Import resolution | Partial | Import handling is not a complete Win32 or cross platform resolver. |
| BOF execution | Incomplete | The project doesn't currently provide a supported flow for running BOFs inside the beacon process. |
| Beacon callbacks | Incomplete | Callback compatibility is a roadmap item. |

## Scope

BOF support is currently a learning and architecture area. The code is useful for understanding COFF structure and shaping future loader boundaries, not for claiming full Beacon Object File support.

## What exists today

- COFF oriented data structures.
- Early parser and loader scaffolding.
- Placeholder areas for imports, relocations, and callbacks.

## What is not implemented

- Complete BOF execution.
- Complete Beacon callback compatibility.
- A supported operator command path for BOF run results.
- Cross platform BOF runtime support.

## Related docs

- [Syscall Layer](syscall.md)
- [Command Reference](commands.md)
