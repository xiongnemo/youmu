package commands

import (
	"math/rand"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"youmu/shared"
)

// Dispatcher routes tasks to the appropriate command handler.
type Dispatcher struct {
	handlers map[uint32]Handler
}

// Handler is a function that executes a command and returns a result.
type Handler func(args []byte) *shared.TaskResult

// NewDispatcher creates a new command dispatcher with built-in handlers.
func NewDispatcher() *Dispatcher {
	d := &Dispatcher{
		handlers: make(map[uint32]Handler),
	}
	d.Register(shared.CMD_TYPE_SHELL, d.handleShell)
	d.Register(shared.CMD_TYPE_EXIT, d.handleExit)
	RegisterFileCommands(d)
	RegisterProcessCommands(d)
	RegisterSocksCommands(d)
	return d
}

// Register adds a command handler.
func (d *Dispatcher) Register(cmdType uint32, handler Handler) {
	d.handlers[cmdType] = handler
}

// Dispatch routes a task to the appropriate handler.
func (d *Dispatcher) Dispatch(task *shared.Task) *shared.TaskResult {
	handler, ok := d.handlers[task.CmdType]
	if !ok {
		return &shared.TaskResult{
			TaskID:       task.ID,
			BeaconID:     task.BeaconID,
			CallbackType: shared.CALLBACK_ERROR,
			Output:       []byte("unsupported command type"),
		}
	}
	return handler(task.Args)
}

// handleShell executes a shell command.
func (d *Dispatcher) handleShell(args []byte) *shared.TaskResult {
	cmdStr := string(args)

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd.exe", "/c", cmdStr)
	} else {
		cmd = exec.Command("/bin/sh", "-c", cmdStr)
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		errMsg := err.Error()
		if len(output) > 0 {
			errMsg = string(output) + "\n" + errMsg
		}
		return &shared.TaskResult{
			CallbackType: shared.CALLBACK_ERROR,
			Output:       []byte(errMsg),
		}
	}

	// Trim trailing newlines
	output = []byte(strings.TrimRight(string(output), "\r\n"))
	return &shared.TaskResult{
		CallbackType: shared.CALLBACK_OUTPUT,
		Output:       output,
	}
}

// handleExit signals the youmu to exit.
func (d *Dispatcher) handleExit(args []byte) *shared.TaskResult {
	return &shared.TaskResult{
		CallbackType: shared.CALLBACK_OUTPUT,
		Output:       []byte("exit"),
	}
}

// IsExitResult checks if a result indicates an exit command.
func IsExitResult(result *shared.TaskResult) bool {
	return string(result.Output) == "exit"
}

// SleepWithJitter sleeps for the specified duration with jitter.
func SleepWithJitter(sleepMs, jitterPct int) {
	if sleepMs <= 0 {
		return
	}
	jitter := int(float64(sleepMs) * float64(jitterPct) / 100.0)
	actual := sleepMs + rand.Intn(2*jitter) - jitter
	if actual < 0 {
		actual = 0
	}
	time.Sleep(time.Duration(actual) * time.Millisecond)
}
