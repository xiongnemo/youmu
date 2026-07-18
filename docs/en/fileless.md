# Fileless Execution

## Implementation status

This page describes the current project status for fileless related work. It is not an operator guide and doesn't document runnable fileless execution.

| Area | Status | Notes |
|------|--------|-------|
| Reflective loading | Roadmap / partial learning notes | `pkg/reflector` contains early loader study code and platform scoped experiments. End to end reflective execution is not complete. |
| Staging | Partial server side notes | `pkg/server/stager` exists as development work, but staged delivery isn't mounted as a complete production path by default. |
| Fileless execution | Roadmap | The implant doesn't currently provide a complete diskless load and run path. |
| Sleep mask | Experimental helper code | `pkg/sleepmask` contains helper experiments. It doesn't make the project an end to end fileless implant. |

## Scope

The goal for this area is educational: track how loader, staging, and memory protection concepts may fit into the architecture over time. Current code should be treated as incomplete scaffolding unless a specific feature page or test marks it implemented.

## What exists today

- Package structure for loader related experiments.
- Experimental sleep mask helper code.
- Server side staging code under active development.
- Documentation placeholders for future design notes.

## What is not implemented

- Complete reflective PE or ELF execution from a staged payload.
- End to end fileless implant startup.
- A supported operator workflow for staging or memory only execution.
- Production ready sleep masking across platforms.

## Related docs

- [Syscall Layer](syscall.md)
- [Evasion](evasion.md)
- [Building](building.md)
