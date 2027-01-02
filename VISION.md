<!-- version: 1.2.1 -->
# cARL — Project Vision

---

## Vision Statement

cARL helps teams carry engineering decisions, constraints and working practices
from one AI coding-agent session to the next. Keep them in the repository,
where people and agents can read them and reviewers can inspect their history.

## The Problem We Are Solving

A new coding-agent session may lack the context that made earlier decisions
sensible. It may add an unapproved dependency, repeat a past mistake, change
files outside the task, or produce code that passes tests but breaks an
architectural constraint. Repeating the same steering instructions costs time,
inference and review effort.

## What cARL Is

The Cognitive Agent Runtime Layer is a set of versioned repository files:
instruction packs, durable memory, scoped task contracts, trust boundaries and
validation expectations. Harness adapters direct the agent to those files.
The CLI installs and inspects them; no runtime service is required.

## Core Beliefs

1. **Give each task a contract.** Define the goal, approved scope, stop
   conditions and evidence before delegating work.
2. **Keep durable memory in the repository.** Record decisions, invariants and
   field-test lessons so another session or model can use them.
3. **Review governance in Git.** Changes to engineering conventions, security
   rules and plans should be diffable and auditable.
4. **Compose focused packs.** Each pack has a stable identity and versioned
   metadata. Deterministic composition adds constraints from effective packs;
   only explicit valid overrides suppress a target. Filesystem order is not
   policy order.
5. **Use sufficient reasoning, not maximum reasoning.** Clarify uncertainty
   before costly work, plan first and pause before destructive actions.

## Who cARL Is For

| Audience | Use |
|---|---|
| Individual developers | Carry preferences and decisions across sessions |
| Engineering teams | Share reviewable conventions with their coding agents |
| Security teams | Record security expectations alongside actual enforcement controls |
| Platform and developer-experience teams | Reuse governance across repositories |
| Tech leads and architects | Preserve architecture decisions and task constraints |

## What cARL Is Not

cARL does not orchestrate agents, define tool schemas or run their actions.
It does not lint syntax, sandbox an agent or prove compliance. Durable
repository instructions help guide behaviour; humans and independent
enforcement mechanisms must still verify results and control access.

## The Desired Future State

A developer starts a new coding-agent session and the agent can read the
repository's architecture, constraints and applicable packs. It proposes a plan,
seeks approval when required, implements within the contract, validates against
the agreed assertions and records durable lessons for the next session.

The goal is fewer repeated steering corrections without losing useful challenge
or human oversight. See the [roadmap](ROADMAP.md) for delivered and proposed
work and [architecture](ARCHITECTURE.md) for the boundaries.
