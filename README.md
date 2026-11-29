![Code Polishy](./code-polishy-banner.png)

# Code Polishy

**One policy for all your repos. Deterministic constraints agents can't
ignore.**

Code Polishy gives every coding agent the same definition of done and enforces
it before code merges. Agents catch problems while a change is still fresh, and
one final gate blocks whatever is left.

![How Code Polishy works: an agent reads the rules for the files it will touch,
runs one exact test after each runnable change, checks the finished task before
committing, and runs one final merge gate. Findings send it back to fix the
cause. The checks cover architecture, code quality, tests and builds, and the
supply chain.](./code-polishy-agent-loop.svg)

<details>
<summary>The same loop as text</summary>

| When                           | What the agent runs                                                           |
| ------------------------------ | ----------------------------------------------------------------------------- |
| Before editing unfamiliar code | `./code-polishyw design-context --files PATH...`                              |
| After a runnable change        | One affected test                                                             |
| Task complete                  | `./code-polishyw check --git-changes`, then `test --changed --base TASK_BASE` |
| Merge or release               | `./code-polishyw merge-gate --base MERGE_TARGET`, once, locally or in CI      |
| Any finding                    | Fix the cause and rerun; the saved report keeps every finding and its remedy  |

The locked [agent workflow](docs/agent-workflows.md) is the full contract.

</details>

## What it checks

| Area             | What blocks a merge                                                                                                              |
| ---------------- | -------------------------------------------------------------------------------------------------------------------------------- |
| Architecture     | An import between modules that the repo did not declare, or a dependency cycle                                                   |
| Code quality     | Functions at complexity 10 (Python, JavaScript, TypeScript) or 12 (Go), files over 2,500 lines, lint, type and dead-code errors  |
| Tests and builds | A module with no quick test suite, empty tests, test commands that pass without running tests, a failing required suite or build |
| Supply chain     | Unpinned dependencies, lockfile drift, releases younger than 30 days, known vulnerabilities                                      |

A repo can tighten these limits but cannot loosen them or switch a built-in
check off. An exception names one exact finding, an owner, a reason and an
expiry date.

Every finding names the rule, the place, the remedy and the next command.
Trimmed output from a two-module example:

```text
$ ./code-polishyw check --files billing/price.go
FAILED errors=2 warnings=0 information=0
FAIL quality.goComplexity               billing/price.go [Price] relation=selected remedy=R1 next=C1
     line 5 function Price has cyclomatic complexity 15; must be below 12
FAIL architecture.moduleDependency      billing/price.go:3:8 [checkout] relation=selected remedy=R2 next=C2
     line 3 module "billing" imports module "checkout" without declaring dependsOn
REMEDY R1 (1 finding):
     remedy: Simplify the reported function's branching and extract cohesive operations while preserving its observable behavior.
```

Two reports describe the repo and never block:

- [`size`](docs/repository-size.md) shows where repository space goes and what
  grew.
- [`trends`](docs/repository-trends.md) shows week by week how new code holds
  up after it lands: lines rewritten within 14 days, copied code, reverts and
  flaky tests.

Optional extras: [mutation testing](docs/policies/test-strength.md),
[container image scanning](docs/artifact-security.md), and an experimental
[behavior review](docs/policies/behavior-review.md) that compares a sensitive
change with the user's request.

## Set it up

Setup starts with one prompt to a coding agent:

```text
Set up Code Polishy in this repository. Follow
https://github.com/riteofstring/code-polishy.
```

The agent follows the [agent setup guide](docs/ai-adoption.md). New setups use
the latest stable release unless you name a tag such as `v1.2.3`.

After cloning a repository that already uses Code Polishy, install its locked
release:

```sh
./code-polishyw setup
```

PowerShell uses `.\code-polishyw.ps1 setup`. The
[manual setup guide](docs/installation.md) covers everything else.

## Languages

| Language                   | Built-in checks                                                                                                                                           |
| -------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Go, JavaScript, TypeScript | Formatting, lint, types, dead code, complexity, module direction, locked dependencies                                                                     |
| Python                     | The same, per contained project, with Ruff, Vulture and ty. Unused-code candidates are advisory                                                           |
| Shell                      | Syntax errors and common safety problems                                                                                                                  |
| Rust (beta)                | Contained Cargo projects; tools install separately with `./code-polishyw install-rust`. Read the [beta scope](docs/installation.md#rust-beta-scope) first |
| Anything else              | Reviewed [language packs](docs/adding-a-language.md) or repo-owned checks. Code Polishy runs and enforces them but does not supply their tools            |

## At a glance

| Topic        | Details                                                                                                                                     |
| ------------ | ------------------------------------------------------------------------------------------------------------------------------------------- |
| Runs         | As a local CLI in your checkout and in CI. Checks are deterministic; Code Polishy never calls an AI model                                   |
| Platforms    | macOS and Linux on arm64 and x64, Windows x64 without WSL or Git Bash                                                                       |
| Needs        | Git for initial adoption and about 1 GB of disk space                                                                                       |
| In your repo | `.code-polishy.lock.json` pins the release, `.code-polishy.json` describes modules, tests and exceptions, `AGENTS.md` instructs every agent |
| Upgrades     | Policy and bundled tools stay fixed until you upgrade, so local and CI results match                                                        |
| Maturity     | Pre-1.0. Rust support is beta and behavior review is experimental. See the [changelog](CHANGELOG.md)                                        |
| License      | Apache-2.0. See [LICENSE](LICENSE)                                                                                                          |

After setup, `AGENTS.md` carries the operating instructions, so your prompts
can stay focused on what you want built.

## More

- [All docs](docs/README.md)
- [Agent workflows](docs/agent-workflows.md)
- [Architecture rules](docs/policies/architecture.md)
- [Code quality rules](docs/policies/code-quality.md)
- [Test rules](docs/policies/verification.md)
- [Dependency rules](docs/policies/supply-chain.md)
