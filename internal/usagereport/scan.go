package usagereport

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"ubunatic.com/harnez/internal/subagent"
)

// SessionMeta holds non-text metadata for one scanned Claude session.
type SessionMeta struct {
	Session           string
	Source            string
	Project           string
	Name              string
	CompactionMarkers []time.Time
	hasCustomTitle    bool
	hasCwdProject     bool
	compactionSeen    map[int64]bool
}

// ScanCalls reads every Claude session transcript under projectsDir
// (<cwd dir>/<session>.jsonl and <cwd dir>/<session>/subagents/*.jsonl) and
// returns one call per message id. A message repeated across files (the
// sidechain copy in a nested file) counts once, with its largest output. The
// session is the UUID directory or file name, so nested sidechains belong to
// their parent session. Only file names and the usage fields are used. A
// missing directory means no calls. A transcript last modified before since
// cannot hold a call in range, so it is not read (a zero since reads all). A
// transcript the parser cannot scan is an error.
func ScanCalls(projectsDir string, since time.Time) ([]Call, error) {
	if _, err := os.Stat(projectsDir); os.IsNotExist(err) {
		return nil, nil
	}
	best := map[string]Call{}
	var order []string
	if _, err := walkProjectsDir(projectsDir, "", since, nil, best, &order, nil); err != nil {
		return nil, err
	}
	return collectOrderedCalls(best, order), nil
}

// ScanDirs reads Claude session transcripts across multiple Claude config
// directories in list order, scanning <dir>/projects in each. A session ID
// claimed by an earlier directory is skipped in later directories; within the
// winning directory, nested subagent files still merge by MessageID. Missing or
// unreadable directories are skipped with a warning note, not an error.
func ScanDirs(dirs []string, since time.Time) ([]Call, []string, error) {
	calls, _, warnings, err := ScanDirsWithMeta(dirs, since)
	return calls, warnings, err
}

// ScanDirsWithMeta behaves like ScanDirs and also returns non-text session
// metadata (project, name, compaction timestamps) keyed by session ID.
func ScanDirsWithMeta(dirs []string, since time.Time) ([]Call, map[string]SessionMeta, []string, error) {
	home, _ := os.UserHomeDir()
	claimed := map[string]bool{}
	best := map[string]Call{}
	metas := map[string]SessionMeta{}
	var order []string
	var warnings []string

	for _, dir := range dirs {
		source := contractHome(dir, home)
		projectsDir := filepath.Join(dir, "projects")
		if _, err := os.ReadDir(projectsDir); err != nil {
			warnings = append(warnings, fmt.Sprintf("skipped %s: %v", source, err))
			continue
		}
		seenInDir, err := walkProjectsDir(projectsDir, source, since, claimed, best, &order, metas)
		if err != nil {
			return nil, nil, warnings, err
		}
		for s := range seenInDir {
			claimed[s] = true
		}
	}
	for id, m := range metas {
		if m.Name == "" {
			if len(id) > 8 {
				m.Name = id[:8]
			} else {
				m.Name = id
			}
		}
		sort.Slice(m.CompactionMarkers, func(i, j int) bool {
			return m.CompactionMarkers[i].Before(m.CompactionMarkers[j])
		})
		metas[id] = m
	}
	return collectOrderedCalls(best, order), metas, warnings, nil
}

func contractHome(dir, home string) string {
	clean := filepath.Clean(dir)
	if home == "" {
		return clean
	}
	home = filepath.Clean(home)
	if clean == home {
		return "~"
	}
	if strings.HasPrefix(clean, home+string(filepath.Separator)) {
		return "~/" + filepath.ToSlash(clean[len(home)+1:])
	}
	return clean
}

func collectOrderedCalls(best map[string]Call, order []string) []Call {
	calls := make([]Call, 0, len(order))
	for _, id := range order {
		calls = append(calls, best[id])
	}
	return calls
}

func walkProjectsDir(projectsDir, source string, since time.Time, claimed map[string]bool, best map[string]Call, order *[]string, metas map[string]SessionMeta) (map[string]bool, error) {
	seenInDir := map[string]bool{}
	err := filepath.WalkDir(projectsDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".jsonl") {
			return nil
		}
		rel, err := filepath.Rel(projectsDir, path)
		if err != nil {
			return err
		}
		parts := strings.Split(filepath.ToSlash(rel), "/")
		if len(parts) < 2 {
			return nil
		}
		projectDir := parts[0]
		session := parts[1]
		if len(parts) == 2 {
			session = strings.TrimSuffix(parts[1], ".jsonl")
		}
		if claimed != nil && claimed[session] {
			return nil
		}
		if !since.IsZero() {
			info, err := d.Info()
			if err != nil {
				return err
			}
			if info.ModTime().Before(since) {
				return nil
			}
		}
		seenInDir[session] = true
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		parsed, fileMeta, err := subagent.ParseClaudeTranscript(data)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if metas != nil {
			mergeSessionMeta(metas, session, source, projectDir, fileMeta)
		}
		for _, c := range parsed {
			call := Call{Session: session, Source: source, MessageID: c.MessageID, At: c.At, Usage: c.Usage}
			cur, seen := best[c.MessageID]
			if !seen {
				*order = append(*order, c.MessageID)
				best[c.MessageID] = call
			} else if call.Usage.Output > cur.Usage.Output {
				best[c.MessageID] = call
			}
		}
		return nil
	})
	return seenInDir, err
}

func mergeSessionMeta(metas map[string]SessionMeta, session, source, projectDir string, fileMeta subagent.ClaudeTranscriptMeta) {
	m := metas[session]
	m.Session = session
	if m.Source == "" {
		m.Source = source
	}
	if fileMeta.Cwd != "" && !m.hasCwdProject {
		base := filepath.Base(filepath.Clean(fileMeta.Cwd))
		if base != "" && base != "." && base != string(filepath.Separator) {
			m.Project = base
			m.hasCwdProject = true
		}
	}
	if m.Project == "" {
		m.Project = projectDir
	}
	if fileMeta.CustomTitle != "" {
		m.Name = fileMeta.CustomTitle
		m.hasCustomTitle = true
	} else if !m.hasCustomTitle && m.Name == "" && fileMeta.Slug != "" {
		m.Name = fileMeta.Slug
	}
	if len(fileMeta.CompactionMarkers) > 0 {
		if m.compactionSeen == nil {
			m.compactionSeen = map[int64]bool{}
		}
		for _, t := range fileMeta.CompactionMarkers {
			ns := t.UnixNano()
			if !m.compactionSeen[ns] {
				m.compactionSeen[ns] = true
				m.CompactionMarkers = append(m.CompactionMarkers, t.UTC())
			}
		}
	}
	metas[session] = m
}
