<!-- version: 1.0.0 -->
# Gremlin Whisperer documentation review

## Plan metadata
- PR / branch: docs/gremlin-whisperer-review
- Status: Completed (editorial work; PR review pending)
- Author: Echo, requested by Graham Gold
- Created: 2026-12-31
- Last updated: 2026-12-31

## Task summary

Review the human-facing documentation using Gremlin Whisperer: give readers
a safe first useful result, reduce unnecessary prose, keep exact technical
details available, and correct stale or misleading statements.

## Current repository context

Base: `95b0b6f1062f4ed8608fa7957278fa3187352d3c` (released v1.1.0).
The preceding trust-boundary contract is historical evidence for completed
work; Graham's explicit documentation request defines this new scope.

## Goal

Submit one documentation PR for Graham to review. Keep the project’s voice,
existing headings and detailed reference material, including historical
release evidence.

## Non-goals

No changes to implementation, dependencies, CLI output, schemas, release
configuration, instruction packs, adapters, canonical governance, templates,
memory or embedded assets. No merge, release or tag. Historical plans are
records, not reader-facing guides; retain them rather than rewriting history.

## Approved scope

README, ARCHITECTURE, CLI, COMPATIBILITY, DISTRIBUTION, GLOSSARY,
RELEASE_NOTES_v1.0.0-rc.1, RELEASE_READINESS, ROADMAP, VISION and the enterprise
profile guide under .github/carl; this new task plan. Graham also approved a
standalone beginner guide (GETTING_STARTED.md) and first-use safeguards in
README/DISTRIBUTION. Scope is explicitly
limited to editorial clarification and verified documentation corrections.

## Implementation phases

1. Inventory tracked Markdown, distinguish human documentation from active
   instructions, examples, managed mirrors and historical contracts/plans.
2. Check current source, release identity, support evidence and documentation
   claims. Rewrite reader-facing prose; retain command, schema and safety detail.
3. Validate links, fenced examples, unchanged implementation/governance, and
   the README quick start in a disposable repository.
4. Open a review PR; no merge or release.

## Contract assertions

- D1: Only the twelve named reader-facing Markdown files and this scoped plan
  may differ. All implementation, runtime, governance and embedded assets stay
  byte-identical.
- D2: Local Markdown links and anchors gain no new broken targets. Existing
  headings and detailed command/schema/reference blocks are retained except
  verified changes to installation and illustrative support output.
- D3: Fresh installation instructions and official archive name/checksum
  technique work with the current release in a disposable Linux amd64 repo.
- D4: Current support tiers match the executable and durable memory; historical
  release results retain their baseline. Separate agent guidance from
  technical enforcement and explicit human approval.
- D5: Preserve repair warnings, ownership, compatibility and explicit opt-in
  policy semantics. No change to canonical cARL policy or release authority.

## Test strategy

D1 and D5: inspect full diff and check changed paths; compare source and
managed/embedded asset bytes. D2: check relative Markdown links and anchors,
fence balance, and unchanged JSON/schema blocks. D3 and D4: download the
official v1.1.0 Linux amd64 archive and checksums, verify exact archive, run
version, init, doctor, status, effective and harness status in a disposable
repository. Source code is unchanged; no native agent adherence tests or
privileged installation required.

## Beginner follow-up validation

Graham approved adding the standalone walkthrough and first-use safeguards
on the existing PR. Scope includes GETTING_STARTED.md and the README and
DISTRIBUTION quick-start and cleanup blocks. Source and governance remain
unchanged. Verified the official v1.1.0 Linux amd64 archive checksum and
ran the guarded temporary repository steps, install, doctor, status, harness
status and effective selection. Editing only disposable memory kept status
Healthy and 24 effective packs. Native agent behaviour and PowerShell are
not executed tests; the walkthrough asks the reader to observe and compare.
Separate Homebrew cleanup commands from installation; no privileged
installation run.

## Stop conditions

Stop on semantic changes to governance or runtime, broken examples, unknown
release evidence, or unapproved scope. Preserve evidence and request review
rather than inventing results.

## Context reset requirements

The PR diff, this plan and validation results are the review record. Do not
update durable memory for editorial wording alone.
