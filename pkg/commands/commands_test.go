package commands

import (
	"os"
	"path/filepath"
	"testing"

	"youmu/shared"
)

func TestShellCommand(t *testing.T) {
	d := NewDispatcher()

	var cmd string
	if os.Getenv("GOOS") == "windows" || filepath.VolumeName("C:") != "" {
		cmd = "echo hello"
	} else {
		cmd = "echo hello"
	}

	task := &shared.Task{
		ID:       1,
		BeaconID: 1,
		CmdType:  shared.CMD_TYPE_SHELL,
		Args:     []byte(cmd),
	}

	result := d.Dispatch(task)
	if result == nil {
		t.Fatal("expected non-nil result")
	}
	if result.CallbackType != shared.CALLBACK_OUTPUT {
		t.Fatalf("expected CALLBACK_OUTPUT, got %d", result.CallbackType)
	}
	if string(result.Output) != "hello" {
		t.Fatalf("expected 'hello', got %q", string(result.Output))
	}
}

func TestExitCommand(t *testing.T) {
	d := NewDispatcher()

	task := &shared.Task{
		ID:       1,
		BeaconID: 1,
		CmdType:  shared.CMD_TYPE_EXIT,
		Args:     []byte{},
	}

	result := d.Dispatch(task)
	if result == nil {
		t.Fatal("expected non-nil result")
	}
	if !IsExitResult(result) {
		t.Fatal("expected exit result")
	}
}

func TestPwdCommand(t *testing.T) {
	d := NewDispatcher()

	task := &shared.Task{
		ID:       1,
		BeaconID: 1,
		CmdType:  shared.CMD_TYPE_PWD,
		Args:     []byte{},
	}

	result := d.Dispatch(task)
	if result == nil {
		t.Fatal("expected non-nil result")
	}
	if result.CallbackType != shared.CALLBACK_OUTPUT {
		t.Fatalf("expected CALLBACK_OUTPUT, got %d", result.CallbackType)
	}
	if len(result.Output) == 0 {
		t.Fatal("expected non-empty output")
	}
}

func TestLsCommand(t *testing.T) {
	d := NewDispatcher()

	task := &shared.Task{
		ID:       1,
		BeaconID: 1,
		CmdType:  shared.CMD_TYPE_LS,
		Args:     []byte("."),
	}

	result := d.Dispatch(task)
	if result == nil {
		t.Fatal("expected non-nil result")
	}
	if result.CallbackType != shared.CALLBACK_OUTPUT {
		t.Fatalf("expected CALLBACK_OUTPUT, got %d", result.CallbackType)
	}
}

func TestUploadDownloadRoundTrip(t *testing.T) {
	d := NewDispatcher()

	// Create a temp file
	tmpDir := t.TempDir()
	srcFile := filepath.Join(tmpDir, "test.txt")
	testData := []byte("hello youmu file test")
	os.WriteFile(srcFile, testData, 0644)

	// Upload to a different location
	dstFile := filepath.Join(tmpDir, "uploaded.txt")
	nameBytes := []byte(dstFile)
	uploadArgs := make([]byte, 4+len(nameBytes)+len(testData))
	uploadArgs[0] = byte(len(nameBytes) >> 24)
	uploadArgs[1] = byte(len(nameBytes) >> 16)
	uploadArgs[2] = byte(len(nameBytes) >> 8)
	uploadArgs[3] = byte(len(nameBytes))
	copy(uploadArgs[4:], nameBytes)
	copy(uploadArgs[4+len(nameBytes):], testData)

	uploadTask := &shared.Task{
		ID:       1,
		BeaconID: 1,
		CmdType:  shared.CMD_TYPE_UPLOAD_START,
		Args:     uploadArgs,
	}

	result := d.Dispatch(uploadTask)
	if result.CallbackType != shared.CALLBACK_OUTPUT {
		t.Fatalf("upload failed: %s", string(result.Output))
	}

	// Verify file exists
	data, err := os.ReadFile(dstFile)
	if err != nil {
		t.Fatalf("uploaded file not found: %v", err)
	}
	if string(data) != string(testData) {
		t.Fatalf("file content mismatch: %q != %q", data, testData)
	}

	// Download
	downloadTask := &shared.Task{
		ID:       2,
		BeaconID: 1,
		CmdType:  shared.CMD_TYPE_DOWNLOAD,
		Args:     []byte(dstFile),
	}

	result = d.Dispatch(downloadTask)
	if result.CallbackType != shared.CALLBACK_FILE {
		t.Fatalf("expected CALLBACK_FILE, got %d", result.CallbackType)
	}
}

func TestMkdirRmCommands(t *testing.T) {
	d := NewDispatcher()
	tmpDir := t.TempDir()
	newDir := filepath.Join(tmpDir, "newdir")

	// mkdir
	task := &shared.Task{
		CmdType: shared.CMD_TYPE_MKDIR,
		Args:    []byte(newDir),
	}
	result := d.Dispatch(task)
	if result.CallbackType != shared.CALLBACK_OUTPUT {
		t.Fatalf("mkdir failed: %s", string(result.Output))
	}

	// Verify directory exists
	info, err := os.Stat(newDir)
	if err != nil || !info.IsDir() {
		t.Fatal("directory not created")
	}

	// rm a file in the dir
	testFile := filepath.Join(newDir, "test.txt")
	os.WriteFile(testFile, []byte("test"), 0644)

	task = &shared.Task{
		CmdType: shared.CMD_TYPE_RM,
		Args:    []byte(testFile),
	}
	result = d.Dispatch(task)
	if result.CallbackType != shared.CALLBACK_OUTPUT {
		t.Fatalf("rm failed: %s", string(result.Output))
	}

	// Verify file deleted
	_, err = os.Stat(testFile)
	if !os.IsNotExist(err) {
		t.Fatal("file should be deleted")
	}
}

func TestUnsupportedCommand(t *testing.T) {
	d := NewDispatcher()

	task := &shared.Task{
		CmdType: 9999,
		Args:    []byte{},
	}

	result := d.Dispatch(task)
	if result.CallbackType != shared.CALLBACK_ERROR {
		t.Fatalf("expected CALLBACK_ERROR, got %d", result.CallbackType)
	}
}
