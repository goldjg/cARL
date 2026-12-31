<!-- version: 1.7.2 -->

![](cARL.png)

# cARL — Cognitive Agent Runtime Layer

> **"cARL remembers why you made that decision three months ago, because neither you nor your coding agent will."**

---

## What is cARL?

Your coding agent was asked to fix one bug. It added three dependencies and
rewrote authentication. The next session forgot why you rejected that
architecture six weeks ago.

cARL gives coding agents repository-specific engineering rules, durable memory
and a defined task scope. The CLI installs those files into your repository
so you can review them in Git and use them across agent sessions and models.

cARL guides agents; it does not sandbox them, enforce every instruction or
replace code review. Keep your existing access controls and approval gates.

## Start here

Install the CLI from [GitHub Releases](https://github.com/goldjg/cARL/releases/latest),
[Homebrew](#homebrew-macos--linux), or [WinGet](#winget-windows).

**New to cARL? Start with [cARL for absolute beginners](GETTING_STARTED.md).**
The walkthrough compares the same task in two fresh agent sessions, then shows
how to check the result. It requires no application code or real repository.

If you just want to check the installation, run this in a Linux or macOS
terminal. It creates a fresh temporary repository and stops on failure:

```sh
demo=$(mktemp -d "${TMPDIR:-/tmp}/carl-demo.XXXXXX") &&
  cd "$demo" && git init && carl init && carl doctor && carl status && pwd
```

Look for `Status: Healthy`. In a fresh supported coding-agent session, open
the printed disposable folder and check which cARL files the agent reads.
The [beginner guide](GETTING_STARTED.md) includes the Windows PowerShell steps,
a memory experiment and cleanup guidance. Healthy installation means file
checks passed; it does not prove model adherence.

If a real repository already contains cARL files but no
`.github/carl/runtime.json`, use `carl init --adopt` to preserve them.
Ordinary `init` stops on a collision. See the
[detailed quick start](#quick-start-cli) for verification, repair and migration.

GitHub Copilot, Claude Code, Codex and Antigravity have production-validated
adapters. Antigravity needed no adapter changes. Cursor has a working
generation and sync path but awaits native-harness validation.

<details>
<summary>Release, build and harness status</summary>

[![Release](https://img.shields.io/github/v/release/goldjg/cARL)](https://github.com/goldjg/cARL/releases/latest)
[![Go Version](https://img.shields.io/github/go-mod/go-version/goldjg/cARL)](go.mod)
[![Release Workflow](https://img.shields.io/github/actions/workflow/status/goldjg/cARL/release.yml?label=release)](https://github.com/goldjg/cARL/actions/workflows/release.yml)
[![GoReleaser Check](https://img.shields.io/github/actions/workflow/status/goldjg/cARL/goreleaser-check.yml?label=goreleaser%20check)](https://github.com/goldjg/cARL/actions/workflows/goreleaser-check.yml)
[![License: MIT](https://img.shields.io/github/license/goldjg/cARL)](LICENSE)
[![JFrog Boost: v0.14.4+ compatible](https://img.shields.io/badge/JFrog%20Boost-v0.14.4%2B%20compatible-blue)](https://github.com/jfrog/boost)

[![GitHub Copilot: production](https://img.shields.io/badge/GitHub%20Copilot-production-brightgreen)](CLI.md#carl-harness-list)
[![Claude Code: production](https://img.shields.io/badge/Claude%20Code-production-brightgreen)](CLI.md#carl-harness-list)
[![Codex: production](https://img.shields.io/badge/Codex-production-brightgreen)](CLI.md#carl-harness-list)
[![Cursor: theoretical](https://img.shields.io/badge/Cursor-theoretical-lightgrey)](CLI.md#carl-harness-list)
[![Antigravity: production](https://img.shields.io/badge/Antigravity-production-brightgreen)](CLI.md#carl-harness-list)

</details>

## The Problem cARL Solves

| When an agent… | Where cARL records the guidance |
|---|---|
| Forgets architecture decisions | `.github/carl/memory.md` |
| Ignores engineering standards | Modular instruction packs |
| Drifts out of scope | Active PR contract |
| Uses tools beyond the intended scope | Tiered tool policy |
| Spends too much or too little effort reasoning | Minimum sufficient reasoning depth |
| Loses task context on reset | Committed plans in `.github/carl/plans/` |
| Cannot explain which policy is active | `carl explain` and `carl trace` |

The shared loader directs the agent to load the effective instructions before
work. The CLI can check files and policy composition; neither file presence nor
a healthy status proves that the model followed the instructions.

## How cARL Differs from ADRs

An ADR records a decision and its rationale for people. cARL makes the
constraints that follow from decisions available to an agent before it plans
or executes a task. Keep your ADRs and link to them from durable memory.
Validation and review are still needed to establish adherence.

## How cARL Differs from Prompt Engineering

Commit repeated instructions and task contracts to the repository instead of
retyping them in each chat. Git records the changes, and new sessions or
different supported harnesses can load the same files. This reduces repeated
steering; it does not guarantee the agent reads or remembers every rule.

## How cARL Differs from Agent Frameworks

Agent frameworks such as LangChain, AutoGen and CrewAI orchestrate models and
tools. cARL provides repository-local, language-agnostic governance for coding
agents in their existing harness. It neither orchestrates agents nor executes
their actions. The self-contained CLI installs and inspects governance, and
the agent does not need a running cARL service.

See [Architecture](ARCHITECTURE.md) for the loader, pack composition and
governance state; [Compatibility](COMPATIBILITY.md) for the stable 1.x
contract; and [CLI reference](CLI.md) for command details.

## JFrog Boost compatibility

cARL supports JFrog Boost v0.14.4+ when `.github/carl/**` is excluded from
Boost file optimisation. Path-ignore support is available from JFrog Boost
v0.14.4 onward. See the [JFrog Boost repository](https://github.com/jfrog/boost)
and [JFrog Boost documentation](https://boost.jfrog.com/) for Boost setup and
its other capabilities.

cARL defines governance and policy; Boost optimises agent context and tool
output, helping reduce token and context use through capabilities such as CLI
filtering and file optimisation. The `.github/carl/**` directory contains
cARL's canonical governance and control-plane artefacts. They must remain
authoritative and must not be rewritten or transformed by a context
optimisation layer. Harness adapters, including
`.github/copilot-instructions.md`, `CLAUDE.md`, `AGENTS.md`,
`.cursor/rules/carl.mdc`, and `.agents/rules/carl.md`, are projections/loaders,
not the canonical source of governance truth. Excluding `.github/carl/**`
creates a clear ownership boundary: cARL owns its governance artefacts, while
Boost can continue optimising the rest of the repository.

You do **not** need to disable JFrog Boost globally. Configure the path ignore
in `~/.boost/config.toml`:

```toml
[feature_flags."boost-path-ignore"]
user = true

[ignore]
optimize = [
  ".github/carl/**"
]
```

File optimisation itself can remain enabled:

```toml
[feature_flags."boost-files-optimization"]
user = true
```

Boost path matching is repo-relative, so `.github/carl/**` protects the
canonical cARL directory in each repository while leaving the rest of each
repository available for optimisation. You can continue to use Boost's normal
CLI filtering, file optimisation, MCP optimisation, code indexing, and other
capabilities.

From inside a cARL-enabled repository, run `boost doctor` to verify the
effective configuration. The output should include concepts like:

```text
Path ignore ([ignore] optimize)
-----------------------------
repo root: /path/to/repo
  optimize: .github/carl/**

Feature flags (effective)
---------------------------
boost-files-optimization: true
boost-path-ignore: true
```

This is an optional interoperability configuration, not a runtime dependency:
cARL does not depend on JFrog Boost, and Boost is not part of cARL's trust
boundary or policy engine.

---

## Repository Structure

```
.github/
├── copilot-instructions.md          # Root operating model — loaded by Copilot automatically
├── carl/
│   ├── memory.md                    # Durable architectural truth cache
│   ├── current-pr-contract.md          # Active PR contract (populate before each PR)
│   ├── current-pr-contract.template.md # Blank template — copy to current-pr-contract.md
│   ├── packs.json                      # User-owned repository pack selection (when configured)
│   ├── profiles.example.json           # Inactive, cloneable complete-pack profile baseline
│   ├── profiles.json                   # User-owned named profiles and active role/task context (when configured)
│   ├── registries.json                 # Explicit pack registry locations (when configured)
│   ├── installed-packs.json            # Verified registry-pack provenance (when installed)
│   ├── invariants.yml               # Machine-readable governance invariants
│   ├── trust-boundaries.md          # Trust boundary definitions and crossing rules
│   ├── tool-policy.yml              # Tool permission tier policy (Tier 0/1/2)
│   ├── plans/
│   │   ├── README.md                # Prompt-as-code guidance for substantial tasks
│   │   └── plan-template.md         # Reusable cARL planning contract template
│   ├── repo-map.json                # Generated inventory and cognitive repository graph
│   └── repo-map.example.json        # Example graph schema for fast orientation
└── instructions/
    ├── core/
    │   ├── baseline.instructions.md
    │   ├── security.instructions.md
    │   ├── dependency.instructions.md
    │   ├── identity.instructions.md
    │   ├── carl.instructions.md              # cARLv2 cognition governance phase model
    │   ├── cognition-governance.instructions.md
    │   ├── tool-permission-tiers.instructions.md
    │   ├── memory-cache.instructions.md
    │   └── pr-contract.instructions.md
    ├── languages/
    │   ├── go.instructions.md
    │   ├── python.instructions.md
    │   ├── typescript.instructions.md
    │   ├── javascript.instructions.md
    │   ├── terraform.instructions.md
    │   ├── powershell.instructions.md
    │   └── html.instructions.md
    ├── platform/
    │   ├── cicd.instructions.md
    │   ├── docker.instructions.md
    │   └── kubernetes.instructions.md
    └── cloud/
        ├── azure.instructions.md
        ├── entra.instructions.md
        ├── microsoft-graph.instructions.md
        ├── gcp.instructions.md
        └── netlify.instructions.md

README.md
VISION.md
ARCHITECTURE.md
ROADMAP.md
GLOSSARY.md
CLI.md
```

---

## How It Works

1. A harness adapter loads `.github/copilot-instructions.md`, the shared cARL
   adapter loader, at the start of an agent session.
2. The loader hydrates the root operating model: plan-first discipline,
   security constraints, and cognition governance.
3. Individual packs under `.github/instructions/` provide focused guidance
   per language, platform, or cloud provider.
4. `.github/carl/` contains durable governance artefacts: memory cache, PR
   contract, invariants, trust boundaries, and plans.
5. `carl map` generates a schema-versioned cognitive graph of components,
   artefacts, repository-local Go dependencies, direct change impact,
   trust-boundary classifications, policy attachment points, and evidence
   coverage. It does not guess owners, runtime data flows, or active policy.

`carl harness status` can prove only that an adapter entrypoint is present and
that its managed files match embedded canonical sources. That local evidence
does not prove that a native harness loaded or obeyed governance.

---

## Quick Start (CLI)

The CLI manages the repository-local runtime. It has no mandatory network dependency; configured remote pack registries are opt-in.

### 1. Install the CLI

#### Download a release archive (Linux / macOS)

Choose the archive for your operating system and CPU from the
[latest release](https://github.com/goldjg/cARL/releases/latest). Download its
`checksums.txt` and verify the archive before extracting or installing it.
See [Distribution: direct download](DISTRIBUTION.md#direct-download-linuxmacos)
for commands, including Linux ARM64 and Windows.

#### WinGet (Windows)

```sh
winget install goldjg.cARL
```

#### Native Linux packages (deb / rpm / apk)

`.deb`, `.rpm`, and `.apk` packages are also attached to each GitHub Release.
See [DISTRIBUTION.md](DISTRIBUTION.md) for install commands.

#### Homebrew (macOS / Linux)

macOS release artefacts are configured for Developer ID signing, hardened
runtime, and App Store Connect notarisation; see
[DISTRIBUTION.md](DISTRIBUTION.md).

```sh
brew tap goldjg/carl
brew trust goldjg/carl
brew install --cask carl
```

Verify installation with `carl version`. Only if you later want to remove cARL
and no longer need the tap, run these separate cleanup commands. They uninstall
the binary and remove the tap trust and registration:

```sh
brew uninstall --cask carl
brew untrust goldjg/carl
brew untap goldjg/carl
```

#### Build from source (requires Go 1.26.10+)

```sh
go install github.com/goldjg/carl/cmd/carl@latest
```

### 2. Install the runtime into your repository

Navigate to the root of any repository and run:

```sh
cd /path/to/your-repo
carl init
```

This writes all governance artefacts into `.github/` and creates
`.github/carl/runtime.json` as the authoritative runtime manifest.

If the repository already contains cARL artefacts but has no runtime manifest,
adopt them without overwriting existing content:

```sh
carl init --adopt
```

Adoption installs only missing bundled artefacts and creates `runtime.json`
last. Follow it with `carl doctor`, and run `carl repair` only when you
explicitly want drifted repairable files restored to bundled canonical
content. Repository `memory.md` remains protected.
`carl repair` overwrites local edits to managed files without backing them up
or prompting. Review `git diff` or commit first; overwritten content is
recoverable only from version control or your own copy.

### Add repository trust boundaries

Keep project-specific trust-boundary rules in
`.github/carl/trust-boundaries.repository.md`, not in the cARL-managed
`.github/carl/trust-boundaries.md`. The extension is an optional,
repository-owned Markdown file: cARL does not embed it, add it to
`runtime.json`, or overwrite it during repair. Only this fixed path is
recognized; other Markdown files in `.github/carl/` are not implicitly active.

The shared loader tells agents to use the extension only to add stricter
project controls. It cannot weaken system instructions or core invariants,
grant tool or execution authority, authorise deployment or expand task scope.
Review prose for conflicts: cARL checks path shape, not rule meaning or model
adherence. `carl doctor` and `carl status` inspect the path at that moment;
they cannot mediate a later read or prevent path replacement. Re-check the
path immediately before reading. Passing inspection grants no authority.
`carl status` reports `Unsafe` for an invalid extension path; an absent or
valid optional extension leaves status unchanged.

If existing project rules are currently in the managed file, review `git diff`
or commit first, then copy and review them into the extension before running
`carl repair`. Repair will still report the managed-file drift and overwrite
it with canonical bytes; it does not back up or migrate the local content.
Overwritten content is recoverable only from version control or your own copy.
An older runtime whose shared loader predates this guidance does not know to
apply the extension; update the runtime first.

### 3. Verify the installation

```sh
carl version
```

Illustrative output from the release candidate (your version and commit will differ):
```
cARL CLI:
  Version:          1.0.0-rc.1
Bundled Runtime:
  Version:          1.0.0-rc.1
  Source:           goldjg/cARL
  Tag:              v1.0.0-rc.1
  Commit:           5f24ebc7...
Repository Runtime:
  Version:          1.0.0-rc.1
  Source:           goldjg/cARL
  Tag:              v1.0.0-rc.1
  Commit:           5f24ebc7...
  Status:           Current
```

Version semantics:

- **CLI version** identifies the executable and command implementation.
- **Bundled runtime version** identifies the canonical governance payload embedded in the executable.
- **Repository runtime version** identifies the runtime currently installed in the repository (`.github/carl/runtime.json`).

To inspect bundled vs installed pack/shim component versions directly:

```sh
carl version --components
```

### 4. Restore drift

If any managed artefacts are modified and you want to restore them to their
canonical state:

```sh
carl repair
```

> Before repair, review edits and keep a copy. Repair overwrites drifted managed files without a backup or prompt.
>
> `memory.md`, `runtime.json`, and repository-owned files outside
> `runtime.json`'s `managedArtifacts` (including
> `trust-boundaries.repository.md`) are not overwritten by `repair`.

### 5. Diagnose issues

Run a health check with actionable guidance for any issues found:

```sh
carl doctor
```

Expected output when healthy:
```
INFO    runtime is healthy — all managed artefacts are present and canonical
```

See [CLI.md](CLI.md) for the full command reference.

### 6. Explore and compose packs

Start with read-only commands to see available packs and their effective
policy. Selection writes user-owned `.github/carl/packs.json`, and profile
activation writes `.github/carl/profiles.json`; review those changes before
committing them. In a disposable repository, explore these commands (the
`developer` profile must exist before you activate it):

```sh
carl pack list
carl pack show core/security
carl pack select languages/go core/security
carl pack profile list
# After defining .github/carl/profiles.json:
carl pack profile activate developer
carl pack effective
carl explain core/security
carl trace
```

Repositories may optionally define HTTPS or repository-local registry indexes
in `.github/carl/registries.json`. Registry search, install and update explicitly access the configured source.
These examples require a configured registry offering the named pack:

```sh
carl pack registry list
carl pack registry search rust
carl pack install languages/rust
carl pack update languages/rust
```

Registry artifacts must be relative to their configured index and carry a
SHA-256 digest. cARL verifies the digest and pack metadata before writing,
records deterministic provenance in `.github/carl/installed-packs.json`, and
refuses to overwrite unowned repository-local packs or locally drifted
registry-managed packs. SHA-256 verifies integrity against the configured
index; it does not authenticate publisher identity. Installation does not
select or activate a pack and never writes `.github/carl/runtime.json`.

All `carl pack` subcommands support `--json` for machine-readable output;
`list`, `show`,
`profile list`, and `effective` work outside an initialised repository
(bundled packs only).
Ordering is deterministic (sorted by pack ID; effective output in precedence
order), never filesystem order. Composition is conservative: non-overridden
effective packs add constraints, required dependencies are expanded with
explicit reasons, and
overrides require explicit metadata plus an `overridable` target. Overridden
entries remain visible for provenance but their instruction definitions are
not applied. Named
profiles are defined in the committed `.github/carl/profiles.json` artefact;
organisation/repository defaults and role/task overlays compose additively.
When that artefact is absent, selected packs remain active for compatibility.
Fresh installations also include `.github/carl/profiles.example.json`, an
inactive `default` profile that explicitly names the complete shipped pack
set. Copy it to `.github/carl/profiles.json` to adopt and customise the
baseline. The example does not select or activate anything merely by being
installed, and every copied profile reference must already be selected.

Pack state is deliberately explicit:

| State | Meaning |
|---|---|
| Present | A bundled, repository-local, or registry-managed definition is discoverable |
| Selected | Repository selection authority includes the pack |
| Active | A profile/default/role/task seed includes it, or profile-absent compatibility treats selection as active |
| Effective | The active seed or required dependency survived validation and composition |
| Overridden | The pack remains visible for provenance but its definition is not applied |

For the opt-in enterprise examples, follow the fail-safe order: copy the
default-only bootstrap, select the 11 enterprise packs, copy the full
catalogue, and then activate a profile explicitly. See
[the enterprise adoption guide](.github/carl/enterprise-profiles.md).

Agents do not need the `carl` binary to hydrate governance. The shared loader
in `.github/copilot-instructions.md` derives selection from `packs.json` or
the legacy `runtime.json` fallback, derives active seeds from `profiles.json`
when present, resolves dependencies/precedence/overrides, and applies only
effective non-overridden definitions. Repository presence is not activation,
filesystem order is not policy order, and invalid state stops hydration rather
than loading every pack.

`carl explain <pack-id>` reports whether one discoverable pack is in the
effective policy, where its canonical definition came from, how selection or
profile activation included it, which pack required it, and its precedence
and resolved override state. `carl trace` reports the complete effective set
and its activation, dependency, ordering, override, and conflict decisions.
Both commands are deterministic, local-only, read-only, and support `--json`.
They explain pack-level policy provenance; they do not interpret individual
natural-language rules or expose prompts, hidden model reasoning, or
chain-of-thought.

### 7. Migrate from AADLC (existing repositories)

If your repository already contains governance knowledge under legacy AADLC
artefacts (`.aadlc/`, `.github/aadlc/`, `AADLC.md`, ...), migrate that durable
knowledge into canonical cARL artefacts so adoption does not lose accumulated
context:

```sh
carl convert aadlc --dry-run   # analyse and report; makes no changes
carl convert aadlc --apply     # perform the migration
```

`carl convert` discovers AADLC artefacts, classifies their content into
invariants, durable memory, and governance rules, and migrates them into
`.github/carl/invariants.yml` and `.github/carl/memory.md`. It never deletes or
modifies AADLC artefacts, never overwrites existing cARL knowledge (duplicates
are skipped and conflicts are reported for human review), and is idempotent.

The typical end-to-end adoption workflow is:

```sh
carl init
carl map
carl reconcile
carl convert aadlc
carl harness sync
```

The generated repo map keeps its original inventory sections for compatibility
and adds stable graph nodes and evidence-backed edges. Use `carl trace`—not the
graph—to determine which instruction packs are active.

---

## Upgrade from v0.4.3

First inspect the version layers with the new binary:

```sh
carl version
carl status
carl doctor
```

Back up and move `.github/carl/runtime.json` outside the managed runtime path,
then run:

```sh
carl init --adopt
carl doctor
carl repair
carl status
carl harness status
carl pack effective
carl map
carl reconcile
```

`init --adopt` preserves existing files, installs missing bundled artefacts,
and creates the new manifest last. `repair` is a separate explicit choice that overwrites local edits to declared
repairable runtime-owned assets; it does not back them up or prompt. Review
`git diff` or commit first, and keep your own copy of changes you need.
Unmanaged memory and user-owned policy/provenance remain protected. Keep the
old manifest backup until the upgrade is reviewed.

---

## Troubleshooting

- **Apple Gatekeeper:** verify the archive against `checksums.txt`, then inspect
  the installed binary with
  `spctl --assess --type execute --verbose /path/to/carl`. Re-download from the
  official release if validation fails; do not bypass Gatekeeper for an
  unverified binary.
- **Runtime drift:** run `carl doctor`, review every finding, and inspect
  `git diff` or commit before `carl repair`; it overwrites local edits to
  managed files without a backup. Keep a copy of any content you need.
- **Adoption deadlock:** if ordinary `init` reports existing artefacts and no
  runtime manifest exists, use `carl init --adopt`; do not delete
  repository-specific memory or user policy to force installation.
- **Malformed profile selection:** run `carl pack profile list --json` and
  `carl pack effective --json`, then fix the reported
  `.github/carl/profiles.json` reference or restore a reviewed valid copy.
- **Composition conflicts:** use `carl trace --json`; resolve the reported
  dependency or explicit override metadata instead of changing load order or
  disabling validation.

See [CLI.md](CLI.md) for command details and
[DISTRIBUTION.md](DISTRIBUTION.md) for package and signing diagnostics.

---

## Usage

### Using this repository directly

Fork or copy into your GitHub account or organisation. Run
`carl harness sync` to generate all five adapters from the canonical embedded
artefacts. Copilot, Claude Code, Codex, and Antigravity are production-supported;
Cursor is implemented but awaits native-harness validation.

### Copying packs into another repository

Copy any individual pack from `.github/instructions/` into the same path in your target repository. For full cARLv2 usage, also copy `.github/carl/` and populate the artefacts for your project.

### Versioning

Each file carries a `<!-- version: X.Y.Z -->` comment. Increment using Semantic Versioning:
- **MAJOR** — breaking change to conventions
- **MINOR** — new guidance added compatibly
- **PATCH** — clarifications or corrections

---

## Pack Summary

### Core Packs
| Pack | Purpose |
|---|---|
| `baseline` | Engineering operating model, plan-first, test discipline |
| `security` | No secrets, input validation, SSRF prevention |
| `dependency` | CVE management, native-first, justification required |
| `identity` | Token validation, trust boundary discipline |
| `carl` | cARLv2 phase model and cognition governance |
| `cognition-governance` | Minimum sufficient reasoning depth |
| `tool-permission-tiers` | Tier 0/1/2 tool classification and escalation |
| `memory-cache` | Durable truth cache governance |
| `pr-contract` | Scoped implementation contract lifecycle |

### Language Packs
Go · Python · TypeScript · JavaScript · Terraform · PowerShell · HTML

### Platform Packs
CI/CD · Docker · Kubernetes

### Cloud Packs
Azure · Microsoft Entra ID · Microsoft Graph · Google Cloud Platform · Netlify

---

## Contributing

1. Open an issue describing the gap or new pack.
2. Follow naming: `<name>.instructions.md` in the appropriate subdirectory.
3. Keep each pack focused on a single concern.
4. Add `<!-- version: 1.0.0 -->` at the top of any new file.
5. Update this README and [CLI.md](CLI.md) if the change affects the CLI.

---

## Roadmap

See [ROADMAP.md](ROADMAP.md) for planned evolution.

The stable `1.x` contract is in [COMPATIBILITY.md](COMPATIBILITY.md).
Release-candidate evidence and limitations are in
[RELEASE_READINESS.md](RELEASE_READINESS.md), and the prepared prerelease notes
are in [RELEASE_NOTES_v1.0.0-rc.1.md](RELEASE_NOTES_v1.0.0-rc.1.md).

---

## License

See repository root for licence information.
