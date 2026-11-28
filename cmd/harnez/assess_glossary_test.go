package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ubunatic.com/harnez/internal/glossary"
)

func TestAssessGlossaryCommand(t *testing.T) {
	// The term count comes from the embedded spec, so adding a term does not need a test edit.
	g, err := glossary.Load()
	if err != nil {
		t.Fatal(err)
	}
	wantTerms := len(g.Terms)
	dir := t.TempDir()
	docsDir := filepath.Join(dir, "docs")
	if err := os.MkdirAll(docsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	docFile := filepath.Join(docsDir, "Guide.md")
	if err := os.WriteFile(docFile, []byte("Avoid saying context used in docs.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Run("text output on directory", func(t *testing.T) {
		var out bytes.Buffer
		cmd := newAssessCmd()
		cmd.SetOut(&out)
		cmd.SetErr(&out)
		cmd.SetArgs([]string{"--glossary", dir})
		if err := cmd.Execute(); err != nil {
			t.Fatalf("Execute() error = %v", err)
		}
		got := out.String()
		if !strings.Contains(got, "Glossary sources: spec/glossary.yaml") {
			t.Errorf("output missing sources line:\n%s", got)
		}
		if !strings.Contains(got, fmt.Sprintf("Active terms (%d):", wantTerms)) {
			t.Errorf("output missing active terms line:\n%s", got)
		}
		if !strings.Contains(got, `docs/Guide.md:1:14: forbidden term "context used"`) {
			t.Errorf("output missing finding line:\n%s", got)
		}
	})

	t.Run("json output on directory", func(t *testing.T) {
		var out bytes.Buffer
		cmd := newAssessCmd()
		cmd.SetOut(&out)
		cmd.SetErr(&out)
		cmd.SetArgs([]string{"--glossary", "--json", dir})
		if err := cmd.Execute(); err != nil {
			t.Fatalf("Execute() error = %v", err)
		}
		var rep AssessGlossaryReport
		if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
			t.Fatalf("json.Unmarshal error = %v\nraw:\n%s", err, out.String())
		}
		if rep.TermCount != wantTerms {
			t.Errorf("TermCount = %d, want %d", rep.TermCount, wantTerms)
		}
		if len(rep.Findings) != 1 || rep.Findings[0].Phrase != "context used" {
			t.Errorf("Findings = %+v, want 1 finding for 'context used'", rep.Findings)
		}
	})
}
