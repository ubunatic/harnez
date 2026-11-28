package claude

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"ubunatic.com/harnez"
	"ubunatic.com/harnez/internal/fsutil"
	"ubunatic.com/harnez/internal/gitstatus"
	"ubunatic.com/harnez/internal/jsonc"
	"ubunatic.com/harnez/internal/markdown"
)

var markdownRelativeLinkRE = regexp.MustCompile(`\[[^]]*\]\(([^)#]+)(?:#[^)]*)?\)`)
var unavailableProjectDocRE = regexp.MustCompile(`docs/(?:studies|feedback)/[^\s` + "`" + `)]+\.md`)
var projectDestinationRE = regexp.MustCompile(`docs/(?:studies|feedback)/`)

func markdownOutsideFences(data []byte) string {
	var b strings.Builder
	inFence := false
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inFence = !inFence
			continue
		}
		if !inFence {
			b.WriteString(line)
			b.WriteByte('\n')
		}
	}
	return b.String()
}

const summarySection = "Project Summary"

const quota1SectionName = "Quota-1 Guardrails"

const summaryPrompt = `Summarize this project for a coding agent in plain markdown.
Cover: what it does, the main components and their roles, key conventions, and anything
important to know before making changes.
Start your response with the first line of content. No preamble, no trailing commentary.`

const reviewPrompt = `Review the following project summary for an AI coding agent (AGENTS.md).
Produce a refined version that is:
- Precise and actionable — an agent can act on it directly
- Grounded in the code — no assumptions beyond what is shown
- Concise — no redundancy, no padding
- Well-structured — key conventions and entry points front and centre

Start your response with the first line of the summary. No preamble, no analysis, no trailing commentary.
Do not include HTML comment markers (<!-- ... -->) in your output.`

// sanitizeContent strips artifacts that LLMs sometimes inject.
func sanitizeContent(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```") {
		if nl := strings.Index(s, "\n"); nl > 0 {
			if end := strings.LastIndex(s, "\n```"); end > nl {
				s = strings.TrimSpace(s[nl+1 : end])
			}
		}
	}
	lines := strings.Split(s, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "<!-- harnez:") || strings.HasPrefix(trimmed, "<!-- claudeconfig:") {
			continue
		}
		out = append(out, line)
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

// stripMetaCommentary removes meta-commentary separated from the actual content by a "---" rule.
func stripMetaCommentary(s string) string {
	const sep = "\n---\n"
	idx := strings.LastIndex(s, sep)
	if idx < 0 {
		return s
	}
	before := strings.TrimSpace(s[:idx])
	after := strings.TrimSpace(s[idx+len(sep):])
	bl := strings.Count(before, "\n") + 1
	al := strings.Count(after, "\n") + 1
	switch {
	case al >= 4 && bl < 4:
		return after
	case bl >= 4 && al < 4:
		return before
	}
	return s
}

type claudeJSONResult struct {
	Result       string  `json:"result"`
	TotalCostUSD float64 `json:"total_cost_usd"`
	Usage        struct {
		InputTokens              int `json:"input_tokens"`
		OutputTokens             int `json:"output_tokens"`
		CacheReadInputTokens     int `json:"cache_read_input_tokens"`
		CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
	} `json:"usage"`
}

func claudeP(dir, prompt string) (string, error) {
	cmd := exec.Command("claude", "-p", "--output-format", "json", prompt)
	cmd.Dir = dir
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("claude -p: %w", err)
	}
	var res claudeJSONResult
	if err := json.Unmarshal(out, &res); err != nil {
		return string(out), nil
	}
	u := res.Usage
	parts := fmt.Sprintf("in=%d out=%d", u.InputTokens, u.OutputTokens)
	if u.CacheReadInputTokens > 0 {
		parts += fmt.Sprintf(" read=%d", u.CacheReadInputTokens)
	}
	if u.CacheCreationInputTokens > 0 {
		parts += fmt.Sprintf(" write=%d", u.CacheCreationInputTokens)
	}
	fmt.Printf("  tokens  %s  $%.4f\n", parts, res.TotalCostUSD)
	return res.Result, nil
}

func fetchSummary(dir string) (string, error) {
	return claudeP(dir, summaryPrompt)
}

func reviewSummary(dir, draft string) (string, error) {
	context := "```markdown\n" + draft + "\n```"
	return claudeP(dir, reviewPrompt+"\n\n"+context)
}

// autoDetectDocs returns doc names from cfg whose Default is "true" or "auto"
// (with a positive signal in dir), excluding any already in explicit.
// Names are returned in the config's docs: list order (issue 011: map
// iteration made the Language Conventions section non-deterministic).
func autoDetectDocs(dir string, cfg *Config, explicit []string) []string {
	inExplicit := make(map[string]struct{}, len(explicit))
	for _, name := range explicit {
		inExplicit[name] = struct{}{}
	}
	var detected []string
	for _, name := range docNamesInOrder(cfg) {
		if _, ok := inExplicit[name]; ok {
			continue
		}
		lang := cfg.AgentsMD.Languages[name]
		switch lang.Default {
		case "true":
			detected = append(detected, name)
		case "auto":
			if detectDoc(dir, name) {
				detected = append(detected, name)
			}
		}
	}
	return detected
}

// existingLangDocs returns doc names whose @docs/*.md ref already appears in
// the target file's "Language Conventions" managed section, so a plain
// re-init preserves optional (default: false) docs a prior --docs run added
// instead of silently dropping them (issue 341-followup, harnez self-init).
func existingLangDocs(agentsPath string, cfg *Config) []string {
	data, err := os.ReadFile(agentsPath)
	if err != nil {
		return nil
	}
	content := string(data)
	_, _, ok := markdown.SectionBounds(content,
		markdown.MDMarkers.Begin("Language Conventions"), markdown.MDMarkers.End("Language Conventions"))
	if !ok {
		return nil
	}
	var found []string
	for _, name := range docNamesInOrder(cfg) {
		lang := cfg.AgentsMD.Languages[name]
		if lang.Ref != "" && strings.Contains(content, lang.Ref) {
			found = append(found, name)
		}
	}
	return found
}

// docNamesInOrder returns all language doc names, following the top-level
// docs: list order first, then any remaining names sorted.
func docNamesInOrder(cfg *Config) []string {
	seen := make(map[string]struct{}, len(cfg.Docs))
	var names []string
	for _, name := range cfg.Docs {
		if _, ok := cfg.AgentsMD.Languages[name]; ok {
			seen[name] = struct{}{}
			names = append(names, name)
		}
	}
	var rest []string
	for name := range cfg.AgentsMD.Languages {
		if _, ok := seen[name]; !ok {
			rest = append(rest, name)
		}
	}
	sort.Strings(rest)
	return append(names, rest...)
}

// orderDocNames puts selected docs in the canonical config order used by
// existingLangDocs and plain re-init, so the first generated list is stable.
func orderDocNames(cfg *Config, selected []string) []string {
	wanted := make(map[string]struct{}, len(selected))
	for _, name := range selected {
		wanted[name] = struct{}{}
	}
	ordered := make([]string, 0, len(selected))
	for _, name := range docNamesInOrder(cfg) {
		if _, ok := wanted[name]; ok {
			ordered = append(ordered, name)
			delete(wanted, name)
		}
	}
	// Preserve unknown names defensively; validation normally rejects them.
	for _, name := range selected {
		if _, ok := wanted[name]; ok {
			ordered = append(ordered, name)
			delete(wanted, name)
		}
	}
	return ordered
}

// expandDocNames expands profile names and "all" or "full" to their constituent doc lists,
// and returns deduplicated names.
func expandDocNames(cfg *Config, names []string) []string {
	if cfg == nil {
		return names
	}
	var expanded []string
	visitedProfiles := make(map[string]bool)

	var expand func(name string)
	expand = func(name string) {
		if name == "all" {
			expanded = append(expanded, docNamesInOrder(cfg)...)
			return
		}
		if cfg.DocsProfiles != nil {
			if profileDocs, ok := cfg.DocsProfiles[name]; ok {
				if visitedProfiles[name] {
					return
				}
				visitedProfiles[name] = true
				for _, doc := range profileDocs {
					expand(doc)
				}
				return
			}
		}
		if name == "full" {
			expanded = append(expanded, docNamesInOrder(cfg)...)
			return
		}
		expanded = append(expanded, name)
	}

	for _, name := range names {
		expand(name)
	}
	return jsonc.UnionStrings(nil, expanded)
}

// validateDocNames returns an error naming any requested doc that is not
// defined in the config, so typos fail loudly instead of being skipped.
func validateDocNames(cfg *Config, names []string) error {
	if cfg == nil {
		return nil
	}
	var unknown []string
	for _, name := range names {
		if name == "all" || name == "full" {
			continue
		}
		if cfg.DocsProfiles != nil {
			if _, ok := cfg.DocsProfiles[name]; ok {
				continue
			}
		}
		if _, ok := cfg.AgentsMD.Languages[name]; !ok {
			unknown = append(unknown, name)
		}
	}
	if len(unknown) == 0 {
		return nil
	}
	return fmt.Errorf("unknown doc(s) %s — available: %s",
		strings.Join(unknown, ", "), strings.Join(docNamesInOrder(cfg), ", "))
}

// resolveDocDependencies returns a deterministic dependency-first closure.
func resolveDocDependencies(cfg *Config, names []string) ([]string, error) {
	state := make(map[string]uint8)
	var resolved []string
	var visit func(string) error
	visit = func(name string) error {
		lang, ok := cfg.AgentsMD.Languages[name]
		if !ok {
			return fmt.Errorf("unknown copied doc %q", name)
		}
		if state[name] == 1 {
			return fmt.Errorf("copied-doc dependency cycle at %q", name)
		}
		if state[name] == 2 {
			return nil
		}
		state[name] = 1
		for _, dep := range lang.DependsOn {
			if _, ok := cfg.AgentsMD.Languages[dep]; !ok {
				return fmt.Errorf("doc %q depends on unknown doc %q; define it or remove depends_on", name, dep)
			}
			if err := visit(dep); err != nil {
				return err
			}
		}
		state[name] = 2
		resolved = append(resolved, name)
		return nil
	}
	for _, name := range names {
		if err := visit(name); err != nil {
			return nil, err
		}
	}
	return resolved, nil
}

// validateCopyableDocCatalog rejects unmodeled hard edges before init writes
// anything. Relative links to configured copied docs are normative edges;
// illustrative repository material must be summarized inline or externally linked.
func ValidateCopyableDocCatalog(cfg *Config) error {
	byBase := make(map[string]string)
	for _, name := range docNamesInOrder(cfg) {
		lang := cfg.AgentsMD.Languages[name]
		if lang.Local != "" {
			base := filepath.Base(lang.Local)
			if prior, exists := byBase[base]; exists {
				return fmt.Errorf("copyable docs %q and %q share local target %q", prior, name, base)
			}
			byBase[base] = name
		}
	}
	for _, name := range docNamesInOrder(cfg) {
		lang := cfg.AgentsMD.Languages[name]
		if len(lang.Capabilities) > 0 && lang.Default != "" && lang.Default != "false" {
			return fmt.Errorf("capability-scoped doc %q must use default: false; select capabilities explicitly", name)
		}
		data, err := fs.ReadFile(cfg.FS, lang.SourceFor(""))
		if err != nil {
			return fmt.Errorf("copyable doc %q source %q: %w", name, lang.Source, err)
		}
		closure, err := resolveDocDependencies(cfg, []string{name})
		if err != nil {
			return err
		}
		allowed := make(map[string]bool, len(closure))
		for _, dep := range closure[:len(closure)-1] {
			allowed[dep] = true
		}
		for _, match := range markdownRelativeLinkRE.FindAllStringSubmatch(markdownOutsideFences(data), -1) {
			if strings.Contains(match[1], "://") || strings.HasPrefix(match[1], "mailto:") {
				continue
			}
			target, configured := byBase[filepath.Base(match[1])]
			if !configured {
				return fmt.Errorf("copyable doc %q source %q has repository-relative illustrative reference %q; summarize it inline or use a stable external link", name, lang.Source, match[1])
			}
			if target != name && !allowed[target] {
				return fmt.Errorf("copyable doc %q source %q has undeclared hard reference %q; add %q to depends_on or make the reference illustrative and self-contained", name, lang.Source, match[1], target)
			}
		}
		if match := unavailableProjectDocRE.FindString(string(data)); match != "" {
			return fmt.Errorf("copyable doc %q source %q references unavailable project material %q; summarize it inline or use a stable external link", name, lang.Source, match)
		}
		for _, line := range strings.Split(string(data), "\n") {
			if !projectDestinationRE.MatchString(line) {
				continue
			}
			lower := strings.ToLower(line)
			optional := strings.Contains(lower, "when present") ||
				strings.Contains(lower, "when one exists") || strings.Contains(lower, "optional")
			fallback := strings.Contains(lower, "otherwise")
			if !optional || !fallback {
				return fmt.Errorf("copyable doc %q source %q assumes project destination %q; make it optional and state a fallback", name, lang.Source, projectDestinationRE.FindString(line))
			}
		}
	}
	return nil
}

// detectDoc returns true if project dir contains signals for the named doc.
func detectDoc(dir, name string) bool {
	switch name {
	case "golang":
		return fileExists(filepath.Join(dir, "go.mod"))
	case "gorelease":
		return fileExists(filepath.Join(dir, "go.mod"))
	case "manpages":
		return goModRequires(dir, "github.com/spf13/cobra")
	case "bash":
		return globExists(dir, "*.sh") || globExists(filepath.Join(dir, "scripts"), "*.sh")
	case "make":
		return fileExists(filepath.Join(dir, "Makefile"))
	case "rust":
		return fileExists(filepath.Join(dir, "Cargo.toml"))
	case "zig":
		return fileExists(filepath.Join(dir, "build.zig")) ||
			fileExists(filepath.Join(dir, "build.zig.zon")) ||
			globExists(dir, "*.zig")
	case "cpp":
		return globExists(dir, "*.c") || globExists(dir, "*.cpp") || globExists(dir, "*.cc") ||
			globExists(dir, "*.h") || globExists(dir, "*.hpp") || fileExists(filepath.Join(dir, "CMakeLists.txt"))
	}
	return false
}

// scaffoldVersionSpec reports whether init may scaffold the gorelease
// version.yaml template (issue 1084). A non-interactive run (-y) in a repo that
// has no git tags, and where gorelease was not requested with --docs, gets no
// version.yaml: a repo that never released should not gain a release spec it
// did not ask for. Interactive runs, explicit requests and tagged repos are unchanged.
func scaffoldVersionSpec(dir string, assumeYes bool, explicitDocs []string) bool {
	if !assumeYes || containsRepoDoc(explicitDocs, "gorelease") {
		return true
	}
	return repoHasGitTags(dir)
}

// repoHasGitTags reports whether dir is a git repository with at least one tag.
// A non-git directory has no tags.
func repoHasGitTags(dir string) bool {
	out, err := exec.Command("git", "-C", dir, "tag", "--list").Output()
	return err == nil && strings.TrimSpace(string(out)) != ""
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func globExists(dir, pattern string) bool {
	matches, err := filepath.Glob(filepath.Join(dir, pattern))
	return err == nil && len(matches) > 0
}

// goModRequires reports whether dir's go.mod names module as a dependency
// (direct or indirect). It is a plain substring check, not a full go.mod
// parse — good enough to gate an optional doc's auto-detection.
func goModRequires(dir, module string) bool {
	data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		return false
	}
	return strings.Contains(string(data), module)
}

func initialAgentsMD(cfg *Config) string {
	if cfg != nil {
		if cfg.AgentsMD.Local.Template != "" && cfg.FS != nil {
			if data, err := fs.ReadFile(cfg.FS, cfg.AgentsMD.Local.Template); err == nil {
				return string(data)
			}
		}
		if cfg.AgentsMD.Local.Content != "" {
			return cfg.AgentsMD.Local.Content
		}
	}
	if data, err := harnez.DefaultFS.ReadFile("docs/templates/AGENTS.md"); err == nil {
		return string(data)
	}
	return "Adhere to the following conventions.\n"
}

// quotaRuleReadPath is the Quota.md entry in the configured rules header.
const quotaRuleReadPath = " .harnez/rules/Quota.md"

// rulesHeaderFor returns the rules header for a repo. The configured header lists
// Quota.md; a repo without rules.quota has no such file, so the entry is dropped.
func rulesHeaderFor(header string, quota bool) string {
	if quota {
		return header
	}
	return strings.Replace(header, quotaRuleReadPath, "", 1)
}

func backfillRulesHeader(path, header string) (bool, error) {
	if header == "" {
		return false, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	content := string(data)
	if strings.HasPrefix(content, header+"\n\n") {
		return false, nil
	}
	// Replace an older generated header (issue 671); a user's own first line stays.
	if first, rest, ok := strings.Cut(content, "\n"); ok && isRulesHeaderLine(first) {
		content = strings.TrimLeft(rest, "\n")
	}
	if err := os.WriteFile(path, []byte(header+"\n\n"+content), 0o644); err != nil {
		return false, err
	}
	return true, nil
}

// isRulesHeaderLine reports whether line is a harnez-generated rules header,
// current or older wording.
func isRulesHeaderLine(line string) bool {
	return (strings.HasPrefix(line, "**Before any work, read") || strings.HasPrefix(line, "**Once per session, ")) &&
		strings.HasSuffix(line, "**") &&
		strings.Contains(line, ".harnez/rules/")
}

func writeRules(dir string, rules RulesConfig, quota bool, repoConfig *RepoConfig) (int, error) {
	if rules.Index == "" {
		return 0, nil
	}
	rulesDir := filepath.Join(dir, ".harnez", "rules")
	if err := os.MkdirAll(rulesDir, 0o755); err != nil {
		return 0, err
	}
	files := make([]RuleFile, 0, len(rules.Files))
	for _, file := range rules.Files {
		if file.Quota && !quota {
			continue
		}
		files = append(files, file)
	}
	index := rules.Index
	if repoConfig != nil {
		repo := repoConfig
		if repo.Issues.Tracker == "none" {
			index += "\n> This repo does not use file-based issues; skip those steps and use the repo's own tracker.\n" +
				"> When its tickets live on the forge of the origin remote (no numbered issues/ tracker or `issues/README.md`; `issues/inbox/` alone stays on the forge), search with `harnez find -d . issues \"<terms>\"`,\n" +
				"> read with `harnez issues show N`, and file with `harnez issues new \"<title>\" -F <body-file> [--label L]`;\n" +
				"> each prints the forge repo. Ask before commenting on an existing ticket, and report \"filed as #N at <URL>; no commit\".\n" +
				"> If forge filing fails (missing write access, token, CLI auth, or worker session), `harnez issues new` falls back to writing `issues/inbox/<slug>.md` (or use `--inbox` directly) — never scaffold `issues/001-*.md` or `issues/README.md`, and never inspect or troubleshoot forge token setup; commit and push the draft on a branch/PR or hand it back to the host. Note any `harnez` filing friction briefly or via `harnez feedback issue \"<description>\"`.\n"
		}
		if !repo.Docs.Studies {
			index += "\n> This repo does not use indexed studies; skip those steps.\n"
		}
	}
	for _, file := range files {
		index += "- [" + file.Name + "](" + file.Name + ")\n"
	}
	files = append([]RuleFile{{Name: "Index.md", Content: index}}, files...)
	changes := 0
	for _, file := range files {
		content := managedTextFor(strings.TrimSpace(file.Content), quota) + "\n"
		path := filepath.Join(rulesDir, file.Name)
		existing, err := os.ReadFile(path)
		if err == nil && file.Quota {
			merged := mergeManagedSection(string(existing), quota1SectionName, content)
			if string(existing) == merged {
				continue
			}
			if err := os.WriteFile(path, []byte(merged), 0o644); err != nil {
				return changes, err
			}
			changes++
			fmt.Printf("  updated %s\n", path)
			continue
		}
		if err == nil && string(existing) == content {
			continue
		}
		if err != nil && !os.IsNotExist(err) {
			return changes, err
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			return changes, err
		}
		changes++
		fmt.Printf("  wrote   %s\n", path)
	}
	return changes, nil
}

type managedBlock struct {
	name                  string
	start, bodyStart, end int
	body                  string
}

var migratableAgentBlocks = []string{
	"Local Overlays", "Harnez Managed Conventions", quota1SectionName,
}

var migratableLocalBlocks = []string{"Concise Mode", "Subagent Policy"}

func parseManagedBlocks(content string, names []string) ([]managedBlock, bool) {
	lines := strings.SplitAfter(content, "\n")
	offsets := make([]int, len(lines)+1)
	for i, line := range lines {
		offsets[i+1] = offsets[i] + len(line)
	}
	blocks := make([]managedBlock, 0)
	active := -1
	for i, line := range lines {
		text := strings.TrimSuffix(line, "\n")
		text = strings.TrimSuffix(text, "\r")
		if active >= 0 && (strings.Contains(text, "<!-- harnez:begin ") || strings.Contains(text, "<!-- harnez:end ")) {
			wantEnd := "<!-- harnez:end " + blocks[active].name + " -->"
			if text != wantEnd {
				return nil, true
			}
		}
		for _, name := range names {
			begin := "<!-- harnez:begin " + name + " -->"
			end := "<!-- harnez:end " + name + " -->"
			if text == begin {
				if active >= 0 {
					return nil, true
				}
				blocks = append(blocks, managedBlock{name: name, start: offsets[i], bodyStart: offsets[i+1]})
				active = len(blocks) - 1
			} else if text == end {
				if active < 0 || blocks[active].name != name {
					return nil, true
				}
				blocks[active].end = offsets[i+1]
				blocks[active].body = content[blocks[active].bodyStart:offsets[i]]
				active = -1
			} else if strings.Contains(text, "<!-- harnez:begin "+name) || strings.Contains(text, "<!-- harnez:end "+name) {
				return nil, true
			}
		}
	}
	if active >= 0 {
		return nil, true
	}
	return blocks, false
}

func migrateManagedBlocks(path string, names []string, destination func(string) string) (bool, error) {
	return migrateManagedBlocksFormatted(path, names, destination, false)
}

func migrateManagedBlocksFormatted(path string, names []string, destination func(string) string, wrap bool) (bool, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	content := string(data)
	blocks, malformed := parseManagedBlocks(content, names)
	if malformed {
		fmt.Printf("  ⚠️  left malformed or nested managed markers untouched in %s\n", path)
		return false, nil
	}
	if len(blocks) == 0 {
		return false, nil
	}
	var out strings.Builder
	last := 0
	for _, block := range blocks {
		out.WriteString(content[last:block.start])
		last = block.end
		if target := destination(block.name); target != "" && block.body != "" {
			existing, err := os.ReadFile(target)
			if err != nil && !os.IsNotExist(err) {
				return false, err
			}
			prefix := string(existing)
			if prefix != "" && !strings.HasSuffix(prefix, "\n") {
				prefix += "\n"
			}
			if prefix != "" {
				prefix += "\n"
			}
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return false, err
			}
			payload := block.body
			if wrap {
				payload = markdown.MDMarkers.Begin(block.name) + "\n" + payload
				if !strings.HasSuffix(payload, "\n") {
					payload += "\n"
				}
				payload += markdown.MDMarkers.End(block.name) + "\n"
			}
			merged := prefix + payload
			if block.name == quota1SectionName && !wrap {
				merged = mergeManagedSection(string(existing), block.name, block.body)
			}
			if err := os.WriteFile(target, []byte(merged), 0o644); err != nil {
				return false, err
			}
		}
	}
	out.WriteString(content[last:])
	if err := os.WriteFile(path, []byte(out.String()), 0o644); err != nil {
		return false, err
	}
	return true, nil
}

func mergeManagedSection(existing, name, incoming string) string {
	lines := strings.Split(existing, "\n")
	hasSection := false
	for _, line := range lines {
		if isManagedHeading(line, name) {
			hasSection = true
			break
		}
	}
	if !hasSection {
		if existing == "" {
			return incoming
		}
		return strings.TrimRight(existing, "\n") + "\n\n" + incoming
	}

	seen := make(map[string]struct{}, len(lines))
	var merged []string
	headingSeen := false
	appendUnique := func(line string) {
		if isManagedHeading(line, name) {
			if headingSeen {
				return
			}
			headingSeen = true
			merged = append(merged, line)
			return
		}
		if line == "" {
			if len(merged) > 0 && merged[len(merged)-1] != "" {
				merged = append(merged, line)
			}
			return
		}
		if _, exists := seen[line]; exists {
			return
		}
		seen[line] = struct{}{}
		merged = append(merged, line)
	}
	for _, line := range lines {
		appendUnique(line)
	}
	var additions []string
	for _, line := range strings.Split(incoming, "\n") {
		if isManagedHeading(line, name) {
			continue
		}
		if _, exists := seen[line]; exists {
			continue
		}
		seen[line] = struct{}{}
		additions = append(additions, line)
	}
	merged = append(merged, additions...)
	result := strings.TrimRight(strings.Join(merged, "\n"), "\n") + "\n"
	if len(additions) == 0 && result == existing {
		return existing
	}
	return result
}

func isManagedHeading(line, name string) bool {
	trimmed := strings.TrimSpace(line)
	return strings.HasPrefix(trimmed, "#") && strings.TrimSpace(strings.TrimLeft(trimmed, "#")) == name
}

func migrateInitRules(dir, agentsPath string) (int, error) {
	rulesDir := filepath.Join(dir, ".harnez", "rules")
	agentTarget := func(name string) string {
		switch name {
		case "Harnez Managed Conventions":
			return "" // Tools.md carries this content since issue 628.
		case quota1SectionName:
			return filepath.Join(rulesDir, "Quota.md")
		case "Local Overlays":
			return "" // Superseded by the new AGENTS.md header.
		default:
			return ""
		}
	}
	changed, err := migrateManagedBlocks(agentsPath, migratableAgentBlocks, agentTarget)
	if err != nil {
		return 0, fmt.Errorf("migrate managed blocks in %s: %w", agentsPath, err)
	}
	changes := 0
	if changed {
		changes++
	}
	localPath := filepath.Join(dir, "AGENTS.local.md")
	changed, err = migrateManagedBlocksFormatted(localPath, migratableLocalBlocks, func(string) string {
		return filepath.Join(rulesDir, "Local.md")
	}, true)
	if err != nil {
		return changes, fmt.Errorf("migrate managed blocks in %s: %w", localPath, err)
	}
	if changed {
		changes++
	}
	return changes, nil
}

// MigrateLegacyLocalRules moves known managed local sections from AGENTS.local.md
// into .harnez/rules/Local.md, preserving all owner text in the legacy file.
func MigrateLegacyLocalRules(dir string) (bool, error) {
	legacyPath := filepath.Join(dir, "AGENTS.local.md")
	targetPath := filepath.Join(dir, ".harnez", "rules", "Local.md")
	return migrateManagedBlocksFormatted(legacyPath, migratableLocalBlocks, func(string) string {
		return targetPath
	}, true)
}

var projectManifestNames = map[string]struct{}{
	"go.mod":              {},
	"go.work":             {},
	"go.work.example":     {},
	"Cargo.toml":          {},
	"Cargo.lock":          {},
	"package.json":        {},
	"pnpm-workspace.yaml": {},
	"Makefile":            {},
	"GNUmakefile":         {},
	"makefile":            {},
	"justfile":            {},
	"Taskfile.yml":        {},
	"Taskfile.yaml":       {},
	"CMakeLists.txt":      {},
	"meson.build":         {},
	"build.zig":           {},
	"build.zig.zon":       {},
	"pyproject.toml":      {},
	"setup.py":            {},
	"setup.cfg":           {},
	"requirements.txt":    {},
	"Pipfile":             {},
	"pom.xml":             {},
	"build.gradle":        {},
	"build.gradle.kts":    {},
	"Gemfile":             {},
	"Containerfile":       {},
	"Dockerfile":          {},
	"docker-compose.yml":  {},
	"docker-compose.yaml": {},
	"compose.yaml":        {},
	"compose.yml":         {},
	"AGENTS.md":           {},
	"CLAUDE.md":           {},
}

var sourceFileExtensions = map[string]struct{}{
	".go":    {},
	".rs":    {},
	".py":    {},
	".c":     {},
	".cpp":   {},
	".cc":    {},
	".cxx":   {},
	".h":     {},
	".hpp":   {},
	".hxx":   {},
	".zig":   {},
	".ts":    {},
	".js":    {},
	".mjs":   {},
	".cjs":   {},
	".sh":    {},
	".bash":  {},
	".java":  {},
	".rb":    {},
	".php":   {},
	".swift": {},
	".kt":    {},
	".kts":   {},
	".scala": {},
	".lua":   {},
	".nim":   {},
	".hs":    {},
}

var codeSubdirectories = map[string]struct{}{
	"src":      {},
	"cmd":      {},
	"internal": {},
	"lib":      {},
	"pkg":      {},
	"scripts":  {},
	"app":      {},
	"issues":   {},
	"spec":     {},
}

func isEligibleProjectDir(dir string) bool {
	abs, err := filepath.Abs(dir)
	if err != nil {
		abs = dir
	}
	if home, herr := os.UserHomeDir(); herr == nil {
		if homeAbs, aerr := filepath.Abs(home); aerr == nil {
			if abs == homeAbs {
				return false
			}
			globalRoots := []string{
				filepath.Join(homeAbs, ".claude"),
				filepath.Join(homeAbs, ".prime"),
				filepath.Join(homeAbs, ".codex"),
				filepath.Join(homeAbs, ".gemini"),
			}
			for _, root := range globalRoots {
				if abs == root || strings.HasPrefix(abs, root+string(filepath.Separator)) {
					return false
				}
			}
		}
	}

	if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
		return true
	}
	cmd := exec.Command("git", "-C", dir, "rev-parse", "--is-inside-work-tree")
	if out, err := cmd.Output(); err == nil && strings.TrimSpace(string(out)) == "true" {
		return true
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}

	for _, entry := range entries {
		name := entry.Name()
		if _, ok := projectManifestNames[name]; ok {
			return true
		}
		if !entry.IsDir() {
			ext := strings.ToLower(filepath.Ext(name))
			if _, ok := sourceFileExtensions[ext]; ok {
				return true
			}
		} else {
			if _, ok := codeSubdirectories[strings.ToLower(name)]; ok {
				if name == "issues" || name == "spec" {
					return true
				}
				subEntries, err := os.ReadDir(filepath.Join(dir, name))
				if err == nil {
					for _, subEntry := range subEntries {
						subName := subEntry.Name()
						if _, ok := projectManifestNames[subName]; ok {
							return true
						}
						subExt := strings.ToLower(filepath.Ext(subName))
						if _, ok := sourceFileExtensions[subExt]; ok {
							return true
						}
					}
				}
			}
		}
	}

	return false
}

// ValidateInitTarget checks whether dir is safe to initialize.
// It refuses the user's home directory, root directory, global agent config roots, or non-coding directory unless force is true.
func ValidateInitTarget(dir string, force bool) error {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return fmt.Errorf("resolve directory: %w", err)
	}

	if home, herr := os.UserHomeDir(); herr == nil {
		if homeAbs, aerr := filepath.Abs(home); aerr == nil {
			if abs == homeAbs {
				return fmt.Errorf("refusing to run init directly on home directory %s; use --force to override", abs)
			}
			globalRoots := []string{
				filepath.Join(homeAbs, ".claude"),
				filepath.Join(homeAbs, ".prime"),
				filepath.Join(homeAbs, ".codex"),
				filepath.Join(homeAbs, ".gemini"),
			}
			for _, root := range globalRoots {
				if abs == root || strings.HasPrefix(abs, root+string(filepath.Separator)) {
					return fmt.Errorf("refusing to run init on global agent directory %s: global agent roots are user-owned instruction locations and must not be initialized as projects", abs)
				}
			}
		}
	}

	if abs == "/" || filepath.Dir(abs) == abs {
		return fmt.Errorf("refusing to run init directly on root directory %s; use --force to override", abs)
	}

	if force {
		return nil
	}

	if !isEligibleProjectDir(abs) {
		return fmt.Errorf("refusing to run init in %s: directory is not a Git repository and contains no recognized project or source files; use --force to override", abs)
	}

	return nil
}

// ProjectedInitFiles returns the list of repository-relative paths that harnez init would create or reconcile.
func ProjectedInitFiles(dir string, cfg *Config, docs []string) []string {
	var files []string
	files = append(files, "AGENTS.md", "CLAUDE.md")
	if cfg != nil {
		allDocs := append([]string(nil), docs...)
		allDocs = append(allDocs, existingLangDocs(filepath.Join(dir, "AGENTS.md"), cfg)...)
		allDocs = append(allDocs, autoDetectDocs(dir, cfg, allDocs)...)
		allDocs, _ = resolveDocDependencies(cfg, allDocs)
		for _, name := range allDocs {
			if lang, ok := cfg.AgentsMD.Languages[name]; ok && lang.Local != "" {
				files = append(files, lang.Local)
			}
		}
	}
	return files
}

func initWriteCandidates(dir string, cfg *Config, docs []string, quota1 bool) []string {
	files := ProjectedInitFiles(dir, cfg, docs)
	if cfg == nil {
		if quota1 {
			files = append(files, "Makefile")
		}
		return files
	}
	for _, name := range docs {
		lang, ok := cfg.AgentsMD.Languages[name]
		if !ok {
			continue
		}
		makePath := "Makefile"
		if lang.Template != "" {
			makePath = filepath.Base(lang.Template)
			files = append(files, makePath)
		}
		if lang.Targets != "" {
			files = append(files, makePath)
		}
	}
	if cfg.AgentsMD.Rules.Index != "" {
		files = append(files, filepath.Join(".harnez", "rules", "Index.md"))
		for _, rule := range cfg.AgentsMD.Rules.Files {
			if rule.Quota && !quota1 {
				continue
			}
			files = append(files, filepath.Join(".harnez", "rules", rule.Name))
		}
	}
	if quota1 {
		files = append(files, "AGENTS.md", "Makefile")
	}
	return files
}

func warnDirtyInitFiles(dir string, cfg *Config, docs []string, quota1 bool) {
	rootOutput, err := exec.Command("git", "-C", dir, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return
	}
	root, err := filepath.Abs(strings.TrimSpace(string(rootOutput)))
	if err != nil {
		return
	}
	status, err := gitstatus.Collect(root)
	if err != nil {
		return
	}
	dirty := append(status.StagedFiles, status.UnstagedFiles...)
	dirty = append(dirty, status.UntrackedFiles...)
	dirty = append(dirty, status.ConflictFiles...)
	dirtyPaths := make(map[string]struct{}, len(dirty))
	for _, path := range dirty {
		absolute := filepath.Clean(filepath.Join(root, filepath.FromSlash(path)))
		dirtyPaths[canonicalPath(absolute)] = struct{}{}
	}

	warnings := make(map[string]string)
	for _, path := range initWriteCandidates(dir, cfg, docs, quota1) {
		absolute := path
		if !filepath.IsAbs(absolute) {
			absolute = filepath.Join(dir, absolute)
		}
		absolute, err = filepath.Abs(absolute)
		if err != nil {
			continue
		}
		absolute = canonicalPath(absolute)
		if _, ok := dirtyPaths[absolute]; !ok {
			continue
		}
		relative, err := filepath.Rel(root, absolute)
		if err != nil {
			continue
		}
		relative = filepath.ToSlash(relative)
		warnings[absolute] = relative
	}
	paths := make([]string, 0, len(warnings))
	for _, path := range warnings {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		fmt.Fprintf(os.Stderr, "warning: %s has uncommitted changes; init will modify it (commit first to keep changes separate)\n", path)
	}
}

func canonicalPath(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return filepath.Clean(resolved)
	}
	return filepath.Clean(path)
}

// RunInitWithVariant initializes one project using explicit operation options.
func RunInitWithVariant(dir string, cfg *Config, opts InitOptions) error {
	docs := opts.Docs
	assumeYes, withSummary, update, replace := opts.AssumeYes, opts.WithSummary, opts.Update, opts.Replace
	gowork, force, variant := opts.GoWork, opts.Force, opts.Variant
	if err := ValidateInitTarget(dir, force); err != nil {
		return err
	}
	repoConfigPath := repoConfigPath(dir)
	repoConfig, repoErr := LoadRepoConfig(dir)
	if os.IsNotExist(repoErr) {
		repoConfig = detectRepoConfig(dir, cfg)
	} else if repoErr != nil {
		return repoErr
	}
	repoMode, gitChanged, err := applyGitFlags(repoConfig, opts)
	if err != nil {
		return err
	}
	wizardActive := opts.WizardInput != nil && !assumeYes
	trackerAdopted := false
	if os.IsNotExist(repoErr) && repoConfig.Issues.Tracker == "none" && hasHarnezIssuesIndex(dir) {
		repoConfig.Issues.Tracker = "harnez"
		repoConfig.Issues.MergeDriver = true
		trackerAdopted = true
	}
	if opts.IssuesGit != nil {
		repoConfig.Issues.MergeDriver = *opts.IssuesGit
	}
	if opts.Quota1 {
		repoConfig.Rules.Quota = true
	}
	for _, name := range opts.Docs {
		if !containsRepoDoc(repoConfig.Docs.Copies, name) {
			repoConfig.Docs.Copies = append(repoConfig.Docs.Copies, name)
		}
	}
	if wizardActive {
		output := opts.WizardOutput
		if output == nil {
			output = os.Stdout
		}
		var detectedDocs []string
		if cfg != nil {
			detectedDocs = detectRepoConfig(dir, cfg).Docs.Copies
		}
		var err error
		repoConfig, err = writeInitWizardConfig(dir, repoConfig, detectedDocs, opts.WizardInput, output)
		if err != nil {
			return fmt.Errorf("init wizard: %w", err)
		}
		docs = nil // The wizard's final choices replace explicit-doc defaults.
	} else if os.IsNotExist(repoErr) || trackerAdopted || opts.IssuesGit != nil || opts.Quota1 || len(opts.Docs) > 0 || gitChanged {
		if err := writeRepoConfig(dir, repoConfig); err != nil {
			return fmt.Errorf("write %s: %w", repoConfigPath, err)
		}
	}
	if cfg != nil {
		docs = mergeDocs(repoConfig.Docs.Copies, docs)
		docs = expandDocNames(cfg, docs)
		if err := validateDocNames(cfg, docs); err != nil {
			return err
		}
		if err := checkStaleHarnezSource(dir, cfg); err != nil {
			return err
		}
		if err := ValidateCopyableDocCatalog(cfg); err != nil {
			return err
		}
	}
	agentsPath := filepath.Join(dir, "AGENTS.md")
	quota1Active := repoConfig.Rules.Quota
	warnDirtyInitFiles(dir, cfg, docs, quota1Active)
	for _, w := range CheckProjectDrift(dir) {
		fmt.Printf("  ⚠️  drift: %s\n", w)
	}
	for _, w := range CheckReuseCoverage(dir) {
		fmt.Printf("  ⚠️  %s\n", w)
	}

	if update {
		withSummary = true
	}
	ir := &initReport{}
	agentBlocksSafe, err := initAgentFile(ir, dir, cfg, replace, quota1Active)
	if err != nil {
		return err
	}

	if err := initGitIntegration(ir, dir, repoConfig); err != nil {
		return err
	}

	workspaceChanged, err := reconcileGoWorkspace(dir, gowork)
	if err != nil {
		return err
	}
	if workspaceChanged {
		ir.changes++
	}

	if cfg != nil {
		for _, name := range docNamesInOrder(cfg) {
			if cfg.AgentsMD.Languages[name].Default == "true" && !containsRepoDoc(docs, name) {
				docs = append(docs, name)
			}
		}
		for _, name := range autoDetectDocs(dir, cfg, docs) {
			fmt.Printf("  detected %s docs; add with harnez init --docs %s\n", name, name)
		}
		docs, err = resolveDocDependencies(cfg, docs)
		if err != nil {
			return err
		}
		docVariants, err := initDocPreflight(cfg, dir, docs, variant)
		if err != nil {
			return err
		}

		if err := initLocalSections(ir, cfg, docs, repoMode, agentsPath, agentBlocksSafe); err != nil {
			return err
		}

		if err := initCopyDocs(ir, assumeYes, cfg, dir, docs, docVariants, repoConfig.Make.Scaffold, scaffoldVersionSpec(dir, assumeYes, opts.Docs), quota1Active); err != nil {
			return err
		}
		if repoConfig.Make.ContainerTest {
			if err := initContainerTestTarget(ir, assumeYes, cfg, dir); err != nil {
				return err
			}
		}
	}

	if cfg != nil {
		rules := cfg.AgentsMD.Rules
		if line := gitModeRule(cfg, repoConfig, repoMode); line != "" {
			rules.Index += "\n" + line + "\n"
		}
		ruleChanges, err := writeRules(dir, rules, quota1Active, repoConfig)
		if err != nil {
			return fmt.Errorf("write .harnez/rules: %w", err)
		}
		ir.changes += ruleChanges
		if ignored, err := rulesAreGitIgnored(dir); err != nil {
			return fmt.Errorf("check generated rules ignore status: %w", err)
		} else if ignored {
			fmt.Printf("  ⚠️  .harnez/rules is ignored by Git; generated rule files may not be tracked\n")
		}
	}
	if opts.Quota1 && repoConfig.Rules.Quota && agentBlocksSafe {
		if err := initQuotaRules(ir, cfg, dir, agentsPath, assumeYes); err != nil {
			return err
		}
	}

	if err := initProjectSummary(ir, dir, withSummary, agentsPath); err != nil {
		return err
	}
	migrated, err := migrateInitRules(dir, agentsPath)
	if err != nil {
		return err
	}
	ir.changes += migrated
	if cfg != nil {
		if normalized, err := normalizeRulesHeaderGap(agentsPath, rulesHeaderFor(cfg.AgentsMD.Rules.Header, quota1Active)); err != nil {
			return fmt.Errorf("normalize rules header spacing %s: %w", agentsPath, err)
		} else if normalized {
			fmt.Printf("  normalized rules header spacing %s\n", agentsPath)
			ir.changes++
		}
	}

	if ir.changes == 0 {
		fmt.Println("No changes.")
	} else {
		fmt.Printf("%d change(s).\n", ir.changes)
	}
	return nil
}

func normalizeRulesHeaderGap(path, header string) (bool, error) {
	if header == "" {
		return false, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	content := string(data)
	prefix := header + "\n"
	if !strings.HasPrefix(content, prefix) {
		return false, nil
	}
	rest := strings.TrimLeft(strings.TrimPrefix(content, prefix), "\n")
	normalized := header + "\n\n" + rest
	if normalized == content {
		return false, nil
	}
	if err := os.WriteFile(path, []byte(normalized), 0o644); err != nil {
		return false, err
	}
	return true, nil
}

func rulesAreGitIgnored(dir string) (bool, error) {
	if _, ok := fsutil.FindGitDir(dir); !ok {
		return false, nil
	}
	cmd := exec.Command("git", "-C", dir, "check-ignore", "-q", "--", ".harnez/rules/Index.md")
	err := cmd.Run()
	if err == nil {
		return true, nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
		return false, nil
	}
	if errors.As(err, &exitErr) {
		return false, fmt.Errorf("git check-ignore exited %d", exitErr.ExitCode())
	}
	return false, err
}

func issuesAttributesLines() []string {
	return []string{
		"issues/README.md merge=union",
		"issues/BACKLOG.md merge=union",
		"issues/CLOSED.md merge=union",
		"docs/README.md merge=union",
	}
}

func legacyIssuesAttributesLines() []string {
	return []string{
		"issues/README.md merge=harnez-issues-index",
		"issues/BACKLOG.md merge=harnez-issues-index",
		"issues/CLOSED.md merge=harnez-issues-index",
		"docs/README.md merge=harnez-issues-index",
	}
}

func isIssuesAttributeLine(line string) bool {
	for _, generated := range issuesAttributesLines() {
		if line == generated {
			return true
		}
	}
	for _, legacy := range legacyIssuesAttributesLines() {
		if line == legacy {
			return true
		}
	}
	return false
}

const issuesHookBlock = `# harnez:begin issues-index-lint
if command -v harnez >/dev/null 2>&1
then harnez issues lint --cached -d "$(git rev-parse --show-toplevel)" || exit $?
fi
# harnez:end issues-index-lint
`
const issuesPostMergeHookBlock = `# harnez:begin issues-index-refresh
if command -v harnez >/dev/null 2>&1
then harnez index -d "$(git rev-parse --show-toplevel)" || exit $?
fi
# harnez:end issues-index-refresh
`

// installIssuesGitIntegration installs clone-local driver configuration and
// repository files through init. It deliberately does nothing outside Git
// repositories and appends to (rather than replacing) user-owned files.
func installIssuesGitIntegration(dir string) (int, error) {
	if err := exec.Command("git", "-C", dir, "rev-parse", "--git-dir").Run(); err != nil {
		return 0, nil
	}
	changes := 0
	attributes := filepath.Join(dir, ".gitattributes")
	content, err := os.ReadFile(attributes)
	if err != nil && !os.IsNotExist(err) {
		return 0, fmt.Errorf("read %s: %w", attributes, err)
	}
	attributeText := string(content)
	for i, legacy := range legacyIssuesAttributesLines() {
		if containsExactLine(attributeText, legacy) {
			attributeText = strings.ReplaceAll(attributeText, legacy, issuesAttributesLines()[i])
			changes++
		}
	}
	for _, line := range issuesAttributesLines() {
		if containsExactLine(attributeText, line) {
			continue
		}
		if attributeText != "" && !strings.HasSuffix(attributeText, "\n") {
			attributeText += "\n"
		}
		attributeText += line + "\n"
		changes++
	}
	if attributeText != string(content) {
		if err := os.WriteFile(attributes, []byte(attributeText), 0o644); err != nil {
			return 0, fmt.Errorf("write %s: %w", attributes, err)
		}
		fmt.Printf("  configured %s as generated merge paths\n", attributes)
	}
	for _, driverName := range []string{"union", "harnez-issues-index"} {
		configArgs := []string{"-C", dir, "config", "--local", "merge." + driverName + ".driver", "harnez issues merge-driver %O %A %B %P"}
		if out, err := exec.Command("git", configArgs...).CombinedOutput(); err != nil {
			return 0, fmt.Errorf("configure generated issue-index merge driver: %w: %s", err, strings.TrimSpace(string(out)))
		}
		nameArgs := []string{"-C", dir, "config", "--local", "merge." + driverName + ".name", "harnez generated issue index"}
		if out, err := exec.Command("git", nameArgs...).CombinedOutput(); err != nil {
			return 0, fmt.Errorf("name generated issue-index merge driver: %w: %s", err, strings.TrimSpace(string(out)))
		}
	}
	hooksDirOut, err := exec.Command("git", "-C", dir, "rev-parse", "--git-path", "hooks").Output()
	if err != nil {
		return 0, fmt.Errorf("locate Git hooks: %w", err)
	}
	hooksDir := strings.TrimSpace(string(hooksDirOut))
	if hooksDir == "/dev/null" {
		return changes, nil
	}
	if !filepath.IsAbs(hooksDir) {
		hooksDir = filepath.Join(dir, hooksDir)
	}
	if err := os.MkdirAll(hooksDir, 0o755); err != nil {
		return 0, fmt.Errorf("create Git hooks directory: %w", err)
	}
	hook := filepath.Join(hooksDir, "pre-commit")
	hookContent, err := os.ReadFile(hook)
	if err != nil && !os.IsNotExist(err) {
		return 0, fmt.Errorf("read %s: %w", hook, err)
	}
	hookText := string(hookContent)
	var wantHook string
	const hookStart = "# harnez:begin issues-index-lint"
	const hookEnd = "# harnez:end issues-index-lint"
	if start := strings.Index(hookText, hookStart); start >= 0 {
		endRel := strings.Index(hookText[start:], hookEnd)
		if endRel < 0 {
			return 0, fmt.Errorf("update %s: managed issue-index hook block has no end marker", hook)
		}
		end := start + endRel + len(hookEnd)
		if end < len(hookText) && hookText[end] == '\n' {
			end++
		}
		wantHook = hookText[:start] + issuesHookBlock + hookText[end:]
	} else {
		prefix := hookText
		if prefix == "" {
			prefix = "#!/bin/sh\n"
		} else if !strings.HasSuffix(prefix, "\n") {
			prefix += "\n"
		}
		wantHook = prefix + issuesHookBlock
	}
	if wantHook != hookText {
		if err := os.WriteFile(hook, []byte(wantHook), 0o755); err != nil {
			return 0, fmt.Errorf("write %s: %w", hook, err)
		}
		fmt.Printf("  installed issue-index lint in %s\n", hook)
		changes++
	}
	info, err := os.Stat(hook)
	if err != nil {
		return 0, fmt.Errorf("stat %s: %w", hook, err)
	}
	if info.Mode().Perm()&0o111 == 0 {
		if err := os.Chmod(hook, info.Mode().Perm()|0o111); err != nil {
			return 0, fmt.Errorf("make %s executable: %w", hook, err)
		}
		changes++
	}
	postMergeHook := filepath.Join(hooksDir, "post-merge")
	installed, err := installManagedHookBlock(postMergeHook, "# harnez:begin issues-index-refresh", "# harnez:end issues-index-refresh", issuesPostMergeHookBlock)
	if err != nil {
		return 0, fmt.Errorf("install generated-index refresh hook: %w", err)
	}
	if installed {
		changes++
	}
	return changes, nil
}

func installManagedHookBlock(path, startMarker, endMarker, block string) (bool, error) {
	hookContent, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return false, fmt.Errorf("read %s: %w", path, err)
	}
	hookText := string(hookContent)
	var wantHook string
	if start := strings.Index(hookText, startMarker); start >= 0 {
		endRel := strings.Index(hookText[start:], endMarker)
		if endRel < 0 {
			return false, fmt.Errorf("managed hook block has no end marker")
		}
		end := start + endRel + len(endMarker)
		if end < len(hookText) && hookText[end] == '\n' {
			end++
		}
		wantHook = hookText[:start] + block + hookText[end:]
	} else {
		prefix := hookText
		if prefix == "" {
			prefix = "#!/bin/sh\n"
		} else if !strings.HasSuffix(prefix, "\n") {
			prefix += "\n"
		}
		wantHook = prefix + block
	}
	changed := wantHook != hookText
	if changed {
		if err := os.WriteFile(path, []byte(wantHook), 0o755); err != nil {
			return false, fmt.Errorf("write %s: %w", path, err)
		}
	}
	info, err := os.Stat(path)
	if err != nil {
		return false, fmt.Errorf("stat %s: %w", path, err)
	}
	if info.Mode().Perm()&0o111 == 0 {
		if err := os.Chmod(path, info.Mode().Perm()|0o111); err != nil {
			return false, fmt.Errorf("make %s executable: %w", path, err)
		}
		changed = true
	}
	return changed, nil
}

func removeIssuesGitIntegration(dir string) (int, error) {
	if err := exec.Command("git", "-C", dir, "rev-parse", "--git-dir").Run(); err != nil {
		return 0, nil
	}
	changes := 0
	attributes := filepath.Join(dir, ".gitattributes")
	content, err := os.ReadFile(attributes)
	if err != nil && !os.IsNotExist(err) {
		return 0, fmt.Errorf("read %s: %w", attributes, err)
	}
	if err == nil {
		var kept []string
		removed := false
		for _, line := range strings.Split(string(content), "\n") {
			if isIssuesAttributeLine(strings.TrimSpace(line)) {
				removed = true
				continue
			}
			kept = append(kept, line)
		}
		if removed {
			if err := os.WriteFile(attributes, []byte(strings.Join(kept, "\n")), 0o644); err != nil {
				return 0, fmt.Errorf("write %s: %w", attributes, err)
			}
			changes++
		}
	}
	for _, key := range []string{
		"merge.union.driver", "merge.union.name",
		"merge.harnez-issues-index.driver", "merge.harnez-issues-index.name",
	} {
		cmd := exec.Command("git", "-C", dir, "config", "--local", "--unset-all", key)
		if out, err := cmd.CombinedOutput(); err == nil {
			changes++
		} else if cmd.ProcessState.ExitCode() != 5 {
			return 0, fmt.Errorf("remove %s: %w: %s", key, err, strings.TrimSpace(string(out)))
		}
	}
	hooksDirOut, err := exec.Command("git", "-C", dir, "rev-parse", "--git-path", "hooks").Output()
	if err != nil {
		return 0, fmt.Errorf("locate Git hooks: %w", err)
	}
	hooksDir := strings.TrimSpace(string(hooksDirOut))
	if !filepath.IsAbs(hooksDir) {
		hooksDir = filepath.Join(dir, hooksDir)
	}
	hook := filepath.Join(hooksDir, "pre-commit")
	hookContent, err := os.ReadFile(hook)
	if err != nil && !os.IsNotExist(err) {
		return 0, fmt.Errorf("read %s: %w", hook, err)
	}
	if err == nil {
		updated, removed, err := removeManagedIssuesHook(string(hookContent))
		if err != nil {
			return 0, fmt.Errorf("update %s: %w", hook, err)
		}
		if removed {
			if err := os.WriteFile(hook, []byte(updated), 0o755); err != nil {
				return 0, fmt.Errorf("write %s: %w", hook, err)
			}
			changes++
		}
	}
	postMergeHook := filepath.Join(hooksDir, "post-merge")
	postMergeContent, err := os.ReadFile(postMergeHook)
	if err != nil && !os.IsNotExist(err) {
		return 0, fmt.Errorf("read %s: %w", postMergeHook, err)
	}
	if err == nil {
		updated, removed, err := removeManagedHookBlock(string(postMergeContent), "# harnez:begin issues-index-refresh", "# harnez:end issues-index-refresh")
		if err != nil {
			return 0, fmt.Errorf("update %s: %w", postMergeHook, err)
		}
		if removed {
			if err := os.WriteFile(postMergeHook, []byte(updated), 0o755); err != nil {
				return 0, fmt.Errorf("write %s: %w", postMergeHook, err)
			}
			changes++
		}
	}
	return changes, nil
}

func removeManagedIssuesHook(content string) (string, bool, error) {
	return removeManagedHookBlock(content, "# harnez:begin issues-index-lint", "# harnez:end issues-index-lint")
}

func removeManagedHookBlock(content, startMarker, endMarker string) (string, bool, error) {
	start := strings.Index(content, startMarker)
	if start < 0 {
		return content, false, nil
	}
	endRel := strings.Index(content[start:], endMarker)
	if endRel < 0 {
		return content, false, fmt.Errorf("managed issue-index hook block has no end marker")
	}
	end := start + endRel + len(endMarker)
	if end < len(content) && content[end] == '\n' {
		end++
	}
	return content[:start] + content[end:], true, nil
}

func containsExactLine(content, want string) bool {
	for _, line := range strings.Split(content, "\n") {
		if strings.TrimSpace(line) == want {
			return true
		}
	}
	return false
}

// RunInitAllWithVariant discovers eligible child project directories under parentDir
// (directories containing AGENTS.md or CLAUDE.md — the same eligibility rule
// ScanDocs uses) and runs RunInitWithVariant non-interactively against each one in turn.
// It refuses to operate directly on the user's home directory so a bare
// `harnez init --all ..` from a project one level under $HOME can never treat
// $HOME itself as a project container (see issue 068).
func RunInitAllWithVariant(parentDir string, cfg *Config, opts InitOptions) error {
	if parentDir == "" {
		return fmt.Errorf("parent directory is empty")
	}
	abs, err := filepath.Abs(parentDir)
	if err != nil {
		return fmt.Errorf("resolve parent directory: %w", err)
	}
	if home, herr := os.UserHomeDir(); herr == nil {
		if homeAbs, aerr := filepath.Abs(home); aerr == nil && abs == homeAbs {
			return fmt.Errorf("refusing to run init --all directly on the home directory %s; pass a project workspace directory instead", abs)
		}
	}
	entries, err := os.ReadDir(abs)
	if err != nil {
		return fmt.Errorf("read parent directory: %w", err)
	}
	var children []string
	for _, entry := range entries {
		child := filepath.Join(abs, entry.Name())
		info, statErr := os.Stat(child)
		if statErr != nil || !info.IsDir() || !hasAgentDoc(child) {
			continue
		}
		children = append(children, child)
	}
	sort.Strings(children)
	if len(children) == 0 {
		fmt.Printf("No eligible project directories found under %s\n", abs)
		return nil
	}
	childOpts := opts
	childOpts.AssumeYes = true
	childOpts.Force = false
	var errs []string
	for _, child := range children {
		fmt.Printf("== %s ==\n", filepath.Base(child))
		if err := RunInitWithVariant(child, cfg, childOpts); err != nil {
			fmt.Printf("  error: %v\n", err)
			errs = append(errs, fmt.Sprintf("%s: %v", child, err))
			continue
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("init --all encountered %d error(s):\n%s", len(errs), strings.Join(errs, "\n"))
	}
	return nil
}

func migrateLegacyMarkers(path string) (bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	content := string(data)
	if !strings.Contains(content, "<!-- claudeconfig:") && !strings.Contains(content, "# claudeconfig:") && !strings.Contains(content, "managed by claudeconfig") {
		return false, nil
	}
	newContent := strings.ReplaceAll(content, "<!-- claudeconfig:", "<!-- harnez:")
	newContent = strings.ReplaceAll(newContent, "# claudeconfig:", "# harnez:")
	newContent = strings.ReplaceAll(newContent, "managed by claudeconfig", "managed by harnez")
	if newContent == content {
		return false, nil
	}
	return true, os.WriteFile(path, []byte(newContent), 0o644)
}

// CheckProjectDrift checks for inconsistencies between a project's go.mod module name,
// git remote origin URL repository name, and directory name.
func CheckProjectDrift(dir string) []string {
	var warnings []string
	goModPath := filepath.Join(dir, "go.mod")
	absDir, err := filepath.Abs(dir)
	if err != nil {
		absDir = dir
	}
	dirBase := filepath.Base(absDir)

	var moduleBase string
	if data, err := os.ReadFile(goModPath); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "module ") {
				modPath := strings.TrimSpace(strings.TrimPrefix(line, "module"))
				parts := strings.Split(modPath, "/")
				if len(parts) > 0 {
					moduleBase = parts[len(parts)-1]
				}
				break
			}
		}
	}

	var repoBase string
	var remoteURL string
	if out, err := exec.Command("git", "-C", dir, "remote", "get-url", "origin").Output(); err == nil {
		remoteURL = strings.TrimSpace(string(out))
		if remoteURL != "" {
			trimmed := strings.TrimSuffix(remoteURL, ".git")
			parts := strings.Split(trimmed, "/")
			if len(parts) > 0 {
				repoBase = parts[len(parts)-1]
				if colon := strings.LastIndex(repoBase, ":"); colon >= 0 {
					repoBase = repoBase[colon+1:]
				}
			}
		}
	}

	if moduleBase != "" && repoBase != "" && !strings.EqualFold(moduleBase, repoBase) {
		warnings = append(warnings, fmt.Sprintf("go.mod module %q does not match git origin repository %q (%s)", moduleBase, repoBase, remoteURL))
	}
	if moduleBase != "" && dirBase != "" && !strings.EqualFold(moduleBase, dirBase) {
		warnings = append(warnings, fmt.Sprintf("go.mod module %q does not match directory name %q", moduleBase, dirBase))
	}
	if repoBase != "" && dirBase != "" && !strings.EqualFold(repoBase, dirBase) {
		warnings = append(warnings, fmt.Sprintf("directory name %q does not match git origin repository %q (%s)", dirBase, repoBase, remoteURL))
	}

	return warnings
}

func checkStaleHarnezSource(dir string, cfg *Config) error {
	if !isHarnezRepo(dir) {
		return nil
	}
	checkFile := func(source string) error {
		bundled, err := fs.ReadFile(cfg.FS, source)
		if err != nil {
			return nil
		}
		return staleEmbeddedDocError(dir, source, bundled)
	}
	if err := checkFile("config.yaml"); err != nil {
		return err
	}
	for _, name := range docNamesInOrder(cfg) {
		lang := cfg.AgentsMD.Languages[name]
		if lang.Source != "" {
			if err := checkFile(lang.Source); err != nil {
				return err
			}
		}
		if lang.LiteSource != "" {
			if err := checkFile(lang.LiteSource); err != nil {
				return err
			}
		}
	}
	return nil
}
