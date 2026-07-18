//go:build windows

package syscall

import (
	"fmt"
	"unsafe"
)

// indirectSyscall is implemented in resolve_amd64.s
func indirectSyscall(trap uintptr, args ...uintptr) uintptr

// indirectSyscallSSN is implemented in resolve_amd64.s
func indirectSyscallSSN(ssn uint16, args ...uintptr) uintptr

// Global resolver instance (initialized once)
var resolver *ChainSSNResolver

// initResolver initializes the SSN resolver if not already done.
func initResolver() error {
	if resolver != nil {
		return nil
	}
	var err error
	resolver, err = NewChainSSNResolver()
	return err
}

// NtAllocateVirtualMemory allocates virtual memory in a target process.
func NtAllocateVirtualMemory(processHandle uintptr, baseAddress *uintptr, zeroBits uintptr, regionSize *uintptr, allocationType, protect uint32) (uintptr, error) {
	if err := initResolver(); err != nil {
		return 0, err
	}
	ssn, err := resolver.ResolveSSN("NtAllocateVirtualMemory")
	if err != nil {
		return 0, err
	}
	ret := indirectSyscallSSN(ssn,
		processHandle,
		uintptr(unsafe.Pointer(baseAddress)),
		zeroBits,
		uintptr(unsafe.Pointer(regionSize)),
		uintptr(allocationType),
		uintptr(protect),
	)
	if ret != 0 {
		return ret, fmt.Errorf("NtAllocateVirtualMemory failed: 0x%x", ret)
	}
	return ret, nil
}

// NtProtectVirtualMemory changes the protection on a region of memory.
func NtProtectVirtualMemory(processHandle uintptr, baseAddress *uintptr, regionSize *uintptr, newProtect uint32, oldProtect *uint32) (uintptr, error) {
	if err := initResolver(); err != nil {
		return 0, err
	}
	ssn, err := resolver.ResolveSSN("NtProtectVirtualMemory")
	if err != nil {
		return 0, err
	}
	ret := indirectSyscallSSN(ssn,
		processHandle,
		uintptr(unsafe.Pointer(baseAddress)),
		uintptr(unsafe.Pointer(regionSize)),
		uintptr(newProtect),
		uintptr(unsafe.Pointer(oldProtect)),
	)
	if ret != 0 {
		return ret, fmt.Errorf("NtProtectVirtualMemory failed: 0x%x", ret)
	}
	return ret, nil
}

// NtWriteVirtualMemory writes data to a target process's memory.
func NtWriteVirtualMemory(processHandle uintptr, baseAddress uintptr, buffer unsafe.Pointer, size uintptr, written *uintptr) (uintptr, error) {
	if err := initResolver(); err != nil {
		return 0, err
	}
	ssn, err := resolver.ResolveSSN("NtWriteVirtualMemory")
	if err != nil {
		return 0, err
	}
	ret := indirectSyscallSSN(ssn,
		processHandle,
		baseAddress,
		uintptr(buffer),
		size,
		uintptr(unsafe.Pointer(written)),
	)
	if ret != 0 {
		return ret, fmt.Errorf("NtWriteVirtualMemory failed: 0x%x", ret)
	}
	return ret, nil
}

// NtReadVirtualMemory reads data from a target process's memory.
func NtReadVirtualMemory(processHandle uintptr, baseAddress uintptr, buffer unsafe.Pointer, size uintptr, read *uintptr) (uintptr, error) {
	if err := initResolver(); err != nil {
		return 0, err
	}
	ssn, err := resolver.ResolveSSN("NtReadVirtualMemory")
	if err != nil {
		return 0, err
	}
	ret := indirectSyscallSSN(ssn,
		processHandle,
		baseAddress,
		uintptr(buffer),
		size,
		uintptr(unsafe.Pointer(read)),
	)
	if ret != 0 {
		return ret, fmt.Errorf("NtReadVirtualMemory failed: 0x%x", ret)
	}
	return ret, nil
}

// NtFreeVirtualMemory releases virtual memory in a target process.
func NtFreeVirtualMemory(processHandle uintptr, baseAddress *uintptr, regionSize *uintptr, freeType uint32) (uintptr, error) {
	if err := initResolver(); err != nil {
		return 0, err
	}
	ssn, err := resolver.ResolveSSN("NtFreeVirtualMemory")
	if err != nil {
		return 0, err
	}
	ret := indirectSyscallSSN(ssn,
		processHandle,
		uintptr(unsafe.Pointer(baseAddress)),
		uintptr(unsafe.Pointer(regionSize)),
		uintptr(freeType),
	)
	if ret != 0 {
		return ret, fmt.Errorf("NtFreeVirtualMemory failed: 0x%x", ret)
	}
	return ret, nil
}

// NtOpenProcess opens a handle to an existing process.
func NtOpenProcess(handle *uintptr, desiredAccess uint32, objectAttributes, clientId uintptr) (uintptr, error) {
	if err := initResolver(); err != nil {
		return 0, err
	}
	ssn, err := resolver.ResolveSSN("NtOpenProcess")
	if err != nil {
		return 0, err
	}
	ret := indirectSyscallSSN(ssn,
		uintptr(unsafe.Pointer(handle)),
		uintptr(desiredAccess),
		objectAttributes,
		clientId,
	)
	if ret != 0 {
		return ret, fmt.Errorf("NtOpenProcess failed: 0x%x", ret)
	}
	return ret, nil
}

// NtCreateThreadEx creates a new thread in a target process.
func NtCreateThreadEx(handle *uintptr, desiredAccess uint32, objectAttributes, processHandle, startRoutine, argument uintptr, createSuspended bool) (uintptr, error) {
	if err := initResolver(); err != nil {
		return 0, err
	}
	ssn, err := resolver.ResolveSSN("NtCreateThreadEx")
	if err != nil {
		return 0, err
	}
	suspended := uintptr(0)
	if createSuspended {
		suspended = 1
	}
	ret := indirectSyscallSSN(ssn,
		uintptr(unsafe.Pointer(handle)),
		uintptr(desiredAccess),
		objectAttributes,
		processHandle,
		startRoutine,
		argument,
		suspended,
	)
	if ret != 0 {
		return ret, fmt.Errorf("NtCreateThreadEx failed: 0x%x", ret)
	}
	return ret, nil
}

// NtClose closes a handle.
func NtClose(handle uintptr) (uintptr, error) {
	if err := initResolver(); err != nil {
		return 0, err
	}
	ssn, err := resolver.ResolveSSN("NtClose")
	if err != nil {
		return 0, err
	}
	ret := indirectSyscallSSN(ssn, handle)
	if ret != 0 {
		return ret, fmt.Errorf("NtClose failed: 0x%x", ret)
	}
	return ret, nil
}

// NtResumeThread resumes a suspended thread.
func NtResumeThread(handle uintptr, previousCount *uintptr) (uintptr, error) {
	if err := initResolver(); err != nil {
		return 0, err
	}
	ssn, err := resolver.ResolveSSN("NtResumeThread")
	if err != nil {
		return 0, err
	}
	ret := indirectSyscallSSN(ssn,
		handle,
		uintptr(unsafe.Pointer(previousCount)),
	)
	if ret != 0 {
		return ret, fmt.Errorf("NtResumeThread failed: 0x%x", ret)
	}
	return ret, nil
}

// NtSuspendThread suspends a thread.
func NtSuspendThread(handle uintptr, previousCount *uintptr) (uintptr, error) {
	if err := initResolver(); err != nil {
		return 0, err
	}
	ssn, err := resolver.ResolveSSN("NtSuspendThread")
	if err != nil {
		return 0, err
	}
	ret := indirectSyscallSSN(ssn,
		handle,
		uintptr(unsafe.Pointer(previousCount)),
	)
	if ret != 0 {
		return ret, fmt.Errorf("NtSuspendThread failed: 0x%x", ret)
	}
	return ret, nil
}
