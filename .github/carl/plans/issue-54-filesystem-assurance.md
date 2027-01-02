# Issue 54 P0 Filesystem Assurance

## Plan metadata

- Issue: `#54`
- Status: incremental P0 slice complete; full P0 remains open
- Scope: first P0/P1 assurance slice
- Baseline: architectural review commit `95b0b6f`

## Goal

Validate and improve repository mutation path safety for install, repair,
harness sync, reconcile and rollback/mutation paths without changing legacy
diagnostic exit semantics.

## Reconciliation matrix

| Finding | Status | Current evidence | Follow-up |
|---|---|---|---|
| P0 repository filesystem confinement | Incremental hardening addressed; full concurrent confinement open | Shared `internal/pathsafe` validation now guards install, repair, harness sync, reconcile, conversion, manifest/profile/selection/repo-map and registry writes; relative-root, traversal, symlink, hard-link and special-target tests cover the incremental slice | Evaluate directory-rooted I/O with `os.Root` or equivalent across validation and rollback paths; test platform semantics; keep P0 open until concurrent replacement is established |
| P1 README/VISION/GLOSSARY/CLI/architecture claims | Outstanding | Documentation already distinguishes some detection and policy semantics, but issue-wide claims need a current evidence pass | Update only confirmed claim drift |
| P1 inventory completeness and strict machine-readable checks | Outstanding | Runtime manifest and status/doctor/repair inventory code exist; strict opt-in semantics still need audit | Add only after P0 slice |
| P1 pack/native hydration parity | Outstanding | Deterministic compose, explain and native loaders exist; parity evidence remains harness-specific | Add empirical or fixture parity tests |
| P1 state versus authority and trust boundaries | Outstanding/partially addressed | Trust-boundary extension and loader guidance exist; external enforcement remains non-goal | Preserve and document limitations |
| P2 tool tiers versus mutation/disclosure/execution | Outstanding/partially addressed | Tool policy defines mutation tiers but not disclosure/execution impact in the final assurance matrix | Clarify docs |
| P2 memory provenance | Outstanding | Memory has no uniform source/revision/evidence schema | Ordinary prose, not verbose schema |
| P2 pack integrity versus authenticity | Outstanding/partially addressed | Registry digest and provenance checks exist; no publisher authenticity claim | Clarify docs |
| Research bounded prompt/harness comparison | Deferred | No empirical supported-harness/model matrix is established | No invented results |

## Affected files

- `internal/pathsafe/**`
- install, repair, harness sync, reconcile and registry mutation call sites
- focused unit tests
- this plan and the active PR contract
- `ARCHITECTURE.md`, `CLI.md`, `README.md`, `ROADMAP.md` only if they need
  confirmed claim corrections

## Step-by-step changes

1. Add a shared repository-root path resolver that rejects absolute, traversal,
   backslash and symlinked components.
2. Apply it to managed-artefact and adapter mutations and registry transactions.
3. Add harmless disposable-fixture tests for traversal and symlink sentinels.
4. Run focused tests and repository-wide checks.
5. Reconcile the matrix and durable docs.

## Test strategy

- Direct path helper tests for valid, traversal, absolute and symlink cases.
- Install/repair/harness/reconcile and registry tests prove sentinels outside
  the repository remain untouched.
- Existing status/doctor tests prove legacy diagnostics remain unchanged.

## Risks

- Platform-specific symlink APIs and Windows path semantics may require skipped
  host-only tests with explicit reports.
- A confinement helper cannot prove no TOCTOU replacement; privileged
  environments need external enforcement.
