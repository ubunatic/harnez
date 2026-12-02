# 1342 — Confined taia sessions: GUI-launched shells (foot to zsh) hit compinit permission noise

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Bug
**Related**: [taia #461](https://codeberg.org/harnez/taia/issues/461) (the taia-side ticket for the same report), [taia #383](https://codeberg.org/harnez/taia/issues/383), #1280, #1332

---

## 1. Problem & Motivation
GUI apps opened from a confined taia session inherit its sandbox. When such an app starts a shell, the shell prints warnings that look like taia or harnez failures, and users cannot tell which tools still work. Example: opening `splitty` in `foot` from a confined session starts `zsh` twice, and both starts print oh-my-zsh `compinit` warnings:

```
compinit:488: permission denied: ~/.zcompdump
compdump:36: permission denied: ~/.zcompdump.X600.<pid>
compdump:37: no such file or directory:
...
compdump:136: parameter _d_fd does not contain a file descriptor
mv: cannot stat ~/.zcompdump.X600.<pid>: No such file or directory
_omz_compdump_has_metadata:3: permission denied: ~/.zcompdump-X600-5.9
rm: cannot remove ~/.zcompdump-X600-5.9: Permission denied
```

Likely cause, to verify: the child shell sees `$HOME` but cannot write to it, so each compdump write is denied. The taia side of the report is tracked in taia #461. This ticket tracks the harnez side: harnez's spawned tools and docs under confined sessions should detect which tools work and which do not, and apply best-effort env redirects.

## 2. Technical Specification / Findings
- Candidate env switches, all unverified: point `ZSH_COMPDUMP` or `ZDOTDIR` at a writable path under the session tmp; use `skip_global_compinit` or `compinit -u -d <path>`; keep `TMPDIR` and `TMPPREFIX` on the session tmp (see taia `docs/Security.md`, the TMPDIR paragraph).
- Prior related forge tickets in taia: #263 (zsh heredocs in the sandbox, TMPPREFIX), #387 (shell writes outside the sandbox). Check that any fix does not undo them.
- Denials should name the grant that would allow the write, in line with the grant-naming want in taia's install-profile draft.

## 3. Implementation & Verification Plan
- Reproduce the compinit warnings in a confined `foot` launched from a confined session.
- Canary each candidate env switch on its own and record which one removes the warnings.
- Goal: a confined `zsh` starts without `compinit` warnings, unconfined behaviour is unchanged, and a tool that cannot work confined fails with one clear message. Stop and report when blocked on a user decision or a denied permission.
