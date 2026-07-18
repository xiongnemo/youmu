//go:build linux || freebsd || darwin

package syscall

import (
	"fmt"
	"os"
	"runtime"
	gosyscall "syscall"
	"unsafe"
)

type rawIovec struct {
	Base uintptr
	Len  uintptr
}

// Linux/BSD syscall numbers for x86_64
const (
	SYS_MMAP              = 9
	SYS_MUNMAP            = 11
	SYS_MPROTECT          = 10
	SYS_PTRACE            = 101
	SYS_PROCESS_VM_WRITEV = 310
	SYS_PROCESS_VM_READV  = 310
	SYS_CLONE             = 56
	SYS_CLOSE             = 3
)

// Mmap allocates memory via mmap syscall.
func Mmap(addr uintptr, length int, prot, flags int) (uintptr, error) {
	r1, _, errno := gosyscall.Syscall6(
		SYS_MMAP,
		addr,
		uintptr(length),
		uintptr(prot),
		uintptr(flags),
		0, // fd
		0, // offset
	)
	if errno != 0 {
		return 0, fmt.Errorf("mmap: %v", errno)
	}
	return r1, nil
}

// Munmap deallocates memory via munmap syscall.
func Munmap(addr uintptr, length int) error {
	_, _, errno := gosyscall.Syscall(
		SYS_MUNMAP,
		addr,
		uintptr(length),
		0,
	)
	if errno != 0 {
		return fmt.Errorf("munmap: %v", errno)
	}
	return nil
}

// Mprotect changes memory protection via mprotect syscall.
func Mprotect(addr uintptr, length int, prot int) error {
	_, _, errno := gosyscall.Syscall(
		SYS_MPROTECT,
		addr,
		uintptr(length),
		uintptr(prot),
	)
	if errno != 0 {
		return fmt.Errorf("mprotect: %v", errno)
	}
	return nil
}

// ProcessVMWrite writes to another process's memory via process_vm_writev.
// This is an alternative to ptrace for remote memory writes.
func ProcessVMWrite(pid int, remoteAddr uintptr, data []byte) (int, error) {
	localIov := rawIovec{
		Base: uintptr(unsafe.Pointer(unsafe.SliceData(data))),
		Len:  uintptr(len(data)),
	}
	remoteIov := rawIovec{
		Base: remoteAddr,
		Len:  uintptr(len(data)),
	}
	n, _, errno := gosyscall.Syscall6(
		SYS_PROCESS_VM_WRITEV,
		uintptr(pid),
		uintptr(unsafe.Pointer(&localIov)),
		1, // iovcnt
		uintptr(unsafe.Pointer(&remoteIov)),
		1, // riovcnt
		0, // flags
	)
	runtime.KeepAlive(data)
	if errno != 0 {
		return 0, fmt.Errorf("process_vm_writev: %v", errno)
	}
	return int(n), nil
}

// PtraceAttach attaches to a process for debugging/memory manipulation.
func PtraceAttach(pid int) error {
	_, _, errno := gosyscall.Syscall(
		SYS_PTRACE,
		uintptr(gosyscall.PTRACE_ATTACH),
		uintptr(pid),
		0,
	)
	if errno != 0 {
		return fmt.Errorf("ptrace attach: %v", errno)
	}
	return nil
}

// PtraceDetach detaches from a process.
func PtraceDetach(pid int) error {
	_, _, errno := gosyscall.Syscall(
		SYS_PTRACE,
		uintptr(gosyscall.PTRACE_DETACH),
		uintptr(pid),
		0,
	)
	if errno != 0 {
		return fmt.Errorf("ptrace detach: %v", errno)
	}
	return nil
}

// PtraceWrite writes data to a traced process's memory.
func PtraceWrite(pid int, addr uintptr, data []byte) error {
	// Write word-sized chunks
	for i := 0; i < len(data); i += 8 {
		word := uint64(0)
		end := min(i+8, len(data))
		copy((*[8]byte)(unsafe.Pointer(&word))[:], data[i:end])
		_, _, errno := gosyscall.Syscall6(
			SYS_PTRACE,
			uintptr(gosyscall.PTRACE_POKEDATA),
			uintptr(pid),
			addr+uintptr(i),
			uintptr(word),
			0, 0,
		)
		if errno != 0 {
			return fmt.Errorf("ptrace pokedata at 0x%x: %v", addr+uintptr(i), errno)
		}
	}
	return nil
}

// PtraceRead reads data from a traced process's memory.
func PtraceRead(pid int, addr uintptr, data []byte) error {
	for i := 0; i < len(data); i += 8 {
		r1, _, errno := gosyscall.Syscall6(
			SYS_PTRACE,
			uintptr(gosyscall.PTRACE_PEEKDATA),
			uintptr(pid),
			addr+uintptr(i),
			0, 0, 0,
		)
		if errno != 0 {
			return fmt.Errorf("ptrace peekdata at 0x%x: %v", addr+uintptr(i), errno)
		}
		word := (*[8]byte)(unsafe.Pointer(&r1))
		end := min(i+8, len(data))
		copy(data[i:end], word[:end-i])
	}
	return nil
}

// Execveat wraps the selected execveat syscall for low-level platform experiments.
// Available on Linux 3.17+.
func Execveat(dirfd int, pathname string, argv []string, envv []string, flags int) error {
	// Convert strings to null-terminated byte arrays
	pathBytes, err := gosyscall.BytePtrFromString(pathname)
	if err != nil {
		return err
	}
	argvPtrs := make([]*byte, len(argv))
	for i, arg := range argv {
		argvPtrs[i], err = gosyscall.BytePtrFromString(arg)
		if err != nil {
			return err
		}
	}
	envvPtrs := make([]*byte, len(envv))
	for i, env := range envv {
		envvPtrs[i], err = gosyscall.BytePtrFromString(env)
		if err != nil {
			return err
		}
	}
	_, _, errno := gosyscall.Syscall6(
		322, // SYS_EXECVEAT on x86_64
		uintptr(dirfd),
		uintptr(unsafe.Pointer(pathBytes)),
		uintptr(unsafe.Pointer(&argvPtrs[0])),
		uintptr(unsafe.Pointer(&envvPtrs[0])),
		uintptr(flags),
		0,
	)
	if errno != 0 {
		return fmt.Errorf("execveat: %v", errno)
	}
	return nil
}

// MemfdCreate creates an anonymous in-memory file descriptor for experimental helpers.
// Available on Linux 3.17+.
func MemfdCreate(name string, flags int) (int, error) {
	nameBytes, err := gosyscall.BytePtrFromString(name)
	if err != nil {
		return 0, err
	}
	r1, _, errno := gosyscall.Syscall(
		319, // SYS_MEMFD_CREATE on x86_64
		uintptr(unsafe.Pointer(nameBytes)),
		uintptr(flags),
		0,
	)
	if errno != 0 {
		return 0, fmt.Errorf("memfd_create: %v", errno)
	}
	return int(r1), nil
}

// FilelessExec is experimental memfd helper scaffolding, not integrated end-to-end fileless execution.
func FilelessExec(name string, elfData []byte, argv, envv []string) error {
	fd, err := MemfdCreate(name, 0)
	if err != nil {
		return fmt.Errorf("memfd_create: %w", err)
	}
	// Write ELF data to memfd
	_, err = gosyscall.Write(fd, elfData)
	if err != nil {
		gosyscall.Close(fd)
		return fmt.Errorf("write to memfd: %w", err)
	}
	// Execute via /proc/self/fd/N using execveat with AT_EMPTY_PATH
	return Execveat(fd, "", argv, envv, 0x1000 /* AT_EMPTY_PATH */)
}

// Getpid returns the current process ID.
func Getpid() int {
	return os.Getpid()
}
