package claude

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestDistillAdaptersTargets(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	cfg := &Config{DistillAutopipe: DistillAutopipe{
		OpenCodePluginTarget: "~/.config/opencode/plugins/harnez-distill.ts",
	}}

	adapters := distillAdapters(cfg)
	if len(adapters) != 1 {
		t.Fatalf("distillAdapters() returned %d adapters, want 1", len(adapters))
	}

	wantOpenCode := filepath.Join(home, ".config", "opencode", "plugins", "harnez-distill.ts")
	if adapters[0].path != wantOpenCode {
		t.Fatalf("OpenCode adapter path = %q, want %q", adapters[0].path, wantOpenCode)
	}
}

func TestDistillAdaptersCanBeDisabled(t *testing.T) {
	cfg := &Config{}
	if got := distillAdapters(cfg); len(got) != 0 {
		t.Fatalf("distillAdapters(empty config) returned %#v, want none", got)
	}
}

func TestOpenCodeDistillAdapterContent(t *testing.T) {
	required := []string{
		`import { spawnSync } from "node:child_process";`,
		`import { appendFileSync } from "node:fs";`,
		`import type { Plugin } from "@opencode-ai/plugin";`,
		`HARNEZ_DISTILL_AUTOPIPE`,
		`HARNEZ_DISTILL_CANARY_LOG`,
		`spawnSync("harnez", ["distill", "hook"]`,
		`recordCanaryRewrite(agent, command, updated);`,
		`tool_name: "Bash"`,
		`"tool.execute.before"`,
		`input.tool !== "bash"`,
		`output.args.command = rewriteWithHarnez("opencode", output.args.command);`,
	}
	for _, needle := range required {
		if !strings.Contains(openCodeDistillAdapter, needle) {
			t.Errorf("OpenCode adapter missing %q\n%s", needle, openCodeDistillAdapter)
		}
	}
	for _, forbidden := range []string{"RewriteBashCommand", "go test", "cargo test", "AGY", "Codex"} {
		if strings.Contains(openCodeDistillAdapter, forbidden) {
			t.Errorf("OpenCode adapter should not duplicate policy or mention unsupported hooks; found %q", forbidden)
		}
	}
}
