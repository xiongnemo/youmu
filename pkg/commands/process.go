package commands

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"

	"youmu/shared"
)

// ProcessInfo represents a running process.
type ProcessInfo struct {
	PID        int
	PPID       int
	Name       string
	Arch       string // x86 or x64
	Username   string
	SessionID  int
	Executable string
}

// handlePs lists running processes.
func handlePs(args []byte) *shared.TaskResult {
	processes, err := listProcesses()
	if err != nil {
		return errResult(fmt.Sprintf("ps: %v", err))
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "%-8s %-8s %-6s %-8s %-8s %s\n", "PID", "PPID", "Arch", "Session", "User", "Name")
	for _, p := range processes {
		fmt.Fprintf(&sb, "%-8d %-8d %-6s %-8d %-8s %s\n",
			p.PID, p.PPID, p.Arch, p.SessionID, p.Username, p.Name)
	}

	return okResult([]byte(sb.String()))
}

// handleKill terminates a process by PID.
// Args format: [PID string]
func handleKill(args []byte) *shared.TaskResult {
	pid, err := strconv.Atoi(strings.TrimSpace(string(args)))
	if err != nil {
		return errResult(fmt.Sprintf("kill: invalid PID: %v", err))
	}

	proc, err := os.FindProcess(pid)
	if err != nil {
		return errResult(fmt.Sprintf("kill: process %d not found: %v", pid, err))
	}

	if err := proc.Kill(); err != nil {
		return errResult(fmt.Sprintf("kill: %v", err))
	}

	return okResult([]byte(fmt.Sprintf("killed process %d", pid)))
}

// listProcesses lists running processes using platform-specific methods.
func listProcesses() ([]ProcessInfo, error) {
	if runtime.GOOS == "windows" {
		return listProcessesWindows()
	}
	return listProcessesUnix()
}

// listProcessesUnix lists processes on Linux/macOS using /proc or ps.
func listProcessesUnix() ([]ProcessInfo, error) {
	// Try /proc on Linux
	entries, err := os.ReadDir("/proc")
	if err == nil {
		return listProcessesProcfs(entries)
	}

	// Fallback: use ps command
	return listProcessesPS()
}

// listProcessesProcfs reads process info from /proc filesystem (Linux).
func listProcessesProcfs(entries []os.DirEntry) ([]ProcessInfo, error) {
	var processes []ProcessInfo

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		pid, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue
		}

		// Read /proc/PID/status
		statusData, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid))
		if err != nil {
			continue
		}

		p := ProcessInfo{
			PID:  pid,
			Arch: runtime.GOARCH,
		}

		lines := strings.Split(string(statusData), "\n")
		for _, line := range lines {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) != 2 {
				continue
			}
			key := strings.TrimSpace(parts[0])
			val := strings.TrimSpace(parts[1])
			switch key {
			case "Name":
				p.Name = val
			case "PPid":
				ppid, _ := strconv.Atoi(val)
				p.PPID = ppid
			case "Uid":
				uids := strings.Fields(val)
				if len(uids) > 0 {
					p.Username = uids[0]
				}
			}
		}

		// Read /proc/PID/cmdline for executable
		cmdline, err := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid))
		if err == nil {
			parts := strings.Split(string(cmdline), "\x00")
			if len(parts) > 0 {
				p.Executable = parts[0]
			}
		}

		if p.Name == "" {
			p.Name = fmt.Sprintf("[%d]", pid)
		}

		processes = append(processes, p)
	}

	return processes, nil
}

// listProcessesPS uses the ps command (fallback for macOS/BSD).
func listProcessesPS() ([]ProcessInfo, error) {
	// Use os/exec to call ps
	// This is a fallback - not ideal but works cross-platform
	return nil, fmt.Errorf("ps command not implemented for this platform")
}

// listProcessesWindows lists processes on Windows.
// Uses tasklist command as a simple implementation.
// A real implementation would use NtQuerySystemInformation.
func listProcessesWindows() ([]ProcessInfo, error) {
	// Placeholder - will be implemented with syscall in Phase 5
	return nil, fmt.Errorf("Windows process listing not yet implemented")
}

// RegisterProcessCommands registers all process management handlers.
func RegisterProcessCommands(d *Dispatcher) {
	d.Register(shared.CMD_TYPE_PS, handlePs)
	d.Register(shared.CMD_TYPE_KILL, handleKill)
}
