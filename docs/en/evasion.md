# Evasion

## Implementation status

This page tracks high level status for evasion related code. Youmu currently has limited traffic shaping helpers and build time options. Process evasion, protection bypasses, and memory hiding techniques are roadmap or experimental unless stated otherwise.

| Area | Status | Notes |
|------|--------|-------|
| Build flags | Implemented as build configuration | The project documents normal Go build flags and optional garble use. Garble is external and manual. |
| Procedural HTTP paths | Helper level | Request path variation exists as traffic shaping support, not as a complete evasion system. |
| User-Agent rotation | Helper level | The implant can vary selected client metadata from configured choices. |
| Sleep and jitter | Implemented for beacon timing | Timing variation is part of normal beacon communication behavior. |
| Process evasion | Roadmap | PPID spoofing, module stomping, ETW changes, AMSI changes, and unhooking are not implemented features. |
| Sleep mask | Experimental helper code | See the fileless documentation for current scope. |
| Syscall layer | Partial platform support | Syscall wrappers and resolvers exist for learning and platform abstraction. They aren't documented here as a protection bypass. |

## Scope

The current implementation should be read as communication shaping and build configuration work. It doesn't claim full stealth, endpoint protection bypass, or production ready evasion.

## What exists today

- Traffic path variation helpers.
- User-Agent selection support.
- Sleep and jitter timing behavior.
- Optional build flag documentation.

## What is not implemented

- Process parent spoofing.
- Module stomping.
- ETW or AMSI patching.
- NTDLL unhooking.
- A complete memory hiding system.

## Related docs

- [Syscall Layer](syscall.md)
- [Fileless Execution](fileless.md)
- [Malleable C2](profile.md)
