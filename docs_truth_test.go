package youmu_test

import (
	"os"
	"strings"
	"testing"

	"youmu/pkg/youmu"
)

func TestDocsDefaultServerURLMatchesBuildConfig(t *testing.T) {
	// Given: build docs describe the default local server URL.
	paths := []string{"docs/en/building.md", "docs/zh-CN/building.md"}

	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			content := readText(t, path)

			// When: the documented defaults are compared to BuildCfg.
			if !strings.Contains(content, youmu.BuildCfg.ServerURL) {
				t.Fatalf("expected %s to contain default URL %q", path, youmu.BuildCfg.ServerURL)
			}

			// Then: the previous HTTPS local default is not documented as the default.
			if strings.Contains(content, "`https://127.0.0.1:8443`") {
				t.Fatalf("%s still documents HTTPS localhost as the default URL", path)
			}
		})
	}
}

func TestDocsUseValidLdflagsTargets(t *testing.T) {
	// Given: docs and scripts show build-time config injection examples.
	paths := []string{
		"README.md",
		"README.zh-CN.md",
		"NEXT.md",
		"docs/en/building.md",
		"docs/zh-CN/building.md",
		"build.sh",
		"pkg/server/generate.go",
	}

	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			content := readText(t, path)

			// When: the documented -X targets are inspected.
			invalidTargets := []string{
				"BuildCfg.ServerURL",
				"BuildCfg.RSAPublicKey",
				"BuildCfg.SleepMs",
				"BuildCfg.Jitter",
				"BuildCfg.UserAgent",
				"BuildCfg.GetURI",
				"BuildCfg.SubmitURI",
				"BuildCfg.KillDate",
			}
			for _, target := range invalidTargets {
				if strings.Contains(content, target) {
					t.Fatalf("%s still references invalid ldflags target %s", path, target)
				}
			}

			// Then: files that show a server URL override use the valid package-level target.
			if strings.Contains(content, "-X youmu/pkg/youmu.") && strings.Contains(content, "ServerURL") && !strings.Contains(content, "BuildServerURL") {
				t.Fatalf("%s references a server URL ldflags override without BuildServerURL", path)
			}
		})
	}
}

func TestReadmesDoNotClaimAllAdvancedComponentsImplemented(t *testing.T) {
	// Given: overview prose is more visible than the detailed status table.
	claims := map[string][]string{
		"README.md": {
			"Every component",
			"injection, evasion — is implemented",
		},
		"README.zh-CN.md": {
			"每个组件",
			"注入、规避）都是自己实现",
		},
	}

	for path, staleClaims := range claims {
		content := readText(t, path)

		// When: the overview is inspected.
		for _, staleClaim := range staleClaims {
			if strings.Contains(content, staleClaim) {
				t.Fatalf("%s still overclaims advanced implementation with %q", path, staleClaim)
			}
		}

		// Then: the overview explicitly qualifies advanced modules.
		if !strings.Contains(content, "partial or experimental") && !strings.Contains(content, "部分实现或实验状态") {
			t.Fatalf("%s should qualify advanced modules as partial or experimental", path)
		}
	}
}

func TestPlanningDocsDoNotClaimPhaseElevenComplete_whenPlanStillHasOpenItems(t *testing.T) {
	// Given: PLAN.md is the source of truth for phase completion.
	plan := readText(t, "PLAN.md")
	next := readText(t, "NEXT.md")
	phaseEleven := sectionAfter(plan, "## Phase 11:")

	// When: Phase 11 still contains unchecked work.
	if !strings.Contains(phaseEleven, "- [ ]") {
		t.Skip("Phase 11 no longer has unchecked items")
	}

	// Then: NEXT.md must not claim all Phase 0-11 work is complete or pin a stale test count.
	for _, staleClaim := range []string{"Phase 0-11 全部完成", "42 个测试全绿", "42 tests"} {
		if strings.Contains(next, staleClaim) {
			t.Fatalf("NEXT.md still contains stale claim %q", staleClaim)
		}
	}
}

func TestReadmesMarkAdvancedCapabilitiesAsPlannedOrExperimental(t *testing.T) {
	// Given: README feature tables are high-level user-facing status claims.
	paths := []string{"README.md", "README.zh-CN.md"}
	shippedClaims := []string{
		"| **Fileless** | PE/ELF reflective loader + XOR sleep mask |",
		"| **BOF** | COFF parser + dynamic Win32 API resolution |",
		"| **Staged** | AES-CBC encrypted stage + HTTP delivery |",
		"| **Generation** | Cross-compilation + garble obfuscation + ldflags config injection |",
		"| **内存马** | PE/ELF 反射加载器 + XOR Sleep Mask |",
		"| **BOF** | COFF 解析器 + Win32 API 动态解析 |",
		"| **Staged** | AES-CBC 加密 stage + HTTP 分发 |",
		"| **生成** | 交叉编译 + garble 混淆 + ldflags 配置注入 |",
	}

	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			content := readText(t, path)

			// When: advanced capability rows are inspected.
			for _, claim := range shippedClaims {
				if strings.Contains(content, claim) {
					t.Fatalf("%s presents advanced capability as fully shipped: %s", path, claim)
				}
			}

			// Then: the README includes an explicit status qualifier for partial/experimental work.
			if !strings.Contains(content, "Experimental") && !strings.Contains(content, "实验") {
				t.Fatalf("%s should explicitly qualify partial advanced capabilities", path)
			}
		})
	}
}

func TestPlatformsDoesNotMarkRoadmapCapabilitiesAsImplemented(t *testing.T) {
	// Given: PLATFORMS.md is the visible compatibility source of truth.
	content := readText(t, "PLATFORMS.md")

	// When: roadmap or unsupported Phase 7-11 capability rows are inspected.
	staleRows := []string{
		"| Reflective PE Loader | ✅ | — | — | — | PE 格式，Windows only |",
		"| Reflective ELF Loader | — | ✅ | ✅ | — | ELF 格式 |",
		"| Sleep Mask (XOR) | ✅ | ✅ | ✅ | ✅ | 跨平台实现 |",
		"| Stager (C) | ✅ | ✅ | ✅ | — | 跨平台 |",
		"| fodhelper bypass | ✅ | — | — | — | Registry hijack |",
		"| COFF x64 加载 | ✅ | ✅ | ✅ | — | 纯 Go COFF parser |",
		"| REST API | 低 | 所有平台 | Phase 11 |",
	}
	for _, row := range staleRows {
		if strings.Contains(content, row) {
			t.Fatalf("PLATFORMS.md still presents roadmap capability as implemented: %s", row)
		}
	}

	// Then: the matrix states the difference between implemented support and roadmap feasibility.
	if !strings.Contains(content, "已实现") || !strings.Contains(content, "路线图") {
		t.Fatal("PLATFORMS.md should distinguish implemented support from roadmap feasibility")
	}
}

func TestAdvancedDocsMarkUnsafeOrIncompleteCapabilitiesAsRoadmap(t *testing.T) {
	// Given: advanced docs describe modules that are partial, stubbed, or roadmap-only.
	paths := []string{
		"docs/en/fileless.md",
		"docs/zh-CN/fileless.md",
		"docs/en/evasion.md",
		"docs/zh-CN/evasion.md",
		"docs/en/bof.md",
		"docs/zh-CN/bof.md",
		"docs/en/syscall.md",
		"docs/zh-CN/syscall.md",
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			content := readText(t, path)

			// When: the document status banner is inspected.
			if !strings.Contains(content, "实现状态") && !strings.Contains(content, "Implementation status") {
				t.Fatalf("%s should include an implementation status banner", path)
			}
		})
	}

	staleClaims := map[string][]string{
		"docs/en/fileless.md": {
			"→ CreateThread → 反射加载器执行",
			"| PE 反射加载 | ✅ | ❌ | ❌ |",
			"| Sleep Mask (XOR) | ✅ | ✅ | ✅ |",
		},
		"docs/zh-CN/fileless.md": {
			"| PE 反射加载 | ✅ | ❌ | ❌ |",
			"| Sleep Mask (XOR) | ✅ | ✅ | ✅ |",
		},
		"docs/en/evasion.md": {
			"Youmu 实现了多层规避技术",
			"绕过 EDR 的 userland hook",
		},
		"docs/zh-CN/evasion.md": {
			"Youmu 实现了多层规避技术",
			"间接 syscall | 绕过 EDR userland hook",
		},
		"docs/en/bof.md": {
			"可以在 beacon 进程内执行",
			"9. 调用 entry point",
			"| COFF 解析 | ✅ | ✅ | ✅ |",
		},
		"docs/zh-CN/bof.md": {
			"可以在 beacon 进程内执行",
			"8. 调用 entry point",
			"| COFF 解析 | ✅ | ✅ | ✅ |",
		},
		"docs/en/syscall.md": {
			"绕过 EDR 的 userland hook",
		},
		"docs/zh-CN/syscall.md": {
			"绕过 EDR 的 userland hook",
		},
	}
	for path, claims := range staleClaims {
		content := readText(t, path)
		for _, claim := range claims {
			if strings.Contains(content, claim) {
				t.Fatalf("%s still contains stale advanced-capability claim %q", path, claim)
			}
		}
	}
}

func readText(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

func sectionAfter(content, heading string) string {
	_, section, ok := strings.Cut(content, heading)
	if !ok {
		return ""
	}
	section, _, _ = strings.Cut(section, "\n## ")
	return section
}
