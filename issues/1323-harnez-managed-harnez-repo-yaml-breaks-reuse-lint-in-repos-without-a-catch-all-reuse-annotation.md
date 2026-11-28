# 1323 — Harnez-managed .harnez/repo.yaml breaks reuse lint in repos without a catch-all REUSE annotation

**Status**: Open
**Priority**: P2 (Medium)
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
