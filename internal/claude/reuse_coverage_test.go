package claude

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeReuseFixture(t *testing.T, reuseToml, repoYAML string) string {
	t.Helper()
	dir := t.TempDir()
	if reuseToml != "" {
		if err := os.WriteFile(filepath.Join(dir, "REUSE.toml"), []byte(reuseToml), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(dir, ".harnez"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".harnez", "repo.yaml"), []byte(repoYAML), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

const headerlessRepoYAML = "version: 1\nissues:\n    tracker: harnez\n"

func TestCheckReuseCoverageWarnsWithoutAnnotation(t *testing.T) {
	dir := writeReuseFixture(t, "version = 1\n\n[[annotations]]\npath = \"*.md\"\nSPDX-License-Identifier = \"MIT\"\n", headerlessRepoYAML)
	got := CheckReuseCoverage(dir)
	if len(got) == 0 {
		t.Fatal("want a warning for an uncovered .harnez/repo.yaml in a REUSE repo")
	}
	joined := strings.Join(got, "\n")
	if !strings.Contains(joined, `path = ".harnez/**"`) {
		t.Errorf("warning should paste the .harnez/** block, got:\n%s", joined)
	}
}

func TestCheckReuseCoverageWarnsOnUnknownGlob(t *testing.T) {
	dir := writeReuseFixture(t, "[[annotations]]\npath = \"**/*.yaml\"\nSPDX-License-Identifier = \"MIT\"\n", headerlessRepoYAML)
	if len(CheckReuseCoverage(dir)) == 0 {
		t.Fatal("an unrecognised glob must count as not covering the file")
	}
}

func TestCheckReuseCoverageSilentForCatchAll(t *testing.T) {
	for _, path := range []string{`"**"`, `".harnez/**"`, `".harnez/repo.yaml"`, `["*.md", "**"]`} {
		dir := writeReuseFixture(t, "[[annotations]]\npath = "+path+"\nSPDX-License-Identifier = \"MIT\"\n", headerlessRepoYAML)
		if got := CheckReuseCoverage(dir); got != nil {
			t.Errorf("path %s covers repo.yaml; want silence, got %v", path, got)
		}
	}
}

func TestCheckReuseCoverageSilentWithHeader(t *testing.T) {
	header := "# SPDX-FileCopyrightText: 2026 Example\n# SPDX-License-Identifier: MIT\n"
	dir := writeReuseFixture(t, "", header+headerlessRepoYAML)
	if got := CheckReuseCoverage(dir); got != nil {
		t.Errorf("repo.yaml with an SPDX header should be silent, got %v", got)
	}
}

func TestCheckReuseCoverageSilentForNonREUSERepo(t *testing.T) {
	dir := writeReuseFixture(t, "", headerlessRepoYAML)
	if got := CheckReuseCoverage(dir); got != nil {
		t.Errorf("non-REUSE repo should be silent, got %v", got)
	}
}

func TestCheckReuseCoverageUsesLicensesDirPlaceholder(t *testing.T) {
	dir := writeReuseFixture(t, "", headerlessRepoYAML)
	if err := os.MkdirAll(filepath.Join(dir, "LICENSES"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "LICENSES", "Apache-2.0.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := strings.Join(CheckReuseCoverage(dir), "\n")
	if !strings.Contains(got, `SPDX-License-Identifier = "Apache-2.0"`) {
		t.Errorf("placeholder should come from LICENSES/, got:\n%s", got)
	}
}
