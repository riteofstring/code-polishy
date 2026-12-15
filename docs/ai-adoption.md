# AI-Agent Setup and Adoption

This is the single agent-facing entry point for Code Polishy setup. A repository
owner starts an AI coding agent in the repository to govern and points it at the
Code Polishy repository. The agent resolves one exact version tag, installs its
release when necessary, then adopts or repairs Code Polishy in the target.

Code Polishy remains deterministic. The agent discovers project facts, writes
the target configuration and missing project-specific entry points, and repairs
findings. The policy engine decides whether the result is complete.

## Invocation

The one bootstrap request appears in the root [README](../README.md#set-it-up).
After adoption, the installed `AGENTS.md` owns recurring operating guidance; a
user does not need to repeat Code Polishy instructions in later prompts.

A caller may name a particular `v<MAJOR.MINOR.PATCH>` version tag. Without one,
the agent preserves an existing target lock; for a new adoption it selects the
highest strict stable version tag published by the canonical repository. It
never installs from the default branch.

For private or offline development, the caller may instead provide another
repository URL, optionally with an exact version tag, or the absolute path to a
clean local Code Polishy checkout. A caller-supplied source is authoritative for
that task; the agent must not silently substitute the public repository or
another revision.

The invocation authorizes read-only Git discovery, a temporary exact-tag source
clone, normal checksum-verified policy-tool acquisition, local release
installation, downloading the release-pinned skill-pack archive when the owner
accepts the skill-pack preset in the setup wizard, target configuration, and the
policy-owned verification stages below. `gate` performs ordinary verification. Local supplemental hardening uses
a separately invoked stage. The invocation does not authorize changing the
selected Code Polishy checkout, invoking `gh`, calling GitHub APIs, adding or
updating target-local dependencies, pushing, changing repository visibility,
provisioning credentials, live-provider or other destructive probes, or
unrelated product refactors.

## Completion contract

Adoption is complete only when:

- the target's exact release is installed locally and verifies successfully;
- `.code-polishy.lock.json` names one exact installed release;
- `.code-polishy.json` describes actual project modules, edges, capabilities,
  generated paths, commands, and test suites;
- every governed executable file has exactly one module owner;
- conditional policy modules activate from real repository evidence;
- every required capability has a real deterministic provider;
- focused tests exist for every module and full evidence exists for the
  repository and declared application capabilities;
- every external input has explicit ownership, resolution precedence,
  compatibility diagnostics, and quick/full behavior evidence;
- declared local supplemental suites are configured as separate hardening
  evidence, with status `NOT RUN` unless an explicit hardening trigger selects
  them;
- doctor and the ordinary gate pass, or a genuine blocker is reported
  precisely;
- completed task-owned changes are committed unless the caller explicitly
  requests an uncommitted handoff;
- the final handoff names the locked release, commands run, findings repaired,
  supplemental hardening status, and any remaining external action.

A config that merely parses is not an adoption. A green placeholder command is
not evidence.

As part of adoption, inspect consequential module boundaries and existing
design rationale. Map current repository-owned explanations through
`documentation.design`; create or update missing rationale for ownership,
invariants, dependency direction, and material tradeoffs that code alone does
not explain. Reuse shared guidance where constraints are shared. Do not invent
design decisions, require one document per module, or fill coverage with
boilerplate. Use the normal `design-context` workflow to check the selected
guidance and identify what still needs explanation. Keep repository-specific
content out of managed `AGENTS.md`.

## First-install setup wizard

For a target with no `.code-polishy.json`, inspect the repository read-only long
enough to tailor recommendations, then ask one bundled setup question before the
first target write. Show every deliberate choice, its default, the recommended
selection for this repository, and the evidence behind that recommendation.
Wait for one response and record the selected configuration explicitly. This is
a one-time policy setup, not recurring authorization for the agent to run normal
adoption work.

Present at least these choices:

| Choice                                                                        | Default                                                        | Recommendation rule                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| ----------------------------------------------------------------------------- | -------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Source comments (`quality.allowComments`)                                     | `true`                                                         | Keep `true` for human-written code or carefully curated existing comments. Recommend `false` only for a repository whose code is written and read entirely by AI and whose durable rationale belongs in mapped design documents. State that choosing `false` makes existing prose comments blocking before changing them.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
| Adaptive application merge gate (`verification.mergeGate.recommendedModules`) | Omitted, so application changes use the full gate              | Configure it only when read-only inventory identifies clearly bounded content modules that can safely use the recommended lane; shared escalation rules still force full when impact expands.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |
| Supplemental mutation or risk suites                                          | None                                                           | Keep the default during initial adoption unless the repository already requires a supported suite or the owner deliberately chooses the additional cost; a declaration remains `NOT RUN` until an explicit hardening trigger selects it.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| Gherkin methodology                                                           | Do not introduce it                                            | Preserve and execute existing governed `.feature` files. Recommend adding Gherkin only when the owner wants executable behavior specifications as a working method.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| Skill packs and triggers (`skills`)                                           | `riteofstring-skills` preset (`supervise` direct-only default) | Keep the preset for agent-governed repositories that want versioned, trigger-driven workflows without ambient skill drift. Disclose the preset's exact version, `treeDigest`, archive origin, and default direct invocation from the installed release's `templates/skill-presets.json`. If the installed release ships no matching preset, report it as unavailable and record `"skills": {"packs": []}` unless the owner supplies an explicit HTTPS `.zip` URL and SHA-256. Before recording `skills.packs[].approval` or running `skill-pack setup`, run `./code-polishyw skill-pack inspect --url URL --sha256 DIGEST --output-dir DIR` (into a new private directory outside the repository and ambient skill directories) and complete a two-agent malicious code and instruction audit (unless the owner explicitly waives it). Record `"skills": {"packs": []}` when the owner declines or when offline without a cached pack. |

Write the selected `allowComments` value even when it is `true`, and write
`"skills": {"packs": []}` explicitly when skill packs are declined or
unavailable, so a new repository records each decision instead of relying on
omission. Once the user answers, continue installation, configuration, repair,
verification, and commit work without asking for permission at each step.

Do not present mandatory or fact-triggered controls as optional. Python Ruff
lint and complexity, Vulture dead-code analysis, `ty` type checking, formatting,
ordinary tests, dependency policy, and vulnerability checks activate
automatically. Every governed Python project needs a `project.requires-python`
range with a minimum stable minor supported by the pinned Ruff. Modules,
capabilities, external inputs, artifact targets, product-input Markdown, and
current design mappings describe repository facts; declare them whenever those
facts exist.
Conditional policy modules and their exact, expiring overrides are policy
mechanisms, not setup preferences. Agent reviews and task sessions remain
optional workflows selected only when requested or operationally applicable.
Applicable non-documentation checkpoint and merge gates expect
behavior-regression evidence, so the adoption wizard does not present it as a
setup choice.

For a repair or upgrade, preserve every explicit choice. Ask only about a newly
introduced material choice that the existing configuration does not already
answer; do not replay the entire wizard.

## 1. Establish both repository boundaries

Before changing anything:

1. Read the target's `AGENTS.md` files and contribution instructions.
2. Inspect `git status`, the current branch, and remotes in the target.
3. Treat all pre-existing target changes as user work. Do not overwrite, reset, or
   reformat unrelated files.
4. Detect an existing `.code-polishy.json`, `.code-polishy.lock.json`, or
   unsupported older integration. Replace unsupported integration directly;
   repair a current installation rather than installing a duplicate.
5. Check whether the target is a nested worktree or has repository-specific
   commit and verification requirements.
6. Select the Code Polishy version before cloning source:

   - If the target has a lock, select `v<codePolishyVersion>` from that lock.
     Do not upgrade it during setup.
   - Otherwise, honor an exact version tag named by the caller.
   - Otherwise, use read-only Git tag discovery against the caller-supplied
     repository URL. Consider only names matching strict
     `v<MAJOR>.<MINOR>.<PATCH>`, select the highest semantic version, and do not
     fall back if that selected tag later fails verification.
   - If the caller supplied a local checkout instead, use its exact clean
     current commit. A maintainer candidate need not already have a tag.

Use `git ls-remote --tags --refs "<code-polishy-repository-url>"` for remote
tag discovery. Do not infer a release from GitHub page ordering, a branch name,
or a GitHub API response.

Obtain the release's exact HTTPS publication-index URL and separately published
SHA-256. The index must name the selected version and source revision. Do not
derive authority from an unpinned index, a mutable release page, or an archive
URL alone. A release without a publication index cannot become repository lock
authority. A local checkout remains usable to recover the exact release already
named by an existing v2 lock.

For a repository source, create a unique temporary directory outside the
target and make a shallow, single-branch clone of the selected tag:

```sh
git clone --depth 1 --single-branch --branch "<selected-tag>" \
  "<code-polishy-repository-url>" "<temporary-code-polishy-checkout>"
```

Treat that clone as read-only. Before using it, require all of these facts:

- its `origin` is the exact caller-supplied repository;
- its worktree is clean and `HEAD` is one lowercase full commit ID;
- the selected ref is an annotated tag that points directly at `HEAD`;
- peeling the selected tag resolves to `HEAD`; and
- the tag is exactly `v` followed by the strict contents of `VERSION`.

If the tag is signed and the environment has an established trusted signing
configuration, verify the signature too. Do not invent a trust root during
installation. After verification, never fetch, pull, switch, reset, or edit the
selected checkout. Delete a temporary clone after installation and target
configuration are complete; never delete a caller-supplied checkout.

Use ordinary Git authentication already available for the caller-supplied
repository. Never invoke `gh`, call a GitHub API, request or expose a token, or
probe credentials merely to see whether they work. Stop when the target or
selected checkout is not a Git repository, version discovery is ambiguous or
empty, exact tag verification fails, the checkout is dirty when a release must
be installed, the required locked release cannot be produced from that tag, or
a material product or architecture decision cannot be derived safely.

## 2. Install or select the exact release

Use `~/.local/share/code-polishy` on Linux and macOS or
`%LOCALAPPDATA%\CodePolishy` on Windows unless the user names another prefix.
Inspect the target before installing:

- If `.code-polishy.lock.json` exists, preserve it and use only the exact
  release it names. Never replace it with a newer or merely available release.
- If no lock exists, use the release built from the selected tag or explicit
  local checkout. Do not choose another installed release merely because it is
  newer.

First look for that required release under `<prefix>/releases`. For an
existing lock, match its exact Code Polishy version and release digest. Without
a lock, require the manifest's `sourceRevision` to equal the selected checkout's
`HEAD`. Verify the candidate and stable launcher using the matching installed
release. The manifest can also be verified directly with that release's engine:

```sh
<release-directory>/bin/code-polishy release-manifest verify --root <release-directory>
```

If the release and launcher are already valid, reuse them without rebuilding or
downloading anything.

When the required release is absent, run the platform-native commands from the
clean selected checkout. A caller may instead supply an already acquired native
archive and its digest from a trusted publication descriptor; install it with

```sh
code-polishy install-bundle \
  --source ABSOLUTE_PATH \
  --sha256 DIGEST \
  --prefix PREFIX
```

The installer performs no download and accepts no URL or mutable tag.

On Linux or macOS:

```sh
./tools/install-policy-tools.sh
./scripts/install.sh
```

On Windows x64, in PowerShell:

```powershell
.\tools\install-policy-tools.ps1
.\scripts\install.ps1
```

When the target already has a lock, constrain the source installer before it
can publish the staged release:

```sh
./scripts/install.sh --require-repository <absolute-target-root>
```

```powershell
.\scripts\install.ps1 -RequireRepository <absolute-target-root>
```

The tool installer acquires only the exactly pinned policy tools through the
checked-in checksum-verifying installers. It may use unauthenticated HTTPS
artifact downloads; it must not use a GitHub API, token, or ambient substitute.
The source installer performs no network access, builds the verified checkout,
verifies every staged byte, and atomically installs the native release. The
Windows installer uses a locally built temporary ZIP and deletes it. If
either command fails, report the exact failure rather than weakening pins or
using another tool.

For an existing target lock, the installed release digest must equal the lock.
The constrained installer checks this before changing the release store or
stable launcher. If installing the version tag produces another digest, leave
the target lock unchanged and report the identity mismatch.

For a target without a lock, run `lock` from the exact release path selected
above. Each installer prints this path. For a public published release on Linux
or macOS:

```sh
"${HOME}/.local/share/code-polishy/releases/<version>-<releaseDigest>/bin/code-polishy" \
  lock --index <publication-index-url> --sha256 <publication-index-sha256>
```

On Windows:

```powershell
& "$env:LOCALAPPDATA\CodePolishy\releases\<version>-<releaseDigest>\bin\code-polishy.exe" `
  lock --index <publication-index-url> --sha256 <publication-index-sha256>
```

Both publication options are mandatory. If the release is unpublished, stop
without creating a repository lock.

After the lock exists, use `code-polishy` when it resolves to the installed
launcher. If the bare command is unavailable, use a caller-specified prefix or
probe `~/.local/bin/code-polishy`, then
`~/.local/share/code-polishy/bin/code-polishy` on Unix, or
`%LOCALAPPDATA%\CodePolishy\bin\code-polishy.exe` on Windows. Treat a bare
command failure as a discovery issue until these stable locations are checked.

Run `./scripts/install.sh --add-to-path` or
`.\scripts\install.ps1 -AddToUserPath` only when the caller explicitly requests
persistent `PATH` setup. The target records `.code-polishy.lock.json` and
nothing about the local source or installation path. Never vendor the engine,
add a submodule, or copy individual checker files. Report the locked version,
release digest, whether installation was reused or performed, and any remaining
`PATH` action in the final handoff.

## 3. Inventory before configuring

Explore the repository rather than guessing from its name. At minimum,
inventory:

- executable source languages and custom source extensions;
- manifests, lockfiles, package/workspace roots, nested Go modules, containers,
  and CI workflows;
- generated, vendored, archived, fixture, and build-output paths;
- existing formatter, compiler, linter, type, dead-code, architecture,
  dependency, security, and build commands;
- test frameworks and exact focused, integration, contract, browser, visual,
  E2E, content, performance, and live-provider entry points;
- meaningful concept owners and runtime/deployment boundaries;
- actual import/dependency direction and generated cross-language contracts;
- product capabilities such as backend, frontend, UI, visual, content, or CLI;
- local-substitutable, remotely owned, and truly external dependencies;
- separately owned repository/directory/file/service inputs, every resolver
  source and fallback, and the runtime behavior when each is unavailable;
- checked-in instructions governing test execution, external approvals, or
  releases.

Read existing scripts rather than trusting their names. Confirm that a green
command really selects and executes the evidence it claims.

### Bootstrap a clean policy base

First adoption has two phases because design-context and intent capture need a
configuration, while original intent capture needs a clean committed base.

1. Record the original clean Git commit before creating policy files. Preserve
   that commit as the comparison base for the complete adoption changes.
2. Create the exact published lock and a minimal, parseable configuration from
   `templates/minimal/.code-polishy.json`. Record the selected setup preferences
   and any review rules intended for the adoption.
   The template's initial module is a scaffold; complete ownership, runnable
   test commands, and a prepared development environment are not prerequisites
   for this bootstrap. Do not change product source, dependencies, or existing
   tests in this phase.
3. Run the installed release's `agents install` to add canonical guidance,
   wrappers, and report ignore rules. If the owner accepted a skill-pack preset
   and it is available in the installed release, inspect the archive with
   `./code-polishyw skill-pack inspect --url URL --sha256 DIGEST --output-dir DIR`
   and complete the two-agent security audit (unless explicitly waived), record
   the starter `skills` section with `skills.packs[].approval` in
   `.code-polishy.json`, run
   `./code-polishyw skill-pack lock --preset riteofstring-skills`, and run
   `./code-polishyw skill-pack setup` before step 4. Commit only these policy
   bootstrap files, stating in the commit message that adoption coverage and
   verification remain incomplete. This commit does not assert a green doctor or
   gate.
4. Discover scoped rationale and handoffs with
   `./code-polishyw design-context --files PATH... --situation adoption`.
   Record `git rev-parse HEAD` once as the bootstrap task base; pushing remains
   a separately authorized action.
5. Read the returned design context, inspect existing rationale for unmapped
   work, then complete the configuration and source repairs below. Refresh
   design-context when ownership or design mappings change. Complete all final
   coverage and verification requirements. Keep the bootstrap commit separate
   from implementation commits and retain the original commit for inspection of
   the complete adoption diff.

For an existing managed repository, follow the ordinary conditional-context
workflow. Optional context needs no bootstrap commit, stash or clean checkout.
The bootstrap is only for a first installation and does not waive any final
ownership, command, dependency, or test requirement.

## 4. Model real architecture

Start from `templates/minimal/.code-polishy.json` in the Code Polishy checkout.
The `typescript-go` template is an example for a genuinely mixed application,
not a directory convention to impose blindly.

Replace every placeholder. Define modules around concept ownership and stable
boundaries, not one module per arbitrary directory. Every executable file must
belong to exactly one module. `dependsOn` contains allowed direct internal
dependencies and must remain acyclic.

Use actual project capabilities. Do not declare `ui`, `visual`, `content`, or
another capability solely to silence or trigger a preferred test. Capabilities
describe the product surface and compile into evidence obligations.

Generated source remains governed. Exclude only dependencies, immutable vendor
trees, archives, and outputs genuinely governed elsewhere. Do not hide source,
manifests, lockfiles, or workflows to make inventory green.

Run early and repeatedly:

```sh
code-polishy list-files --all
code-polishy doctor
```

Use their exact findings to refine ownership and coverage.

Declare separately owned repositories, directories, files, and services under
`portability.externalInputs`. Do not preserve an implicit sibling-checkout
assumption merely because it works on the current machine. If an optional input
uses warning behavior, require visible resolved-source/compatibility diagnostics
and disable only the affected feature; never render a failed integration as a
legitimate empty result. Attach a quick fixture contract suite and a distinct
ordinary full behavior suite as described in
`docs/policies/portability.md`.

## 5. Reuse policy-owned tools and add only project-specific providers

Allow source and dependency evidence to activate the shared Go, Rust, Shell, Ruff,
Vulture, `ty`, Node/TypeScript, React, Electron, and OSV behavior. Do not copy
equivalent commands into target JSON.

Add target `checks` only for facts that cannot be shared safely, such as:

- architecture facts beyond native or installed language-pack analysis;
- a production build;
- a frozen workspace install or generated-lock consistency check;
- a domain-specific content/schema validator;
- a repository secret/SAST, license, or provenance scanner;
- an unusual artifact producer that emits the first-class manifest contract.

Every provider must execute a real contained argument-array command, declare
the modules and capability it covers, have a bounded timeout, and fail when its
evidence is missing. It must not auto-install packages during a policy check.

The installed release supplies the Go toolchain, ShellCheck, staticcheck,
deadcode, govulncheck, Rust/Cargo/rustfmt/Clippy, Nextest, Ruff, Vulture, its carried CPython runtime, `ty`, OSV-Scanner, and
the sealed JavaScript tooling. Do not add target-local copies of those tools or
ask a target dependency to satisfy shared coverage. A missing or corrupted
shared tool means the locked release must be installed or repaired; it is not a
target dependency gap.

For governed Rust inputs, run `./code-polishyw install-rust` to install the
exact optional tools selected by the existing core release. An absent installation
blocks required Rust checks; do not add exclusions, replacements, or relaxed
policy to avoid setup.

For Rust unit and integration suites, use the native `rust` selector described in
[Rust test evidence](design/rust-tests.md). Preserve Cargo workspace default
members and features unless the suite deliberately selects alternatives. Prepare
the reviewed Cargo lock and dependency cache before frozen checks or tests. Native
unit/integration evidence does not establish doctest coverage: declare a separate
suite with `rust.doctests: true` for compiler-owned documentation examples. It
preserves compile-fail, compile-only, expected-panic and ignored semantics.
Benchmark and live-provider workflows still need their own explicit evidence and
authorization.

Use existing target tools where honest for genuinely project-specific
providers. If such a provider requires a new or updated target dependency,
that dependency change is not authorized by the adoption request. First show:

- the project-specific capability the dependency would provide;
- the exact proposed version and dependency group;
- the repository's pinned package-manager command;
- the manifest and lockfiles that would change; and
- why existing target dependencies cannot provide the capability.

Wait for explicit approval before editing the target manifest or lockfile. If
approved, generate the candidate lock without lifecycle scripts and run
`code-polishy dependency-review --base <merge-target>` before the normal frozen
installation.

Optional supplemental mutation engines are not part of baseline adoption. The
one-time setup wizard presents the choice, but the agent installs or configures
no engine unless the repository already requires its mutation kind or the owner
selects mutation hardening. After the wizard, do not re-propose it. A new runtime
architecture, commercial service, credential, or substantial product dependency
remains a separate material choice: report it and request direction rather than
silently choosing one.

## 6. Define honest tests at each scale

Every module needs a quick focused suite exercising its stable boundary. Every
repository needs a repository-scoped full suite. Declared capabilities add
their documented integration, contract, component, browser, visual, E2E, or
content requirements.

Prefer existing modular commands. When the test runner supports safe path,
package, project, tag, or workspace selection, expose it through module suites.
Do not create a source-text assertion, empty test, unconditional skip,
pass-with-no-tests flag, or `echo` wrapper to satisfy coverage.

Mutation testing is optional. Do not install a mutation engine merely to make
an adoption complete. Reuse an already pinned target mutation tool when the
repository already declares mutation suites, or configure mutation only after
the owner explicitly chooses that supplemental hardening.

If a selected mutation engine cannot be installed without violating the
target's dependency, release-age, provenance, trust, or build-script policy,
skip mutation testing. Do not add an exception, weaken the supply-chain policy,
or build a repository-owned mutation runner as an adoption workaround. An
unavailable optional engine is not a blocker unless the target explicitly lists
its mutation kind in `tests.requiredSupplementalKinds`; in that case, report
the conflict and ask the owner whether to remove the opt-in requirement.

When a mutation suite is deliberately declared, it must:

- pin the mutation engine exactly;
- prove baseline tests run and pass;
- mutate production code in a disposable copy or worktree;
- invoke the tests capable of observing the mutations;
- fail its configured efficacy or mutant-coverage threshold;
- report survived and uncovered mutants;
- restore or discard all mutated state reliably.

Declaring the suite makes it policy-owned local hardening. The ordinary gate
deliberately excludes supplemental work. A declaration or
`tests.requiredSupplementalKinds` does not make initial adoption run it.

If governed `.feature` files exist, connect them to a real full acceptance suite
so the specifications execute. Supplemental acceptance-data mutation remains
optional local hardening and, when selected, follows the same explicit trigger
rule. Credentialed, destructive, production-mutating, and live-provider probes
remain external approval gates. Do not keep decorative Gherkin.

## 7. Install canonical agent guidance and workspace hygiene

Install the canonical guidance once:

```sh
code-polishy agents install
```

The locked release owns the canonical `AGENTS.md` prefix. The command creates a
missing file and accepts an exact prefix followed by an optional valid final
`## Project principles` section. It preserves and reports a noncanonical prefix
or malformed principles section. The same validated transaction appends the
exact `/.code-polishy-reports/` and `/.code-polishy-artifacts/` rules to the
repository's root `.gitignore` when needed while preserving existing project
rules, line endings, and file mode. The same transaction installs
`code-polishyw` and `code-polishyw.ps1`. Those wrappers let a developer run one
setup command after cloning, then dispatch the exact locked release without
depending on `PATH`. A wrapper already carrying the managed marker is repaired;
an unrelated existing wrapper is preserved as an explicit conflict.
Use `agents sync` after later Code Polishy upgrades; it requires an existing
file, replaces only the stale canonical prefix, preserves valid project
principles byte-for-byte, and repairs missing report or artifact ignore rules
and stale managed wrappers. Code Polishy no longer creates or requires
`CLAUDE.md`; install and sync remove only the exact obsolete managed import or
redirect and leave any custom file untouched. `agents check` and
`doctor` reject a missing rule or invalid principles section. Do not
hand-copy or duplicate the canonical policy text.

Keep canonical guidance compact and limited to durable rules used across tasks.
`code-polishy docs` lists, searches, and reads the permanent documentation
carried by the exact running release, including command procedures, policy
rationale, and edge-case detail.

The resulting guidance should make these execution boundaries clear:

- exact/module/changed tests are routine during implementation;
- ordinary Markdown-only changes are formatted and validated without
  application tests or a user authorization prompt;
- ordinary interactive edits use the caller's checkout and finish with a
  coherent verified commit; task sessions are for requested isolation or
  unattended work;
- `test-levels` is read-only;
- when checkpoint review or an accepted verification record is needed, agents
  run `checkpoint-gate --base <previous-checkpoint>` after commit; it replaces
  the same completion checks and changed-scope tests. Branch longevity alone
  does not select a checkpoint;
- at a separately established genuine merge or release checkpoint, agents
  resolve a trusted merge target and run `merge-gate --base <merge-target>` so
  Code Polishy selects documentation, recommended, or full execution without a
  user choice, and they do not immediately precede it with `test --changed` for
  the same candidate;
- candidates with selected behavior review use a review subagent with no inherited
  conversation, red/green proofs, and a receipt before either checkpoint or
  merge gate; both gates independently rerun cited proofs, and the primary agent
  or harness keeps the subagent packet-only and preserves report custody;
- local supplemental mutation and risk work is `NOT RUN` unless the caller
  explicitly requests it, a checked-in workflow explicitly invokes it for that
  event, or the stable-candidate release checklist selects it; only
  credentialed, destructive, production-mutating, and live-provider probes
  remain external approval gates;
- policy upgrade planning and lock cutover do not select a gate; run ordinary
  verification separately when the surrounding task or delivery requires it.

## 8. Integrate CI without inventing credentials

Inspect existing CI before adding a workflow. Reuse the repository's frozen
dependency bootstrap, then pass the exact trusted pull-request base or
push-before SHA to the same installed command used locally:

```sh
code-polishy merge-gate --base "$TRUSTED_BASE_SHA"
```

This command also governs the first adoption change. If the configured policy
path is exactly absent at the base, the valid candidate configuration and lock
govern a forced full gate. A malformed base policy, removal from a governed
base, or missing candidate policy or lock fails closed; none is treated as an
unmanaged baseline.

All actions and containers must satisfy Code Polishy pinning rules. Do not add a
floating GitHub Action merely for convenience.

Declare `verification.finalGateOwner` as `ci` when this checked-in workflow owns
the delivery gate; omission means `local`. CI may use either a runner with the
locked release installed or the official image at an exact OCI digest. The
image carries the same verified release and runs the same command from the
checkout; registry authentication and mirroring remain CI-owned. A check never
downloads Code Polishy or chooses a fallback release.

## 9. Establish the baseline without hiding debt

Iterate from narrow deterministic checks toward the policy-selected ordinary
gate. When adoption work changes only ordinary Markdown, run
`code-polishy format --git-changes` and skip the application commands below:

```sh
code-polishy doctor
code-polishy check --all
code-polishy test --changed
code-polishy supply-chain --offline
code-polishy gate
```

`gate` runs ordinary verification and leaves local supplemental hardening `NOT
RUN` unless an explicit hardening trigger selects its separate command. If it
fails,
diagnose and rerun the smallest failing command until repaired; do not
repeatedly rerun every expensive suite while debugging.

Fix safe deterministic defects within the adoption change. Do not undertake a
large architectural migration, replace a test framework, or change product
behavior merely to obtain a green result without making the decision visible.

Do not invent broad exceptions. If existing debt cannot be repaired safely in
the adoption, propose an exact finding/path/subject exception with a named
owner, concrete rationale, and near expiry. Because ownership and debt policy
are human facts, request approval before using that exception to complete the
baseline.

Dependency vulnerability and release-age decisions use the separate
agent-owned assessment contract in the [Supply-chain Policy](policies/supply-chain.md).
Do not request human sign-off for those technical assessments.

## 10. Record supplemental hardening status

Supplemental hardening is not an initial-adoption step. After the ordinary gate
is green, inspect the declared supplemental suites and report `NOT RUN` unless
the caller explicitly requests them or a checked-in workflow explicitly invokes
them for that adoption event. The release checklist separately selects its one
stable-candidate run. When one of those triggers applies, use the separate
policy-owned stage:

```sh
code-polishy test-levels --base origin/main
code-polishy test --supplemental
```

`test-levels` is read-only and executes no supplemental suites. A selected
`test --supplemental` runs every declared supplemental suite. Credentialed,
destructive, production-mutating, and live-provider probes remain external
approval gates.

## 11. Verify and hand off

Before finishing:

1. Confirm `git diff --check` and target-specific formatting are clean.
2. Confirm `.code-polishy.lock.json` names the reported version and release
   digest and that `code-polishy version` agrees.
3. Confirm no placeholder command, broad exclusion, credential, generated
   mutation, or policy tool output was committed accidentally.
4. Finish required verification and commit remaining task-owned changes unless
   the caller explicitly requests an uncommitted handoff. During long adoption
   tasks, make progress commits at meaningful milestones, roughly every one to
   two hours of active editing, following the [agent workflow](agent-workflows.md).
   Those checkpoints may contain unfinished work; record remaining work and
   verification status in their messages. Do not push or publish unless
   explicitly requested.

The final response must include:

- locked Code Polishy version and release digest;
- modules, dependency edges, capabilities, and conditional activations;
- project-specific providers and why they remain local;
- test profiles and exact commands actually run;
- ordinary gate result;
- supplemental hardening result, or `NOT RUN` with its unselected trigger, and
  any external approval gate;
- approved exceptions and expiry, if any;
- remaining external blockers such as a CI runner without the locked release.

## Upgrades

When asked to upgrade Code Polishy, the AI agent should:

1. read the outgoing locked instructions and preserve the working tree; those
   instructions govern until the lock cutover;
2. [obtain the published release's exact HTTPS publication-index URL and
   SHA-256](installation.md#find-a-release-index-and-digest); never select
   floating `main`, a mutable channel, an unpublished candidate, or an unpinned
   index;
3. for an outgoing v2 lock, run
   `upgrade plan --index URL --sha256 DIGEST` through a release that implements
   the upgrade protocol. If the outgoing release predates that command or cannot
   read the incoming manifest schema, verify the current-host archive against
   the authenticated index, use its own engine to install it beside the outgoing
   release, and invoke the installed incoming binary directly. Follow the
   [bootstrap commands](installation.md#the-target-lock) rather than the
   repository wrapper, which still selects the outgoing release;
4. inspect its authenticated capability delta and its added, removed, and
   changed diagnostics. The terminal shows the first eight; the reported plan
   file records every one with its rule, path, and message, plus its line and
   subject when the outgoing release is newer than 0.31.8. The incoming release
   cannot run other commands before cutover, so read new findings there.
   Planning may install the immutable candidate and write
   managed evidence, but it must not change the target lock or application
   source;
5. read every intervening `CHANGELOG.md` entry. Fix newly exposed issues and
   create a new plan when appropriate, or retain them and use the explicit
   `--accept-new-findings` acknowledgment;
6. use the incoming binary to run the reported `upgrade apply --plan PATH`
   command; it revalidates both diagnostic snapshots and transactionally
   synchronizes managed guidance and wrappers before replacing the lock last;
7. read the incoming `agent-workflows` guide and capture the caller's exact
   request when it requires capture, then update target configuration directly
   for changed requirements;
8. run only the checks selected by the surrounding source task or delivery
   workflow. The upgrade itself requires neither issue cleanup nor a full gate;
9. report supplemental hardening as `NOT RUN` unless the caller explicitly
   requests it, a checked-in workflow explicitly invokes it for that upgrade
   event, or the stable-candidate release checklist selects its one final run;
   report a selected hardening result separately from external gates;
10. commit the new lock and required target changes together unless the caller
    explicitly requests an uncommitted handoff;
11. never let CI or an application install choose a release the lock does not
    name.

For a pre-v2 lock, do not ask the incoming release to parse or migrate it.
Preserve its bytes through Git or a temporary file outside the repository,
install the exact published incoming release, remove
`.code-polishy.lock.json`, and invoke the incoming binary directly:

```sh
<incoming-code-polishy> lock --index <https-index-url> --sha256 <index-sha256>
<incoming-code-polishy> agents sync
```

Then read the intervening changelog and incoming workflow, update configuration
for changed requirements, run the checks selected for the upgrade, and commit
the replacement lock with its managed adoption updates. This path intentionally
has no automated v1 migration or outgoing diagnostic comparison; Git retains
the rollback path.
