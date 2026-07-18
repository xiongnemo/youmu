package youmu_test

import (
	"strings"
	"testing"
)

func TestProtocolDocsDocumentRESTTaskPolicy(t *testing.T) {
	tests := []struct {
		name string
		path string
		want []string
	}{
		{
			name: "english",
			path: "docs/en/protocol.md",
			want: []string{
				"REST tasking uses a server-side allowlist",
				"`SessionManager.EnqueueTask` enforces the same server task policy",
				"`server-task-allowlist`",
				"Local SOCKS helper commands are not REST-queueable",
				"`task_policy`",
				"`allowed_task_count`",
				"`reserved_task_count`",
				"`rest_auth_required`",
			},
		},
		{
			name: "chinese",
			path: "docs/zh-CN/protocol.md",
			want: []string{
				"REST 任务下发使用 server 端 allowlist",
				"`SessionManager.EnqueueTask` 会执行同一套 server task policy",
				"`server-task-allowlist`",
				"本地 SOCKS 辅助命令不会通过 REST 排队",
				"`task_policy`",
				"`allowed_task_count`",
				"`reserved_task_count`",
				"`rest_auth_required`",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Given: protocol documentation for one locale.
			content := readText(t, tt.path)

			// When/Then: REST task policy and status metadata are documented.
			for _, want := range tt.want {
				if !strings.Contains(content, want) {
					t.Fatalf("%s missing %q", tt.path, want)
				}
			}
		})
	}
}

func TestTopLevelDocsDocumentServerTaskPolicy(t *testing.T) {
	tests := []struct {
		name string
		path string
		want []string
	}{
		{
			name: "english readme",
			path: "README.md",
			want: []string{
				"`/tasks` allowlisted by `server-task-allowlist`",
			},
		},
		{
			name: "chinese readme",
			path: "README.zh-CN.md",
			want: []string{
				"`/tasks` 受 `server-task-allowlist` allowlist 约束",
			},
		},
		{
			name: "english commands",
			path: "docs/en/commands.md",
			want: []string{
				"The server task policy reserves SOCKS command IDs",
			},
		},
		{
			name: "chinese commands",
			path: "docs/zh-CN/commands.md",
			want: []string{
				"server task policy 会保留 SOCKS 命令 ID",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Given: top-level or command documentation for one locale.
			content := readText(t, tt.path)

			// When/Then: the server task policy boundary is visible outside protocol docs.
			for _, want := range tt.want {
				if !strings.Contains(content, want) {
					t.Fatalf("%s missing %q", tt.path, want)
				}
			}
		})
	}
}

func TestProtocolDocsDocumentRESTGenerationRouteIsNotMounted(t *testing.T) {
	tests := []struct {
		name string
		path string
		want []string
	}{
		{
			name: "english",
			path: "docs/en/protocol.md",
			want: []string{
				"`/api/v1/youmu/generate`",
				"not mounted",
				"must not call payload generation",
			},
		},
		{
			name: "chinese",
			path: "docs/zh-CN/protocol.md",
			want: []string{
				"`/api/v1/youmu/generate`",
				"默认不会挂载",
				"不会调用 payload 生成",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Given: protocol documentation for one locale.
			content := readText(t, tt.path)

			// When/Then: REST payload generation is documented as roadmap-only and unmounted.
			for _, want := range tt.want {
				if !strings.Contains(content, want) {
					t.Fatalf("%s missing %q", tt.path, want)
				}
			}
		})
	}
}
