# Command Reference

This page separates command handlers that are registered in the current dispatcher from CS-compatible IDs that are only reserved in `shared/constants.go`.

## Implemented Dispatcher Commands

`pkg/commands.NewDispatcher()` registers shell, exit, file, process, and SOCKS handlers. These are the command names currently handled by the Youmu dispatcher.

| Command | ID | Current behavior | Argument format | Platform notes |
|---------|----|------------------|-----------------|----------------|
| `shell` | 78 | Runs a command through the platform shell and returns combined output. | Command string | Windows uses `cmd.exe /c`; other platforms use `/bin/sh -c`. |
| `exit` | 3 | Returns the exit marker consumed by the main loop. | None | All platforms. |
| `upload` | 10 | Writes one complete file payload to disk. | `[4B name_len][name][data]` | All platforms. Chunked upload is not registered. |
| `download` | 11 | Reads a file and returns it as `CALLBACK_FILE`. | File path | All platforms. |
| `ls` | 53 | Lists one directory. | Directory path, or empty for current directory | All platforms. |
| `pwd` | 39 | Returns the current working directory. | None | All platforms. |
| `cd` | 5 | Changes the process working directory. | Directory path | All platforms. |
| `mkdir` | 54 | Creates a directory path. | Directory path | All platforms. |
| `rm` | 55 | Removes one file path. | File path | All platforms. |
| `mv` | 58 | Renames or moves one path. | `old\x00new` | All platforms. |
| `ps` | 32 | Lists processes where the platform helper exists. | None | Linux uses `/proc`; macOS/BSD and Windows helpers are still placeholders. |
| `kill` | 38 | Sends a process kill request by PID. | PID string | All platforms through Go's `os.Process`. |
| `socks_start` | 43 | Starts the current SOCKS helper. | `port [version]` | Limited implementation, see SOCKS notes below. |
| `socks_stop` | 44 | Stops the current SOCKS helper. | None | Limited implementation, see SOCKS notes below. |

## Reserved Constants And Roadmap IDs

`shared/constants.go` keeps more CS-compatible command IDs than the dispatcher handles today. These constants are reserved for compatibility and planning, but they are not implemented dispatcher commands unless they appear in the table above.

| Constant | ID | Current status |
|----------|----|----------------|
| `CMD_TYPE_SHELL_ANSI` | 79 | Reserved, not registered. |
| `CMD_TYPE_SLEEP` | 4 | Reserved, not registered. |
| `CMD_TYPE_UPLOAD_CHUNK` | 67 | Reserved, not registered. |
| `CMD_TYPE_CANCEL_DOWNLOAD` | 56 | Reserved, not registered. |
| `CMD_TYPE_CP` | 57 | Reserved, not registered. |
| `CMD_TYPE_INJECT` | 9 | Reserved roadmap ID, not registered. |
| `CMD_TYPE_SPAWN` | 34 | Reserved roadmap ID, not registered. |
| `CMD_TYPE_SPAWNAS` | 36 | Reserved roadmap ID, not registered. |
| `CMD_TYPE_SPAWNU` | 35 | Reserved roadmap ID, not registered. |
| `CMD_TYPE_KEYLOGGER_START` | 30 | Reserved roadmap ID, not registered. |
| `CMD_TYPE_KEYLOGGER_STOP` | 31 | Reserved roadmap ID, not registered. |
| `CMD_TYPE_KEYLOGGER_DUMP` | 92 | Reserved roadmap ID, not registered. |
| `CMD_TYPE_SCREENSHOT` | 88 | Reserved roadmap ID, not registered. |
| `CMD_TYPE_STEAL_TOKEN` | 19 | Reserved roadmap ID, not registered. |
| `CMD_TYPE_MAKE_TOKEN` | 20 | Reserved roadmap ID, not registered. |
| `CMD_TYPE_REV2SELF` | 21 | Reserved roadmap ID, not registered. |
| `CMD_TYPE_GETSYSTEM` | 14 | Reserved roadmap ID, not registered. |
| `CMD_TYPE_HASHDUMP` | 17 | Reserved roadmap ID, not registered. |
| `CMD_TYPE_PORTSCAN` | 61 | Reserved roadmap ID, not registered. |
| `CMD_TYPE_NET_VIEW` | 51 | Reserved roadmap ID, not registered. |
| `CMD_TYPE_JOB_LIST` | 70 | Reserved roadmap ID, not registered. |
| `CMD_TYPE_JOB_KILL` | 71 | Reserved roadmap ID, not registered. |
| `CMD_TYPE_BOF_EXECUTE` | 100 | Reserved roadmap ID, not registered. |
| `CMD_TYPE_INLINE_EXECUTE` | 101 | Reserved roadmap ID, not registered. |
| `CMD_TYPE_EXEC_ASM` | 89 | Reserved roadmap ID, not registered. |
| `CMD_TYPE_LINK` | 48 | Reserved peer-beacon ID, not registered. |
| `CMD_TYPE_UNLINK` | 49 | Reserved peer-beacon ID, not registered. |
| `CMD_TYPE_MODE` | 46 | Reserved transport-mode ID, not registered. |

`link` and `unlink` are reserved constants only. They should not be documented as implemented dispatcher commands until code registers handlers for them.

## Callback Types

| Type | ID | Current use |
|------|----|-------------|
| `CALLBACK_OUTPUT` | 0 | Standard command output. |
| `CALLBACK_FILE` | 2 | File download data. |
| `CALLBACK_POST_ERROR` | 13 | Reserved callback constant. |
| `CALLBACK_PROCESS_LIST` | 17 | Reserved callback constant. |
| `CALLBACK_ERROR` | 31 | Error output. |
| `CALLBACK_OUTPUT_UTF8` | 32 | UTF-8 output constant. |

## SOCKS Notes

The dispatcher registers `socks_start` and `socks_stop`, but the current helper is limited. It starts a local SOCKS4 or SOCKS5 listener in the Youmu process and uses direct TCP connections from that process. It is not a full team-server multiplexed SOCKS transport.

The server task policy reserves SOCKS command IDs, so they are not queueable through REST or `SessionManager.EnqueueTask` by default. Treat them as local dispatcher helper coverage, not as a server tasking surface.

## Related Documents

- [Communication Protocol](protocol.md), frame and HTTP route details.
- [Architecture](architecture.md), project layout and component map.
