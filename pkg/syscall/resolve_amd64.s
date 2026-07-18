//go:build windows && amd64

#include "textflag.h"

// func indirectSyscall(trap uintptr, args ...uintptr) uintptr
// Performs an indirect syscall by jumping to the syscall gadget in ntdll.
// trap = address of the syscall;ret gadget in ntdll.dll
// args = syscall arguments (up to 6)
TEXT ·indirectSyscall(SB), NOSPLIT, $0-48
    MOVQ trap+0(FP), R11      // R11 = address of syscall;ret gadget
    MOVQ a1+8(FP), CX         // RCX = arg1
    MOVQ a2+16(FP), DX        // RDX = arg2
    MOVQ a3+24(FP), R8        // R8  = arg3
    MOVQ a4+32(FP), R9        // R9  = arg4
    MOVQ a5+40(FP), R10       // R10 = arg5 (moved before syscall)
    JMP  R11                  // Jump to ntdll gadget (mov r10, rcx; mov eax, SSN; syscall; ret)

// func indirectSyscallSSN(ssn uint16, args ...uintptr) uintptr
// Alternative: pass SSN directly and use a known syscall gadget.
// ssn = syscall service number
TEXT ·indirectSyscallSSN(SB), NOSPLIT, $0-56
    MOVW ssn+0(FP), AX        // AX = SSN
    MOVQ a1+8(FP), CX         // RCX = arg1
    MOVQ a2+16(FP), DX        // RDX = arg2
    MOVQ a3+24(FP), R8        // R8  = arg3
    MOVQ a4+32(FP), R9        // R9  = arg4
    MOVQ a5+40(FP), R10       // R10 = arg5
    MOVQ a6+48(FP), R11       // R11 = arg6
    SYSCALL
    RET

// func findSyscallGadget() uintptr
// Finds a syscall;ret gadget (0f 05 c3) in ntdll.dll.
// Returns the address of the gadget.
TEXT ·findSyscallGadget(SB), NOSPLIT, $0-8
    // This is a placeholder - in production, scan ntdll for 0f 05 c3
    // For now, return 0 (caller should handle this)
    MOVQ $0, ret+0(FP)
    RET
