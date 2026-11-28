package claude

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

// reuseCoveringPatterns are the REUSE.toml path patterns this check accepts as
// covering .harnez/repo.yaml. Any other pattern is treated as not covering it,
// so the check warns conservatively rather than guessing at glob semantics.
var reuseCoveringPatterns = map[string]bool{
	".harnez/repo.yaml": true,
	".harnez/**":        true,
	"**":                true,
}

// CheckReuseCoverage warns when a REUSE project would fail `reuse lint` on the
// harnez-managed .harnez/repo.yaml: the file has no SPDX header and no
// REUSE.toml annotation covers it. It returns nothing for non-REUSE repos.
// The check is advisory: it names the missing annotation and never fails init.
func CheckReuseCoverage(dir string) []string {
	reuseToml := filepath.Join(dir, "REUSE.toml")
	if !fileExists(reuseToml) && !fileExists(filepath.Join(dir, "LICENSES")) {
		return nil
	}
	data, err := os.ReadFile(repoConfigPath(dir))
	if err != nil || hasSPDXHeader(data) {
		return nil
	}
	if reuseAnnotationCovers(reuseToml) {
		return nil
	}
	license := reuseLicensePlaceholder(dir)
	return []string{
		"reuse: .harnez/repo.yaml has no SPDX header and no REUSE.toml annotation covers it; `reuse lint` will fail.",
		"Add this block to REUSE.toml (replace the copyright holder with your own):",
		"",
		"[[annotations]]",
		`path = ".harnez/**"`,
		`precedence = "aggregate"`,
		`SPDX-FileCopyrightText = "<COPYRIGHT HOLDER>"`,
		fmt.Sprintf("SPDX-License-Identifier = %q", license),
	}
}

// hasSPDXHeader reports whether the first lines of a file carry an SPDX tag.
func hasSPDXHeader(data []byte) bool {
	lines := strings.SplitN(string(data), "\n", 16)
	if len(lines) > 15 {
		lines = lines[:15]
	}
	for _, line := range lines {
		if strings.Contains(line, "SPDX-License-Identifier:") || strings.Contains(line, "SPDX-FileCopyrightText:") {
			return true
		}
	}
	return false
}

// reuseAnnotationCovers reports whether a REUSE.toml annotation path is one of
// reuseCoveringPatterns. A missing or unparsable file covers nothing.
func reuseAnnotationCovers(path string) bool {
	var doc struct {
		Annotations []struct {
			Path any `toml:"path"`
		} `toml:"annotations"`
	}
	if _, err := toml.DecodeFile(path, &doc); err != nil {
		return false
	}
	for _, a := range doc.Annotations {
		switch p := a.Path.(type) {
		case string:
			if reuseCoveringPatterns[p] {
				return true
			}
		case []any:
			for _, item := range p {
				if s, ok := item.(string); ok && reuseCoveringPatterns[s] {
					return true
				}
			}
		}
	}
	return false
}

// reuseLicensePlaceholder names the repo's first LICENSES/ entry (MIT.txt -> MIT)
// so the pasted block uses the repo's own license, or a visible placeholder.
func reuseLicensePlaceholder(dir string) string {
	entries, err := os.ReadDir(filepath.Join(dir, "LICENSES"))
	if err == nil {
		for _, e := range entries {
			if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
				continue
			}
			return strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
		}
	}
	return "<SPDX-LICENSE-ID>"
}
