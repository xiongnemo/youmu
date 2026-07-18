package commands

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"youmu/shared"
)

// handleUpload receives file data and writes it to disk.
// Args format: [4B filename_len][filename][file_data]
func handleUpload(args []byte) *shared.TaskResult {
	if len(args) < 4 {
		return errResult("upload: args too short")
	}

	nameLen := binary.BigEndian.Uint32(args[:4])
	if uint32(len(args)) < 4+nameLen {
		return errResult("upload: filename truncated")
	}

	filename := string(args[4 : 4+nameLen])
	data := args[4+nameLen:]

	if err := os.WriteFile(filename, data, 0644); err != nil {
		return errResult(fmt.Sprintf("upload: %v", err))
	}

	return okResult([]byte(fmt.Sprintf("uploaded %s (%d bytes)", filename, len(data))))
}

// handleDownload reads a file and returns its contents.
// Args format: [filename string]
func handleDownload(args []byte) *shared.TaskResult {
	filename := string(args)
	data, err := os.ReadFile(filename)
	if err != nil {
		return errResult(fmt.Sprintf("download: %v", err))
	}

	// Prepend filename length + filename to the data
	nameBytes := []byte(filepath.Base(filename))
	header := make([]byte, 4+len(nameBytes))
	binary.BigEndian.PutUint32(header[:4], uint32(len(nameBytes)))
	copy(header[4:], nameBytes)

	result := append(header, data...)
	return &shared.TaskResult{
		CallbackType: shared.CALLBACK_FILE,
		Output:       result,
	}
}

// handleLs lists directory contents.
// Args format: [directory path] or empty for current directory
func handleLs(args []byte) *shared.TaskResult {
	dir := string(args)
	if dir == "" {
		var err error
		dir, err = os.Getwd()
		if err != nil {
			return errResult(fmt.Sprintf("ls: %v", err))
		}
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return errResult(fmt.Sprintf("ls: %v", err))
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name() < entries[j].Name()
	})

	var sb strings.Builder
	for _, e := range entries {
		info, err := e.Info()
		if err != nil {
			continue
		}
		mode := info.Mode().String()
		size := info.Size()
		modTime := info.ModTime().Format(time.DateTime)
		name := e.Name()
		if e.IsDir() {
			name += "/"
		}
		fmt.Fprintf(&sb, "%s %10d %s %s\n", mode, size, modTime, name)
	}

	return okResult([]byte(sb.String()))
}

// handlePwd returns the current working directory.
func handlePwd(args []byte) *shared.TaskResult {
	dir, err := os.Getwd()
	if err != nil {
		return errResult(fmt.Sprintf("pwd: %v", err))
	}
	return okResult([]byte(dir))
}

// handleCd changes the current working directory.
func handleCd(args []byte) *shared.TaskResult {
	dir := string(args)
	if err := os.Chdir(dir); err != nil {
		return errResult(fmt.Sprintf("cd: %v", err))
	}
	return okResult([]byte("ok"))
}

// handleMkdir creates a directory.
func handleMkdir(args []byte) *shared.TaskResult {
	dir := string(args)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return errResult(fmt.Sprintf("mkdir: %v", err))
	}
	return okResult([]byte("ok"))
}

// handleRm removes a file.
func handleRm(args []byte) *shared.TaskResult {
	path := string(args)
	if err := os.Remove(path); err != nil {
		return errResult(fmt.Sprintf("rm: %v", err))
	}
	return okResult([]byte("ok"))
}

// handleMv moves/renames a file.
// Args format: [old_path\x00new_path]
func handleMv(args []byte) *shared.TaskResult {
	parts := strings.SplitN(string(args), "\x00", 2)
	if len(parts) != 2 {
		return errResult("mv: expected old_path\\x00new_path")
	}
	if err := os.Rename(parts[0], parts[1]); err != nil {
		return errResult(fmt.Sprintf("mv: %v", err))
	}
	return okResult([]byte("ok"))
}

// RegisterFileCommands registers all file operation handlers.
func RegisterFileCommands(d *Dispatcher) {
	d.Register(shared.CMD_TYPE_UPLOAD_START, handleUpload)
	d.Register(shared.CMD_TYPE_DOWNLOAD, handleDownload)
	d.Register(shared.CMD_TYPE_LS, handleLs)
	d.Register(shared.CMD_TYPE_PWD, handlePwd)
	d.Register(shared.CMD_TYPE_CD, handleCd)
	d.Register(shared.CMD_TYPE_MKDIR, handleMkdir)
	d.Register(shared.CMD_TYPE_RM, handleRm)
	d.Register(shared.CMD_TYPE_MV, handleMv)
}

// Helper functions
func okResult(data []byte) *shared.TaskResult {
	return &shared.TaskResult{
		CallbackType: shared.CALLBACK_OUTPUT,
		Output:       data,
	}
}

func errResult(msg string) *shared.TaskResult {
	return &shared.TaskResult{
		CallbackType: shared.CALLBACK_ERROR,
		Output:       []byte(msg),
	}
}
