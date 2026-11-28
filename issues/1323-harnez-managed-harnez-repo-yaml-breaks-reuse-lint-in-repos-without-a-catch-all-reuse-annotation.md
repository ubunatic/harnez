# 1323 — Harnez-managed .harnez/repo.yaml breaks reuse lint in repos without a catch-all REUSE annotation

**Status**: Closed — init warns and names the REUSE annotation; SPDX header left to owner decision (e0a0eabb)
**Priority**: P1 (High)
**Severity**: Moderate
**Category**: Bug
**Related**: 329 (gate harnez release on REUSE compliance; related, not the same), 1324 (fleet run workflow)

---

## 1. Problem & Motivation
During the 2026-11-28 fleet update run, three repos failed their test/install gate because
`.harnez/repo.yaml` (harnez-managed) has no SPDX info and `reuse lint` flags it:
- pdf-doctor, spriteview, wayreel (failed the gate).
- psync and uman passed only because their `REUSE.toml` has a catch-all
  `[[annotations]] path = "**"`.

The run fixed it by hand: the catch-all was added to each failing repo's `REUSE.toml`. Every
repo that runs harnez init and uses REUSE hits this again.

## 2. Technical Specification / Findings
- Observed in the fleet run only; the spec does not record the reuse lint version or the exact
  lint output. Unverified: whether all three failures had the same lint message.
- Wanted: harnez (init, doctor, or whatever writes `.harnez/repo.yaml`) either writes an SPDX
  header into `.harnez/repo.yaml`, or checks that `REUSE.toml` covers `.harnez/**`.
- `harnez doctor` should flag the gap. Unverified: whether `harnez doctor` exists in this form.

## 3. Implementation & Verification Plan
- Pick one: SPDX header in the generated file, or a doctor check that `REUSE.toml` covers
  `.harnez/**`. Decision open.
- Verify on a repo without a catch-all annotation: `reuse lint` passes after `harnez init`, or
  `harnez doctor` names the missing annotation.
- Keep the change in the init/doctor path; add a test for the chosen behaviour.

## Note 2026-11-28 (fleet feedback collection): more evidence, priority raised to P1
Owner priority rule for the run: severe harnez and git-workflow issues are P1. Seven sessions hit this and it
blocked the test and install gate in three repos, so it is raised from P2.
- pdf-doctor: upd-pdf-doctor (60/61 compliant, `.harnez/repo.yaml` has no SPDX header, tracked since commit
  127236d "refresh managed files from harnez init"), upd-pdf-doctor-i, upd-pdf-doctor-s (fixed in a245e1f
  with the catch-all).
- spriteview: upd-spriteview (94/95, likely from refresh commit f6e8d39, unverified), upd-spriteview-i, upd-spriteview-s
  (fixed in 9855f6f, appended the catch-all block at the end of REUSE.toml).
- wayreel: upd-wayreel (311/312, likely from 1c49348, unverified), upd-wayreel-s (fixed in 8fa4630; `reuse lint` 312/312,
  mermaid.min.js kept MIT from its in-file header).
- Separate sandbox cause hiding it: `reuse lint` multiprocessing needs POSIX semaphores, which the taia sandbox
  denied without `--allow-write /dev/shm` (taia issue filed); workers saw that failure first.
- Unverified: that `harnez init` itself writes the file headerless (upd-pdf-doctor guess), so the failure would recur.

## Note 2026-11-28 (P1 cycle): detect-and-hint shipped; SPDX header is an owner decision
- Shipped the detect-and-hint option in the init path: `internal/claude/reuse_coverage.go`
  (`CheckReuseCoverage`), called from `internal/claude/init.go` after the drift check. In a REUSE repo
  (REUSE.toml or LICENSES/ present) whose `.harnez/repo.yaml` has no SPDX header and no REUSE.toml
  `[[annotations]]` path covering it (`**`, `.harnez/**`, `.harnez/repo.yaml`), init prints one warning
  with a ready-to-paste REUSE.toml block. It is a warning, not a failure. Any other glob counts as not
  covering. Tests: `internal/claude/reuse_coverage_test.go`.
- Checked read-only: `internal/repocfg` Set keeps a hand-written head comment (SPDX lines included);
  test `TestSetKeepsHandWrittenHeadComment` in `internal/repocfg/edit_test.go`.
- Acceptance "harnez names the missing annotation" is met by the warning. Closing on that basis.
- OWNER decision, not implemented: write an SPDX header into `.harnez/repo.yaml` in `writeRepoConfig`.
  It needs a copyright holder and license choice for other people's repos (harnez is public), so it
  stays open for the owner. Options: (a) keep the warning only; (b) stamp the header with a
  configured copyright and license (spec value, never a Go default). The warning already gives the
  owner the paste-ready block.

## Options 2026-11-28 (owner question, worker upd-harnez)
- (a) Keep the warning only. Status quo: `harnez` names the missing annotation and gives a paste-ready block.
- (b) Stamp an SPDX header into `.harnez/repo.yaml` with a copyright holder and license taken from spec
  config, never a Go default. Needs the owner's choice of holder and license for other people's repos.
- Recommendation: (a) until the owner picks a holder and license; (b) is a small change once they do.
- Not decided by the worker. Stays Open.
