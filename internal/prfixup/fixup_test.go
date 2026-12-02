package prfixup

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"ubunatic.com/harnez/internal/prwait"
)

// indexTable is the canonical issues/README.md skeleton that index.UpdateIssuesReadme accepts.
const indexTable = "# Issues\n\n| # | File | Title | Status |\n|---|------|-------|--------|\n"

var testTarget = prwait.Target{Owner: "owner", Repo: "repo", Number: 7}

// branchPR is an open PR from branch feature of the target repository.
func branchPR(sha string) prwait.PullInfo {
	return prwait.PullInfo{
		Number: 7,
		Head: prwait.PullRef{
			Ref:   "feature",
			Label: "owner:feature",
			SHA:   sha,
			Repo:  prwait.PullRepo{FullName: "owner/repo"},
		},
	}
}

// agitPR is an AGit PR opened by pusher from topic (Forgejo flow 1).
func agitPR(label string) prwait.PullInfo {
	return prwait.PullInfo{Number: 7, Flow: 1, Head: prwait.PullRef{Label: label}}
}

func TestPushDest(t *testing.T) {
	tests := []struct {
		name    string
		info    prwait.PullInfo
		base    string
		want    string
		wantErr string
	}{
		{name: "agit topic", info: agitPR("pusher/topic"), base: "main", want: "refs/for/main/topic"},
		{name: "agit topic on release base", info: agitPR("pusher/topic"), base: "release", want: "refs/for/release/topic"},
		{name: "agit label without topic falls back to ref", info: agitPR("pusher/"), base: "main", wantErr: "cannot tell where PR 7"},
		{name: "same-repo branch", info: branchPR("abc"), base: "main", want: "refs/heads/feature"},
		{
			name:    "empty head ref",
			info:    prwait.PullInfo{Number: 7, Head: prwait.PullRef{Ref: "", SHA: "abc", Repo: prwait.PullRepo{FullName: "owner/repo"}}},
			base:    "main",
			wantErr: "cannot tell where PR 7",
		},
		{
			name:    "refs/ prefixed head ref",
			info:    prwait.PullInfo{Number: 7, Head: prwait.PullRef{Ref: "refs/pull/7/head", Repo: prwait.PullRepo{FullName: "owner/repo"}}},
			base:    "main",
			wantErr: "cannot tell where PR 7",
		},
		{
			name: "fork head",
			info: func() prwait.PullInfo {
				pr := branchPR("abc")
				pr.Head.Repo.FullName = "someone/repo"
				return pr
			}(),
			base:    "main",
			wantErr: "not of owner/repo",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := PushDest(testTarget, tc.info, tc.base)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("err = %v, want one containing %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("PushDest = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestOutside(t *testing.T) {
	tests := []struct {
		name  string
		files []string
		want  []string
	}{
		{name: "nil input", files: nil, want: nil},
		{name: "only generated indexes", files: []string{"issues/README.md", "issues/BACKLOG.md", "issues/CLOSED.md", "docs/README.md"}, want: nil},
		{name: "one other file", files: []string{"issues/README.md", "internal/x.go"}, want: []string{"internal/x.go"}},
		{name: "generated name in another dir", files: []string{"other/docs/README.md"}, want: []string{"other/docs/README.md"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := outside(tc.files); !slices.Equal(got, tc.want) {
				t.Errorf("outside(%v) = %v, want %v", tc.files, got, tc.want)
			}
		})
	}
}

func TestPushedPR(t *testing.T) {
	tests := []struct {
		name   string
		out    string
		wantN  int
		wantOK bool
	}{
		{name: "git push report", out: " * [new ref]  HEAD -> refs/pull/205/head", wantN: 205, wantOK: true},
		{name: "report with leading lines", out: "remote: ok\nTo host:o/r\n   abc..def  HEAD -> refs/pull/3/head", wantN: 3, wantOK: true},
		{name: "branch ref only", out: "To host:o/r\n   abc..def  HEAD -> refs/heads/feature", wantOK: false},
		{name: "empty output", out: "", wantOK: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			n, ok := pushedPR(tc.out)
			if ok != tc.wantOK || n != tc.wantN {
				t.Errorf("pushedPR = (%d, %v), want (%d, %v)", n, ok, tc.wantN, tc.wantOK)
			}
		})
	}
}

// TestFixupRefusesBeforeGit covers the early exits of Fixup. Each one returns before any git
// command runs, so the request needs no repository.
func TestFixupRefusesBeforeGit(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(r *prwait.FixupRequest)
		wantErr string
	}{
		{
			name: "fork head",
			mutate: func(r *prwait.FixupRequest) {
				r.Info.Head.Repo.FullName = "someone/repo"
			},
			wantErr: "not of owner/repo",
		},
		{
			name: "file outside the generated indexes",
			mutate: func(r *prwait.FixupRequest) {
				r.Files = []string{"issues/README.md", "internal/x.go"}
			},
			wantErr: "conflicts outside the generated indexes: internal/x.go",
		},
		{
			name: "forge reports no head commit",
			mutate: func(r *prwait.FixupRequest) {
				r.Info.Head.SHA = ""
			},
			wantErr: "no head commit for PR 7",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := prwait.FixupRequest{
				Target: testTarget,
				Info:   branchPR("abc123"),
				Dir:    t.TempDir(),
				Remote: "origin",
				Base:   "main",
				Files:  []string{"issues/README.md"},
			}
			tc.mutate(&req)
			res, err := Fixer{}.Fixup(req)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("err = %v, want one containing %q", err, tc.wantErr)
			}
			if res.Head != "" || res.Dest != "" {
				t.Errorf("result on error = %+v, want zero value", res)
			}
		})
	}
}

// fixture is a bare remote with main and feature, and a clone checked out on feature.
// The base commit is pushed before the clone, so origin/main already holds it.
type fixture struct {
	remote  string
	local   string
	headSHA string
}

func requireGit(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("git-backed fixup test skipped in short mode")
	}
}

// newFixture builds the history in t.TempDir(): an ancestor commit on main, a head commit on
// feature, and a base commit on main after it. Nothing leaves the machine.
func newFixture(t *testing.T, ancestor, base, head map[string]string) fixture {
	t.Helper()
	requireGit(t)
	root := t.TempDir()
	seed := filepath.Join(root, "seed")
	remote := filepath.Join(root, "remote.git")
	local := filepath.Join(root, "local")

	gitRun(t, root, "init", "-q", "-b", "main", seed)
	writeAndCommit(t, seed, ancestor, "ancestor")
	gitRun(t, root, "init", "-q", "--bare", "-b", "main", remote)
	gitRun(t, seed, "remote", "add", "origin", remote)
	gitRun(t, seed, "push", "-q", "origin", "main")

	gitRun(t, seed, "checkout", "-q", "-b", "feature")
	writeAndCommit(t, seed, head, "head")
	gitRun(t, seed, "push", "-q", "origin", "feature")
	headSHA := gitRun(t, seed, "rev-parse", "HEAD")

	gitRun(t, seed, "checkout", "-q", "main")
	writeAndCommit(t, seed, base, "base")
	gitRun(t, seed, "push", "-q", "origin", "main")

	gitRun(t, root, "clone", "-q", remote, local)
	gitRun(t, local, "checkout", "-q", "feature")
	return fixture{remote: remote, local: local, headSHA: headSHA}
}

func writeAndCommit(t *testing.T, dir string, files map[string]string, msg string) {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gitRun(t, dir, "add", "-A")
	gitRun(t, dir, "commit", "-q", "--allow-empty", "-m", msg)
}

func gitRun(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

// TestFixupPushesMergeToPRHead is the success path: base merges cleanly, the merge commit is
// pushed to the PR's branch on the remote, and the caller's checkout is left alone.
func TestFixupPushesMergeToPRHead(t *testing.T) {
	f := newFixture(t,
		map[string]string{"a.txt": "1\n"},
		map[string]string{"other.txt": "x\n"},
		map[string]string{"feature.txt": "y\n"},
	)
	localHead := gitRun(t, f.local, "rev-parse", "HEAD")

	res, err := Fixer{}.Fixup(prwait.FixupRequest{
		Target: testTarget,
		Info:   branchPR(f.headSHA),
		Dir:    f.local,
		Remote: "origin",
		Base:   "main",
	})
	if err != nil {
		t.Fatalf("Fixup: %v", err)
	}

	if res.Dest != "refs/heads/feature" {
		t.Errorf("Dest = %q, want refs/heads/feature", res.Dest)
	}
	pushed := gitRun(t, f.remote, "rev-parse", "refs/heads/feature")
	if res.Head != pushed {
		t.Errorf("Head = %s, remote feature = %s", res.Head, pushed)
	}
	if pushed == f.headSHA {
		t.Errorf("remote feature did not move from the PR head %s", f.headSHA)
	}
	parents := strings.Fields(gitRun(t, f.remote, "rev-list", "--parents", "-n1", "refs/heads/feature"))
	if len(parents) != 3 {
		t.Errorf("pushed commit %v has %d parents, want a merge with 2", parents, len(parents)-1)
	}
	gitRun(t, f.remote, "cat-file", "-e", "refs/heads/feature:other.txt")
	if len(res.Regenerated) != 0 {
		t.Errorf("Regenerated = %v, want none for a clean merge", res.Regenerated)
	}
	if got := gitRun(t, f.local, "rev-parse", "HEAD"); got != localHead {
		t.Errorf("caller checkout moved from %s to %s", localHead, got)
	}
	if _, err := os.Stat(filepath.Join(f.local, "other.txt")); !os.IsNotExist(err) {
		t.Errorf("caller working tree gained other.txt (stat err %v)", err)
	}
}

// TestMergeAndRegenerate calls the merge step on a checkout of the PR head.
func TestMergeAndRegenerate(t *testing.T) {
	tests := []struct {
		name      string
		ancestor  map[string]string
		base      map[string]string
		head      map[string]string
		files     []string
		baseRef   string
		wantRegen []string
		wantErr   string
		check     func(t *testing.T, local string)
	}{
		{
			name:     "clean merge needs no regeneration",
			ancestor: map[string]string{"a.txt": "1\n"},
			base:     map[string]string{"other.txt": "x\n"},
			head:     map[string]string{"feature.txt": "y\n"},
			baseRef:  "origin/main",
			check: func(t *testing.T, local string) {
				if _, err := os.Stat(filepath.Join(local, "other.txt")); err != nil {
					t.Errorf("base file not merged: %v", err)
				}
			},
		},
		{
			name:      "conflict in a generated index takes the base side and regenerates it",
			ancestor:  map[string]string{"issues/README.md": indexTable},
			base:      map[string]string{"issues/README.md": indexTable + "Base note\n"},
			head:      map[string]string{"issues/README.md": indexTable + "Head note\n"},
			files:     []string{"issues/README.md"},
			baseRef:   "origin/main",
			wantRegen: []string{"issues/README.md"},
			check: func(t *testing.T, local string) {
				data, err := os.ReadFile(filepath.Join(local, "issues/README.md"))
				if err != nil {
					t.Fatal(err)
				}
				text := string(data)
				if !strings.Contains(text, "Base note") || strings.Contains(text, "Head note") {
					t.Errorf("README kept the wrong side:\n%s", text)
				}
				if strings.Contains(text, "<<<<<<< ") {
					t.Errorf("README still has conflict markers:\n%s", text)
				}
			},
		},
		{
			name:     "conflict outside the generated indexes is refused",
			ancestor: map[string]string{"shared.txt": "base\n"},
			base:     map[string]string{"shared.txt": "main side\n"},
			head:     map[string]string{"shared.txt": "head side\n"},
			baseRef:  "origin/main",
			wantErr:  "conflicts outside the generated indexes: shared.txt",
		},
		{
			name:     "unknown base ref fails the merge",
			ancestor: map[string]string{"a.txt": "1\n"},
			base:     map[string]string{"other.txt": "x\n"},
			head:     map[string]string{"feature.txt": "y\n"},
			baseRef:  "origin/nope",
			wantErr:  "merge origin/nope",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t, tc.ancestor, tc.base, tc.head)
			got, err := mergeAndRegenerate(f.local, tc.baseRef, tc.files)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("err = %v, want one containing %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("mergeAndRegenerate: %v", err)
			}
			if !slices.Equal(got, tc.wantRegen) {
				t.Errorf("regenerated = %v, want %v", got, tc.wantRegen)
			}
			if tc.check != nil {
				tc.check(t, f.local)
			}
		})
	}
}
