package youmu_test

import (
	"strings"
	"testing"
)

func TestReadmesQualifyAdvancedArchitectureModules(t *testing.T) {
	// Given: README diagrams and project trees are high-visibility status claims.
	staleClaims := map[string][]string{
		"README.md": {
			"│  │  │ Session  │  │  Task    │  │  REST    │  │ Stager │ │ │",
			"│  │ Transport│  │ Command  │  │ Evasion  │  │ Sleep Mask │  │",
			"│  │ Crypto   │  │ Protocol │  │ Syscall  │  │ Reflective │  │",
			"│   ├── reflector/           # PE/ELF reflective loader",
			"│   ├── sleepmask/           # Sleep mask",
			"│   └── bof/                 # BOF loader",
		},
		"README.zh-CN.md": {
			"│  │  │ Session  │  │  Task    │  │  REST    │  │ Stager │ │ │",
			"│  │ Transport│  │ Command  │  │ Evasion  │  │ Sleep Mask │  │",
			"│  │ Crypto   │  │ Protocol │  │ Syscall  │  │ Reflective │  │",
			"│   ├── reflector/           # PE/ELF 反射加载器",
			"│   ├── sleepmask/           # Sleep Mask",
			"│   └── bof/                 # BOF 加载器",
		},
	}

	for path, claims := range staleClaims {
		content := readText(t, path)

		// When: advanced modules are shown in overview diagrams or package trees.
		for _, claim := range claims {
			if strings.Contains(content, claim) {
				t.Fatalf("%s still shows advanced module without status qualifier: %q", path, claim)
			}
		}

		// Then: the README includes an explicit qualifier near advanced architecture status.
		if !strings.Contains(content, "partial/experimental") && !strings.Contains(content, "部分/实验") {
			t.Fatalf("%s should qualify advanced architecture modules as partial or experimental", path)
		}
	}
}

func TestArchitectureDocsDoNotClaimAdvancedEvasionAsCurrent(t *testing.T) {
	// Given: architecture docs summarize what the implant is currently responsible for.
	staleClaims := map[string][]string{
		"docs/en/architecture.md": {
			"Evading security detection",
			"Indirect syscalls bypass userland hooks",
			"invisible to EDR",
		},
		"docs/zh-CN/architecture.md": {
			"绕过安全检测",
			"间接 syscall 绕过 userland hook",
			"对 EDR 不可见",
		},
	}

	for path, claims := range staleClaims {
		content := readText(t, path)

		// When: advanced evasion or syscall design text is inspected.
		for _, claim := range claims {
			if strings.Contains(content, claim) {
				t.Fatalf("%s still states advanced evasion as current behavior: %q", path, claim)
			}
		}
	}
}

func TestReadmesQualifyPartialTransports(t *testing.T) {
	// Given: README feature tables and diagrams are high-visibility transport claims.
	staleClaims := map[string][]string{
		"README.md": {
			"| **Comms** | HTTP/HTTPS + DNS + TCP peer-to-peer + SOCKS4/5 proxy |",
			"HTTP/HTTPS/DNS/TCP",
		},
		"README.zh-CN.md": {
			"| **通信** | HTTP/HTTPS + DNS + TCP peer-to-peer + SOCKS4/5 代理 |",
			"HTTP/HTTPS/DNS/TCP",
		},
	}

	for path, claims := range staleClaims {
		content := readText(t, path)

		// When: transport status is inspected.
		for _, claim := range claims {
			if strings.Contains(content, claim) {
				t.Fatalf("%s still presents partial transports as fully shipped: %q", path, claim)
			}
		}
	}
}

func TestPlatformsDoesNotOverclaimProcessListingSupport(t *testing.T) {
	// Given: process listing support is Linux/procfs-only in the current command code.
	content := readText(t, "PLATFORMS.md")

	// When: the platform support matrix is inspected.
	staleRow := "| 进程列表 | 已实现 | 已实现 | 已实现 | 部分 | FreeBSD 覆盖较少 |"
	if strings.Contains(content, staleRow) {
		t.Fatalf("PLATFORMS.md still overclaims process listing support: %s", staleRow)
	}
}

func TestDeveloperDocsDoNotOverclaimAdvancedPackages(t *testing.T) {
	// Given: package comments are developer-facing documentation.
	staleClaims := map[string][]string{
		"pkg/bof/bof.go": {
			"BOFs are compiled C programs that run within the beacon process",
			"and can call Win32 APIs and beacon internal APIs.",
			"Windows: Full support",
			"COFFLoader loads and executes COFF (BOF) files.",
			"On Windows, uses GetProcAddress. On Linux/macOS, uses dlsym.",
			"resolveSymbolUnix resolves a symbol on Linux/macOS using dlsym.",
			"Execute executes the loaded BOF.",
			"Call the entry function",
		},
		"pkg/sleepmask/mask.go": {
			"provides memory encryption during sleep to evade memory scanners",
			"beacon's code/data sections are encrypted with XOR",
			"they are decrypted before execution",
			"simple but effective obfuscation",
		},
		"pkg/youmu/dns.go": {
			"DNSChannel implements a DNS-based C2 channel.",
			"Used for beaconing in restricted environments where HTTP is blocked.",
			"NewDNSChannel creates a new DNS C2 channel.",
		},
		"pkg/youmu/pipe.go": {
			"TCPBeacon implements a TCP-based peer-to-peer beacon.",
			"Used for lateral movement and controlling hosts that can't reach the internet.",
			"NewTCPBeacon creates a new TCP beacon.",
			"handleFrame processes an incoming frame.",
		},
		"pkg/commands/socks.go": {
			"Traffic is tunneled through the beacon to the target.",
		},
		"pkg/syscall/syscall.go": {
			"direct syscall wrappers for process injection",
		},
		"pkg/syscall/syscall_linux.go": {
			"Execveat executes a program from a file descriptor (for memfd_create fileless execution).",
			"MemfdCreate creates an anonymous file in memory (fileless execution).",
			"FilelessExec writes an ELF binary to a memfd and executes it.",
			"This is the Linux equivalent of in-memory execution without touching disk.",
		},
	}

	for path, claims := range staleClaims {
		content := readText(t, path)

		// When: package comments are inspected for shipped-capability wording.
		for _, claim := range claims {
			if strings.Contains(content, claim) {
				t.Fatalf("%s still overclaims advanced package status: %q", path, claim)
			}
		}
	}
}
