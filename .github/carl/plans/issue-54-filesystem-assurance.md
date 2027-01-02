# Issue 54 P0 Filesystem Assurance

## Plan metadata

- Issue: `#54`
- Status: P0 directory-rooted implementation in progress; native platform evidence remains open
- Scope: P0 reconciliation and full-confinement follow-up
- Baseline: architectural review commit `95b0b6f`

## Goal

Validate and improve repository mutation path safety for install, repair,
harness sync, reconcile and rollback/mutation paths without changing legacy
diagnostic exit semantics.

## Reconciliation matrix

| Finding | Status | Current evidence | Follow-up |
|---|---|---|---|
| P0 repository filesystem confinement | Incremental PR accepted; P0 requirement not satisfied | Shared `internal/pathsafe` validation and `os.Root`-mediated writes now cover install, repair, harness sync, reconcile, conversion, manifest/profile/selection/repo-map and registry writes. Policy validation is moving to `ResolveWithin` against the same open root; hard-link, special-file and mount-policy races and native-platform evidence remain outstanding | Keep P0 open; establish native-platform evidence and complete common-reference enforcement for all mutations/rollback; document residual JS/Plan 9 and external-enforcement requirements |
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

## PR 57 review reconciliation

- Root acquisition is documented as identity for the opened descendant tree,
  not proof that the repository root pathname or ancestors were trusted before
  acquisition. Privileged environments require external root/ancestor control.
- `WriteFile` combines ordinary policy validation with an already-open
  `os.Root`; it does not claim that hard-link, special-file or mount-policy
  races are fully mediated. Residual enforcement is external.
- Regressions include positive legitimate writes, deterministic outside-root
  symlink rejection, concurrent outside-root replacement evidence, manifest
  parent-symlink rejection, and registry rollback with one rooted handle.
- The concurrent stress assertion is supplementary only; it does not claim
  deterministic rooted-I/O rejection and is not used as the sole P0 evidence.
- Direct `os.Root.WriteFile` and positive legitimate-write controls verify the
  rooted I/O boundary independently of ordinary pathname validation.
- Native Linux/macOS/Windows evidence remains separate from local validation.

## P0 full-confinement follow-up

1. Use `os.OpenRoot`/`os.Root` directory handles for mutation writes on
   supported platforms, starting with install and registry transactions.
2. Replace ordinary post-validation `MkdirAll`/`WriteFile` call sequences with
   root-relative operations where they are in the mutation scope.
3. Apply the same root boundary to rollback and cleanup operations.
4. Add disposable fixtures that attempt concurrent symlink replacement and
   verify outside sentinels remain unchanged.
5. Re-run platform and compatibility checks; keep P0 open if platform APIs
   cannot establish the required property.

## Test strategy

- Direct path helper tests for valid, traversal, absolute and symlink cases.
- Install/repair/harness/reconcile and registry tests prove sentinels outside
  the repository remain untouched.
- Existing status/doctor tests prove legacy diagnostics remain unchanged.

## Risks

- Platform-specific symlink APIs and Windows path semantics may require skipped
  host-only tests with explicit reports.
- Directory-rooted I/O improves containment but native platform evidence and
  JS/Plan 9 limitations remain explicit; privileged
  environments need external enforcement.
