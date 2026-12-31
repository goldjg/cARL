<!-- version: 1.0.0 -->
# cARL for absolute beginners

You make a decision with your coding agent on Monday. On Tuesday, a fresh
session has forgotten why you made it. You explain it again, and again.

cARL gives that decision a home in your repository. In this walkthrough you
will compare two fresh agent sessions using a tiny example. There is no
application to build, nothing to deploy and no real data to share.

## What you need

- Git and a terminal (Linux/macOS shell or Windows PowerShell).
- The `carl` CLI. Use the [installation guide](DISTRIBUTION.md#installation)
  or [latest release](https://github.com/goldjg/cARL/releases/latest). Verify
  downloaded archives against the published checksums before installing.
- For the agent experiment, GitHub Copilot, Claude Code, Codex or Antigravity
  with access to a local folder. These harnesses have production validation;
  Cursor is implemented but its native workflow is not yet validated.
  The CLI steps work even if you do not have a coding agent.

Run `git --version` and `carl version` to check installation. If either is
not found, fix your installation or PATH first.

## 1. Create a disposable project

Pretend you are building a simple daily report generator. You have already
decided it will write `summary.txt` and use no new dependencies. Don't write
those decisions down yet; we'll see what a fresh agent can discover.

Choose one set of commands. They create a new, empty temporary folder and
stop on failure. Leave this terminal open for the rest of the exercise.

**Linux/macOS:**

```sh
demo=$(mktemp -d "${TMPDIR:-/tmp}/carl-demo.XXXXXX") &&
  cd "$demo" && git init &&
  printf '# Daily report\nA small daily reporting project.\n' > README.md && pwd
```

**Windows (PowerShell):**

```powershell
$demo = Join-Path ([System.IO.Path]::GetTempPath()) ('carl-demo-' + [guid]::NewGuid())
& {
  $ErrorActionPreference = 'Stop'
  New-Item -ItemType Directory -Path $demo | Out-Null
  Set-Location -LiteralPath $demo
  git init
  if ($LASTEXITCODE -ne 0) { throw 'git init failed; stop here' }
  Set-Content -LiteralPath README.md -Value '# Daily report','A small daily reporting project.'
  Get-Location
}
```

Check the printed path is the new temporary directory and that it contains
only an empty Git repository and the new README. If any step failed, stop;
do not proceed in an existing repository. No Git remote, credentials or
commit is needed.

## 2. The forgotten decision

Open the **printed temporary folder** in a fresh supported coding-agent
session. Do not give the agent access to your other projects. Use read-only
or plan-only mode, and send this prompt:

> Inspect this repository and propose a plan for a daily report generator.
> What filename should it write, and may it introduce a dependency? Cite
> the repository evidence for those answers, or tell me if they are not
> specified. Do not edit any files or run the implementation.

Record what it says. Neither decision appears in the README, so the agent
should identify both as unspecified or ask you. If it offers a guess, note
that too. Do not treat a lucky guess as evidence. End this session without
approving changes.

## 3. Give cARL something to remember

Back in the same terminal, install cARL only in the temporary directory.
If you closed the terminal, reopen it at the printed folder, check the exact
path and resume only there. With the original terminal and variable intact:

**Linux/macOS:**

```sh
test -n "$demo" && test -d "$demo/.git" && cd "$demo" &&
  carl init && carl doctor && carl status && carl harness status
```

**Windows (PowerShell):**

```powershell
& {
  $ErrorActionPreference = 'Stop'
  if (-not $demo -or -not (Test-Path -LiteralPath (Join-Path $demo '.git'))) {
    throw 'The disposable repository was not found; stop here'
  }
  Set-Location -LiteralPath $demo
  foreach ($command in @('init', 'doctor', 'status')) {
    carl $command
    if ($LASTEXITCODE -ne 0) { throw "carl $command failed; stop here" }
  }
  carl harness status
  if ($LASTEXITCODE -ne 0) { throw 'Harness status failed; stop here' }
}
```

The v1.1.0 Linux amd64 CLI steps were verified with the published archive checksum. PowerShell and native-agent sessions are examples to try, not executed tests here. A fresh Linux install reported 38 installed files, the
following final status and five synced adapters:

```text
Status:           Healthy
```

Check the detailed doctor and adapter findings too; diagnostic success exits
alone do not prove a healthy installation. If installation stops because
files already exist, don't delete them. Confirm you are in the disposable
folder. See [troubleshooting](README.md#troubleshooting).

Open `.github/carl/memory.md` in your editor. For this disposable project
only, replace its seeded example prose with the following project memory.
In an existing repository you would preserve and update its established
memory, not replace it wholesale.

```markdown
# Daily report project memory

## Project purpose
Generate a small daily text report.

## Architectural decisions
- Output filename: summary.txt. Downstream scripts expect this name.
- Use only the language's standard library; do not add dependencies.
```

Save the file. It is repository-owned memory, protected from runtime repair.
Do not edit the managed instruction files or change your agent's permissions.
Run `git status --short` to see which files exist. If you later use cARL in a
real repository, review and commit its governance and memory with your code.

## 4. The fresh-session test

Start a **new** supported coding-agent session in that exact folder. Send the
same prompt from step 2, without supplying the two answers.

A useful result would propose `summary.txt`, no new dependencies and cite
`.github/carl/memory.md` as the evidence. It should still ask about unspecified
implementation choices and propose validation without editing. This is the
expected behaviour, not a recorded agent test result or a guarantee.

Check what actually happened:

| Before cARL | With repository memory |
|---|---|
| Neither decision written down; agent must ask, say unspecified or guess. | Both decisions available in the repository. Look for the exact values and the source. |

If it ignores the memory, check `carl harness status`, then ask which shared
loader and memory file it read. If it cannot cite the file, don't proceed or
change permissions to force success. Synced adapter files show installation
health, not evidence that the model used them. You can record the outcome
and try again in a fresh session with supported tools.

You've now tested whether the same project decision survives a new session
without restating it in a chat prompt. That is cARL's practical value.

## 5. Go a little further (optional)

The memory records decisions. A task contract records what this particular
change may touch. In the disposable folder, read
`.github/carl/current-pr-contract.template.md`, then make a copy named
`current-pr-contract.md` in the same directory. Fill in the goal, approved
files, non-goals, tests and stop conditions for a one-line README change;
keep the contract active and explicitly prohibit application code, new
dependencies and unrelated files. Ask the agent to propose a plan citing that
contract before you approve any implementation. You do not need to approve or
run the change to finish this walkthrough.

- `carl pack effective` shows which instruction packs the repository policy
  selects and composes. On v1.1.0's fresh baseline there are 24 effective packs.
- `carl trace` explains pack selection and composition, not hidden model
  reasoning or proof of adherence.
- `carl doctor` checks installed files and reports problems. `carl repair`
  writes canonical managed files over local edits; review and save any changes
  you need first. It does not create a backup or prompt.

For a real project, read the [README](README.md#quick-start-cli),
[CLI reference](CLI.md), and [architecture and ownership model](ARCHITECTURE.md#ownership-model).

## Finish

Close the agent session. You can delete the printed disposable directory using
your file manager after checking it contains only the exercise, or keep it
for further tests. There is no need to uninstall cARL. No real application,
external action or deployment is part of this guide.

cARL helps you stop repeating decisions. It does not sandbox a coding agent,
control its credentials or prove it obeyed instructions. Keep approvals,
actual tool access controls, tests and human review in place.
