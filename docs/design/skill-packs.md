# Skill Packs

## Purpose and authority boundary

Code Polishy owns skill pack distribution, integrity verification, deterministic
selection, and declared routing constraints. Host agents and skill scripts own
LLM execution. Core Code Polishy remains deterministic, offline-capable after
setup, and free of LLM calls.

Skill selection extends existing repository surfaces rather than introducing a
parallel tool, lockfile, or guidance file:

- `.code-polishy.json` declares repository policy: enabled skill packs (with
  attributable owner approval) and trigger rules. The core engine hardcodes no
  skill pack, skill name, or default trigger.
- `.code-polishy.lock.json` pins each declared skill pack's exact version,
  installed-tree digest, remote archive metadata, and compact skill descriptors
  independently of `codePolishyVersion`.
- `design-context` is the single pre-edit discovery surface for applicable
  skills alongside mapped design rationale, operational handoffs, and behavior
  review requirements.
- Managed `AGENTS.md` remains the single always-on control plane within its
  5 KiB (`5,120` CRLF bytes) canonical cap in
  `internal/agents/project_principles.go`. Phase 1 folds skills into the
  existing `design-context` bullet of `templates/AGENTS.md` (retaining
  `"missing"` for reuse semantics: `- Retrieve missing rationale, review, and
skills via \`design-context\`; read returned paths.`, trimming redundant
words in adjacent phrasing so the `internal/agents`5 KiB test passes) and
documents the full lookup, reuse, and no-reentry rules in`docs/agent-workflows.md`.

## Pack storage, pinning, and lifecycle

### Relation to language packs

Existing language packs (`packs[]` in `.code-polishy.json`) install from local
`--source` checkouts without remote downloads and never modify
`.code-polishy.lock.json`. Skill packs require remote archive setup across
developer machines and CI, so they pin archive, digest, and compact descriptor
metadata in `.code-polishy.lock.json` under `skillPacks[]` while
`.code-polishy.json` references them by name and records owner approval.

Both pack types share common low-level tree staging, read-only publish, and
`installation-receipt.json` verification primitives factored out of
`internal/pack`, while keeping pack-specific manifest validation and storage
roots separate:

- **Validated identity, resolved-root isolation, and single store lock:** Pack
  `name`, `version`, and `treeDigest` reuse the existing pack identifier,
  semantic version, and 64-hex SHA-256 constraints (`internal/pack/manifest.go`)
  before any storage path is constructed. Skill packs install at
  `<skill-pack-root>/<name>/<version>/<treeDigest>`
  (`$XDG_DATA_HOME/code-polishy/skill-packs` or
  `~/.local/share/code-polishy/skill-packs` on Unix;
  `%LOCALAPPDATA%\CodePolishy\skill-packs` on Windows), separate from
  `<data-root>/packs` for language analyzers. Code Polishy never writes skill
  packs into `~/.agents/skills/` or `<repo>/.agents/skills/`: before staging or
  publishing, Code Polishy resolves `<skill-pack-root>` and rejects any store
  path located beneath or redirected via symlink/junction into either ambient
  skill directory, as well as any symlinked or junctioned ancestor inside
  `<skill-pack-root>`. Mutations serialize on one shared store lock
  (`<skill-pack-root>/.store.lock`).
- **Authenticated archive bounds and cross-platform `treeDigest`:** Archive
  downloads require HTTPS `.zip` URLs, reuse the HTTPS redirect restrictions in
  `internal/release/indexed_release.go`, and enforce hard acquisition limits
  (16 MiB compressed archive, 64 MiB total uncompressed tree, 500 regular files).
  Initial lock acquisition caps download bytes at 16 MiB, verifies the
  caller-supplied `--sha256` before extraction, and records the measured
  `archive.size`; subsequent `setup` downloads enforce exact `archive.size` and
  `archive.sha256` before extraction. Archives must place `skill-pack.json` at
  the `.zip` root (no `<repo>-<tag>/` wrapper directory) and must not contain a
  pre-existing `installation-receipt.json` (rejected in both `.zip` and
  `--source` inputs). Extraction bounds every entry via `io.LimitReader` (never
  trusting ZIP headers alone) and rejects symlinks, parent traversal, absolute
  paths, and case-colliding relative paths. To keep `treeDigest` identical
  across Unix and Windows, `installation-receipt.json` derives
  `executable: true` solely from `skill-pack.json` `scripts[]` rather than
  filesystem or ZIP mode bits.
- **Atomic publication and fail-closed corruption handling:** Installation stages
  into a temporary directory inside `<skill-pack-root>`, verifies
  `skill-pack.json` matches the locked `name`, `version`, and pinned skill
  descriptors, verifies the computed `treeDigest`, and publishes atomically by
  renaming into the absent `<treeDigest>` destination as read-only (`0o555`
  directories, read-only files). Matching existing `internal/pack/install.go`,
  the pilot fails closed if an existing `<treeDigest>` target is corrupt,
  printing its exact path and recovery instruction (safely remove that read-only
  directory, then re-run `./code-polishyw setup`). Skill `scripts[]` must write
  any runtime state outside the pack tree.
- **Bounded streamed verification and descriptor parity on read:** Verifying an
  installed skill pack checks resolved-root and ancestor containment, reads
  `installation-receipt.json` with a hard 1 MiB cap (never unbounded
  `os.ReadFile`), checks entry count (`<= 500`) and `treeDigest`, rejects
  symlinks or unexpected files, stream-hashes every listed file via
  `io.LimitReader` against its declared length and the 64 MiB aggregate pack
  cap, and compares the verified `skill-pack.json` descriptors against the
  locked `skillPacks[].skills[]` descriptors—failing closed immediately on any
  mismatch, drift, or overrun.

### Skill pack manifest (`skill-pack.json`)

Each skill pack root contains `skill-pack.json` (`manifestVersion: 1`,
digest-bound through `installation-receipt.json`; no separate signature format).
Phase 1 supports `direct-only` routing exclusively:

```json
{
  "manifestVersion": 1,
  "name": "riteofstring-skills",
  "version": "1.2.0",
  "skills": [
    {
      "id": "supervise",
      "entrypoint": "supervise/SKILL.md",
      "scripts": [],
      "canInvokeSiblingSkills": true,
      "supportsRoutingControl": true,
      "directInvocation": "supervise"
    },
    {
      "id": "builder",
      "entrypoint": "builder/SKILL.md",
      "scripts": ["builder/scripts/gate.py"],
      "canInvokeSiblingSkills": true,
      "supportsRoutingControl": true,
      "directInvocation": "builder --no-skills"
    },
    {
      "id": "systematic",
      "entrypoint": "systematic/SKILL.md",
      "scripts": ["systematic/scripts/run.py"],
      "canInvokeSiblingSkills": false,
      "supportsRoutingControl": false,
      "directInvocation": "systematic"
    }
  ]
}
```

Manifest invariants:

- Every `id` is a unique lowercase identifier within the pack (at most 64 skills
  per pack).
- Every `entrypoint` and `scripts[]` path is a clean, relative, contained
  regular file inside the pack tree.
- `canInvokeSiblingSkills` declares whether the skill has sibling-routing
  behavior; `supportsRoutingControl` declares whether it honors Code Polishy's
  `direct-only` mode.
- `directInvocation` is an opaque mode/argument directive echoed verbatim by
  Code Polishy (never parsed or executed as a command), constrained to `<= 128`
  bytes matching `^[a-z][a-z0-9]*(?:[.-][a-z0-9]+)*(?: [A-Za-z0-9._=/:-]+)*$`
  whose first token equals `<id>`. Any trailing tokens (such as `--no-skills`)
  tell the agent which mode flags to apply while following `entrypointPath`
  directly.

### Lockfile schema, approval, and CLI lifecycle

`.code-polishy.lock.json` remains `lockVersion: 2` and adds an optional
`skillPacks` array (omitted when empty, keeping repositories without skill
packs compatible with older releases; repositories that use `skillPacks`
require the minimum Code Polishy release supporting it, because `strictjson`
rejects unknown fields on earlier releases).

`skillPacks[]` holds at most 16 uniquely named entries, canonically sorted by
`name` in `parseLock` and `RenderLock` (governed by the hard 32 KiB lockfile
cap), each binding:

- `name`, `version`, `treeDigest`
- `archive`: mandatory `{ "url", "sha256", "size" }` (no source-only committed
  locks)
- `skills`: at most 64 compact descriptor entries (`id`,
  `canInvokeSiblingSkills`, `supportsRoutingControl`, `directInvocation`),
  canonically sorted by `id` in `parseLock` and `RenderLock`, so offline policy
  checks validate declared skill IDs and routing contracts without an installed
  store.

Every lock-writing operation (`skill-pack lock`, `skill-pack remove`, `lock`,
`upgrade apply`, `scanner-update --apply`) must validate that the final rendered
lock bytes are `<= 32,768` bytes **before** replacing `.code-polishy.lock.json`,
preserving the prior lock atomically if adding a pack would overflow the cap.

Lifecycle, owner approval, and preservation rules:

- **Unsigned, repository-owned preservation:** Unlike release-signed `scanner`,
  `skillPacks[]` is an unsigned, repository-owned section. `code-polishy lock`,
  `upgrade plan`, `upgrade apply`, and `scanner-update --apply` preserve
  `skillPacks[]` verbatim across release rewrites; `sameCapabilityRelease`
  (`internal/release/capability_delta.go`) strips `SkillPacks` alongside
  `Scanner` so independent skill-pack updates do not invalidate stored
  capability-upgrade delta records; and `gateRunIdentity` includes
  `lock.SkillPacks` in `ConfigurationSHA256` so lock changes invalidate cached
  gate passes.
- **Attributable owner approval:** Because skill packs introduce agent
  instructions and executable `scripts[]` from remote archives, every declared
  entry in `.code-polishy.json` `skills.packs[]` records an explicit owner
  approval object (schema-optional in `code-polishy.schema.json` so missing
  approvals report as post-load policy findings rather than exit-2 load
  failures):
  ```json
  {
    "name": "riteofstring-skills",
    "approval": {
      "approvedBy": "owner-name",
      "version": "1.2.0"
    }
  }
  ```
  `approval` records an attributable owner decision (without mirroring
  `treeDigest` from `.code-polishy.lock.json`, keeping the lock as the single
  authoritative digest). Mirroring the `risk-accepted` ownership rule in
  `AGENTS.md`, agents may write or update `approval` only after explicit owner
  acceptance; the PR diff and `dependency-review`'s `SKILL PACK REVIEW` table
  (showing `name`, `version`, archive URL host, `treeDigest`, and approval
  status, tolerating absent or older `--base` locks) are the human review point.
  Registry age and OSV advisory lookups do not apply to arbitrary HTTPS `.zip`
  skill packs.
- **Mandatory pre-approval malicious code & instruction audit:** Regardless of
  who authored a skill pack (including `riteofstring-skills` and the adoption
  preset), `docs/agent-workflows.md` and `docs/ai-adoption.md` require a
  two-agent security audit before asking the owner to approve installation or an
  upgrade—unless the owner explicitly instructs the agent to skip this step:
  1. Run `code-polishy skill-pack inspect --url ... --sha256 ... --output-dir DIR`
     (into a fresh private directory outside `<repo-root>` and ambient skill
     paths) and have the primary agent inspect every `SKILL.md` (prompt
     injection, data exfiltration, hidden routing/instruction overrides) and
     every script in `scripts[]` (malicious code, unexpected network,
     credential, or filesystem access).
  2. Have at least one **second independent agent** (fresh context; different
     model family when available) thoroughly audit the same inspected files.
  3. Present both audit summaries to the owner before recording
     `skills.packs[].approval` and running `skill-pack setup`.
     Code Polishy itself remains deterministic and LLM-free: it supplies
     `skill-pack inspect` and refuses installation without `approval`, while the
     agent workflow governs the two-agent audit.
- **Exact enforcement scope by command:**
  - **Full bidirectional correspondence** (`check`, `doctor`, `supply-chain`,
    `dependency-review`, `merge-gate`): enforces that every `skills.packs[]`
    entry has a matching lock entry and matching `approval.version`, no
    unreferenced orphan lock entries exist, no `skills.default` or `rules[]`
    reference undeclared packs (including when `skills.packs` is `[]`), and all
    referenced skills satisfy the `direct-only` contract offline.
  - **Locked entries only** (`skill-pack setup`): exits `0` immediately when
    `lock.SkillPacks` is empty; otherwise verifies that every locked
    `skillPacks[]` entry has a matching `skills.packs[].approval` before
    installing.
  - **Selected entries only** (`design-context`): verifies approval, tree
    integrity, and descriptor↔manifest parity only for packs required by
    selected skills; unrelated unapproved or missing packs do not block
    unrelated lookups.
- **CLI commands** (registered in `docs/capabilities.json`):
  - `code-polishy skill-pack inspect --url HTTPS_ZIP_URL --sha256 DIGEST [--output-dir DIR]`
    (or `--source PATH`; exempt from `RequireLockedRelease`): downloads and
    verifies under the 16 MiB / 64 MiB / 500-file bounds without mutating the
    lock or private store, prints `skill-pack.json`, `treeDigest`, and
    file/script inventory, and when `--output-dir DIR` is provided rejects any
    existing path, `<repo-root>`, or resolved ambient skill directory, creates
    a new private directory (`0o700`), and extracts the verified tree for
    pre-approval security audit.
  - `code-polishy skill-pack lock --url HTTPS_ZIP_URL --sha256 DIGEST`:
    downloads within the 16 MiB bound, verifies SHA-256 before extraction,
    computes `treeDigest` and compact skill descriptors, validates rendered
    lock size `<= 32,768` bytes, and atomically writes `.code-polishy.lock.json`
    via `RenderLock` under `release.LockRepository` **without** publishing into
    `<skill-pack-root>`.
  - `code-polishy skill-pack lock --preset NAME`: verifies the release-shipped
    preset file (`templates/skill-presets.json`) against `Manifest.Identity()`
    (`skillPresetSha256`), validates rendered lock size `<= 32,768` bytes, and
    writes the complete canonical preset lock entry via `RenderLock` under
    `release.LockRepository` without requiring network access.
  - `code-polishy skill-pack setup [--offline]` (meta-command, bypassing
    `policy.Load` and `engine.Open`, validating config JSON uniqueness with
    `schema.ValidateUniqueJSON` and honoring `--config` containment): exits `0`
    immediately when `lock.SkillPacks` is empty. Otherwise verifies that every
    locked `skillPacks[]` entry has a matching `skills.packs[].approval`,
    acquires `<skill-pack-root>/.store.lock`, and verifies or installs each
    approved pack (checking tree hashes and descriptor↔manifest parity on
    cached entries). `--offline` verifies pre-populated entries and warns if
    absent without downloading.
  - Follow-up CLI commands (Phase 1b): `skill-pack install --source PATH`
    (inert local cache population exempt from `RequireLockedRelease`, never
    activated without lock+approval) and `skill-pack remove --name NAME` (under
    `release.LockRepository`).
- **Wrapper reconciliation:** Both `code-polishyw` and `code-polishyw.ps1`
  replace their `ready` / `Test-Ready` early-exit short-circuit so when the
  release binary is already ready, they skip only release acquisition, preserve
  the existing `"already ready"` status output, and dispatch
  `"$launcher" --repo-root "$repo" skill-pack setup` (passing `--offline` for
  `setup --source PATH`, and skipping skill-pack setup only when the caller
  explicitly passes `--no-skill-packs`—never inferring from ambient `CI`
  environment variables).
- **Validation across `check`, `doctor`, and CI/OCI:**
  - `check`, `doctor`, `supply-chain`, and gates validate full config↔lock
    correspondence offline using the pinned descriptors. Offline checks without
    installed packs validate declared lock descriptors only; on-disk
    descriptor↔manifest parity is enforced whenever a pack is installed or
    selected by `design-context`.
  - `doctor` reports on-disk tree verification per pack as non-blocking
    `notes[]` entries (`verified` when `<treeDigest>` passes bounded streamed
    hash + descriptor verification, `unverified` when absent in offline CI/OCI
    or a fresh checkout) so `merge-gate` does not fail in sealed OCI images;
    `doctor` emits a blocking `error` finding only on `failed` (corrupt
    installed tree or manifest mismatch with locked descriptors) or
    config↔lock/approval errors.

## Configuration and deterministic selection

Repositories configure skill packs and trigger rules under an optional
top-level `skills` object in `.code-polishy.json` (at most 64 uniquely named
rules). Declining skill packs records `"skills": { "packs": [] }` explicitly
(with no `default` or `rules`).

Example repository configuration with custom module and path rules:

```json
{
  "skills": {
    "packs": [
      {
        "name": "riteofstring-skills",
        "approval": {
          "approvedBy": "owner-name",
          "version": "1.2.0"
        }
      }
    ],
    "default": {
      "pack": "riteofstring-skills",
      "skill": "supervise"
    },
    "rules": [
      {
        "name": "high-risk-core",
        "pack": "riteofstring-skills",
        "skill": "builder",
        "supersedesDefault": true,
        "when": {
          "modules": ["auth", "billing"]
        }
      }
    ]
  }
}
```

### Selection and routing semantics (Phase 1: `direct-only`)

- **Candidate-path evaluation (never `selection.Files`):** Skill selectors
  (`when.paths`, direct `when.modules` owners, and `skills.default`) evaluate
  against `selection.Candidate.Paths()` plus `selection.Requested.Modules`
  (matching `contextRequiredFeatures` and `ClassifyDocumentationCandidate`),
  never `selection.Files`—preventing deletions or policy-sensitive edits
  (`go.mod`, `.code-polishy.json`) under `--git-changes`/`--staged` from
  expanding to `repo.AllFiles()`, while still catching pure-deletion edits in
  governed modules.
- **Direct-only contract:** Every selected skill in Phase 1 runs with
  `routing: "direct-only"` (no unrequested sibling auto-routing). Direct-only
  never prevents combining multiple skills explicitly selected by repository
  rules or explicitly requested by the user alongside a matched skill.
  Configuring a skill is valid only when `canInvokeSiblingSkills: false`, or
  when `canInvokeSiblingSkills: true && supportsRoutingControl: true` with a
  valid `directInvocation`. Violating this is an offline policy error in
  `check`, `doctor`, and gates. Routing compliance by host agents and skill
  scripts remains cooperative, not sandbox-enforced.
- **Selectors:** The Phase 1a pilot supports `when.modules` (exact declared
  module names matching direct owners of `selection.Candidate.Paths()` plus
  `selection.Requested.Modules`) and `when.paths` (repo-relative globs matching
  `selection.Candidate.Paths()`). Within one selector field, matching is logical
  **OR**; when both `modules` and `paths` are present in one `when` block
  (Phase 1b), matching is evaluated **per candidate path** (at least one
  candidate path owned by a listed module must also match a listed path glob).
  Phase 1b adds `when.situations` (validated by
  `policy.ValidateHandoffSituations` and matched against explicit
  `request.Situations` only, ANDed with any file/module selector). Rule names in
  `rules[]` must be unique; `"default"` is reserved.
- **No prose inference:** Only declared `when` selectors trigger rules; module
  names, filenames, commit messages, and prompt text never infer a situation.
- **Default skill (`skills.default`):**
  - Applies when `selection.Requested.Modules` is non-empty, OR when
    `selection.Candidate.Paths()` is non-empty and not classified as ordinary
    documentation-only by `ClassifyDocumentationCandidate`.
  - Suppressed on empty/`mode="none"` (`--situation`-only) lookups, ordinary
    documentation-only file selections, and whenever any matching rule sets
    `supersedesDefault: true` (default: `false`).
- **Combining skills, linear phases, and deduplication:** Multiple skills may
  be selected together (whenever `supersedesDefault` is `false`). `skills.default`
  and each rule in `rules[]` accept an optional `phase`
  (`"intake" | "work" | "verify"`, default `"work"`). Matched skills are ordered
  deterministically by phase (`intake` → `work` → `verify`), and within each
  phase `skills.default` (`rules: ["default"]`) precedes matching `rules[]` in
  declaration order—enabling clean linear pipelines (for example `ambition` in
  `intake` → `supervise` in `work` → `council` in `verify`) as well as additive
  combinations in the same phase. Multiple matches targeting the same
  `(pack, skill)` merge into one entry at its earliest phase/appearance
  position, preserving declaration order for `rules` and `matchReasons`.

### Selection examples

- Ordinary edit to `internal/engine/report.go` (outside `auth`/`billing`):
  selects `[("riteofstring-skills", "supervise")]`, `routing: "direct-only"`,
  `invocation: "supervise"`.
- Edit to `internal/auth/session.go`: matches `high-risk-core`
  (`supersedesDefault: true`), selecting `[("riteofstring-skills", "builder")]`,
  `routing: "direct-only"`, `invocation: "builder --no-skills"`.
- Deleting `docs/README.md` under `--git-changes`: selects `[]` (no expansion to
  `repo.AllFiles()`).

## Discovery through `design-context`

`design-context` resolves `skills` from the same selection it already computes
for design documents, handoffs, and behavior review:

- **When lookup runs, reuse, and no-reentry rule:** When `skills` is configured,
  an agent performs one `design-context` lookup per task scope before edits and
  reuses the result while release, policy, scope, explicit situations, mappings,
  documents, and locked skill pins stay unchanged (re-running if scope or
  explicit situations change). An agent already executing a selected skill—or
  acting as a delegated child or checker spawned by one—does **not** re-enter or
  restart selected skills.
- **Scoped verification:** Following `docs/design/design-context.md`,
  `design-context` evaluates matching rules first and verifies only the packs
  required by selected skills: exact `skills.packs[].approval`, resolved-root
  and ancestor containment, bounded streamed on-disk tree integrity, **and**
  exact parity between locked `skills[]` descriptors and the verified installed
  `skill-pack.json`. Unselected missing or unapproved packs do not block
  unrelated lookups.
- **Missing, unapproved, drifted, or corrupt selected pack:** Fails closed with
  a structured finding naming the pack, version, and recovery command
  (`./code-polishyw setup`, or recording approval when missing) rather than
  falling back to ambient or global skills.
- **Direct-path execution rule (no ambient bypass):** Because pinned packs live
  outside `~/.agents/skills/`, `policyNote`, `templates/AGENTS.md`, and
  `docs/agent-workflows.md` instruct agents to read each matched skill's
  verified `entrypointPath` directly, apply `invocation` as the mode/argument
  directive while following `SKILL.md` (for example reading `supervise/SKILL.md`
  in direct mode for `"supervise"`, or reading `builder/SKILL.md` with
  `--no-skills` for `"builder --no-skills"`), run only returned `scriptPaths`,
  honor the no-reentry rule, and never invoke ambient skills by bare name
  through host skill loaders.
- **JSON packet (`schema/code-polishy-report.schema.json`):** Extends
  `repositoryContext` with an optional `skills` object (omitted when `skills`
  is unconfigured or `packs` is empty; counted within
  `MaximumContextDocumentSetBytes`) containing:
  - `selected`: ordered list of matched entries, each with `pack`, `version`,
    `treeDigest`, `skill`, `phase` (`"intake" | "work" | "verify"`), `rules`
    (`string[]`), `matchReasons` (array of `{ "kind", "value" }` in declaration
    order), `routing` (`"direct-only"`), `invocation` (verbatim
    `directInvocation`), `entrypointPath` (verified absolute path to
    `SKILL.md`), and `scriptPaths` (verified absolute paths).
  - `availableSituations`: sorted list of distinct `when.situations` identifiers
    declared in `.code-polishy.json` (Phase 1b; advisory discovery only).
  - `policyNote`: concise machine-readable directive requiring agents to read
    `entrypointPath` directly, apply `invocation`, run only `scriptPaths`, avoid
    ambient skill loaders, and skip re-entry if already inside or delegated by a
    selected skill.
- **Bounded human output:** Prints matched `(pack, skill)` IDs, pack version,
  match reasons, `routing`, `invocation`, verified `entrypointPath`, and
  verified `scriptPaths`—never dumping full skill bodies inline.
- **Non-execution:** `design-context` never executes skill scripts, invokes
  LLMs, or hashes local working-tree state.

## First-install adoption wizard and default preset

The core engine contains no hardcoded skills or packs. First-install adoption
(`docs/ai-adoption.md`) adds one choice to the bundled setup wizard (displaying
the preset's exact version, `treeDigest`, archive origin, and default direct
invocation so owner acceptance is informed) and extends its "Invocation"
authorization list to authorize downloading the release-pinned skill-pack
archive when the owner accepts the preset:

| Choice                              | Default                                                        | Recommendation rule                                                                                                                                                                                                                                    |
| ----------------------------------- | -------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Skill packs and triggers (`skills`) | `riteofstring-skills` preset (`supervise` direct-only default) | Keep the `riteofstring-skills` preset for agent-governed repositories that want versioned, trigger-driven workflows without ambient skill drift. Record `"skills": {"packs": []}` when the owner declines or when offline without a cached/local pack. |

Exact starter `skills` JSON written by the preset (no repo-specific module rules
until the owner adds them):

```json
{
  "skills": {
    "packs": [
      {
        "name": "riteofstring-skills",
        "approval": {
          "approvedBy": "<owner>",
          "version": "<preset-version>"
        }
      }
    ],
    "default": {
      "pack": "riteofstring-skills",
      "skill": "supervise"
    },
    "rules": []
  }
}
```

Preset custody, manifest version transition, and bootstrap rules:

- **Manifest version 9 release identity:** Bump `release.ManifestVersion` from
  `8` to `9` and bind one canonical preset file (`templates/skill-presets.json`,
  containing the preset lock entry and starter snippet) via a version-gated
  `skillPresetSha256` field (included in `Manifest.Identity()` only when
  `ManifestVersion >= 9`, matching `capabilityCatalogSha256` at `>= 6`, and
  rejected when non-empty on `< 9`). Propagate `skillPresetSha256` through
  `Manifest`, `manifestDocument`, and `capabilityManifestIdentity`, and add
  `manifestToolsV8` (including `Deadcode`) in `internal/release/launcher_manifest.go`
  so `0.35.x` (`ManifestVersion: 8`) releases continue parsing cleanly during
  launcher checks and `upgrade plan` handoff. This chains trust from the locked
  `releaseDigest` → `Manifest.Identity()` → `templates/skill-presets.json`
  without rehashing inside one trusted operation or discovering mutable URLs.
- **Explicit write, security audit, and bootstrap:** When the owner accepts the
  preset, run the mandatory two-agent malicious code and instruction audit via
  `code-polishy skill-pack inspect` (unless the owner explicitly waives it),
  write the starter `skills` section (with `approval` populated from the
  owner's acceptance) into `.code-polishy.json`, run
  `code-polishy skill-pack lock --preset riteofstring-skills` (writing the
  canonical lock entry via `RenderLock` with no network required), and run
  `code-polishy skill-pack setup` **before** running bootstrap
  `design-context --situation adoption`. Declining writes
  `"skills": { "packs": [] }` explicitly so repairs distinguish a decline from
  a newly introduced choice.
- **Advisory update visibility:** Repairs and upgrades preserve existing
  `skills` and `skillPacks[]` without replaying the wizard or rewriting skill
  pins. When a newer release ships an updated preset pack version differing
  from the repository's locked version, `upgrade plan` reports it as advisory
  information only.

## Honest boundaries and non-goals

- **Ambient global skills:** Installing pinned packs in `<skill-pack-root>`
  prevents host agents from auto-discovering Code Polishy's copies through
  `~/.agents/skills/` or `.agents/skills/`. It cannot stop a host from loading
  unrelated skills installed separately in a global skill directory.
- **Approval attribution:** As in `docs/design/dependency-assessments.md`,
  `approvedBy` records an attributable owner decision (written by the agent on
  the owner's explicit acceptance) rather than cryptographic proof of identity.
  For preset packs, initial content trust comes from `skillPresetSha256` in the
  release identity; for updates, the PR diff and `SKILL PACK REVIEW` are the
  human review boundary.
- **Bytes vs. execution:** Pinning verifies expected instruction and script
  bytes on disk. Runtime behavior still depends on model choice, provider
  availability, fallback behavior, and host capabilities; routing compliance in
  Phase 1 is cooperative.
- **No CI LLM execution:** CI validates configuration, approvals, lockfile
  integrity, and (when installed) pack trees deterministically. CI never runs
  LLM-backed skills.

## Phased rollout and deferred capabilities

### Phase 1a (minimal pilot): pinned distribution and `direct-only` discovery

Deliver the smallest verifiable end-to-end slice on one repository:

1. Factor shared root-confined tree staging, read-only publish, stream-bounded
   extraction (16 MiB / 64 MiB / 500 files, `indexed_release.go` HTTPS redirect
   rules, root `skill-pack.json`, no pre-existing `installation-receipt.json`),
   and bounded streamed on-disk verification + descriptor parity out of
   `internal/pack`; add `<skill-pack-root>` (rejecting resolved ambient skill
   roots), `<skill-pack-root>/.store.lock`, `skill-pack.json` validation,
   `scripts[]`-derived executable bits, fail-closed corruption handling, and
   `code-polishy skill-pack inspect|lock|setup`.
2. Add bounded, canonically sorted `skillPacks[]` (`<= 16` packs, `<= 64` skills
   per pack) to `.code-polishy.lock.json` (`lockVersion: 2`), enforce atomic
   `<= 32,768`-byte lock validation before every replacement, preserve verbatim
   across `lock`/`upgrade plan`/`upgrade apply`/`scanner-update --apply`, strip
   in `sameCapabilityRelease`, include in `gateRunIdentity`, update
   `code-polishyw` and `code-polishyw.ps1` to dispatch
   `"$launcher" --repo-root "$repo" skill-pack setup` (with `--offline` for
   `setup --source` and explicit `--no-skill-packs` for CI), make
   `skill-pack setup` an empty-lock-safe meta-command, and enforce
   `skills.packs[].approval` as post-load policy findings across `check`,
   `doctor`, `supply-chain`, `dependency-review` (`SKILL PACK REVIEW` table),
   `merge-gate`, `skill-pack setup`, and `design-context`.
3. Add `.code-polishy.json` `skills` schema (`direct-only`, `skills.default`,
   `phase`, `when.modules`, `when.paths`), candidate-path
   (`selection.Candidate.Paths()` plus `selection.Requested.Modules`) matching,
   `doctor` `verified`/`unverified` non-blocking `notes[]`, scoped
   `design-context` discovery (`schema/code-polishy-report.schema.json`,
   direct-path execution + no-reentry guidance), and the `templates/AGENTS.md`
   (within 5 KiB) + `docs/agent-workflows.md` (including the two-agent
   pre-approval security audit) + `docs/capabilities.json` updates.
4. Bump `release.ManifestVersion` to `9` with version-gated `skillPresetSha256`
   bound to `templates/skill-presets.json` (plus `manifestToolsV8` for `0.35.x`
   compatibility), wire the `riteofstring-skills` preset (`supervise`
   direct-only default) into the `docs/ai-adoption.md` wizard (default preset,
   download authorization, explicit `{"packs": []}` decline) and `upgrade plan`
   advisory, and pilot on one repository.

Phase 1a acceptance cases cover: `ManifestVersion: 8` (`0.35.x`) identity
stability and upgrade handoff, altered `templates/skill-presets.json` rejected
against `skillPresetSha256`, lockfile `skills[]` descriptor drift rejected
against a cached verified tree during `design-context` and `setup`, resolved
ambient store roots and redirected symlink/junction ancestors rejected,
oversized `> 32,768`-byte lock mutations preserving the prior lock, unrelated
unapproved packs vs missing lock entries across command scopes, and fail-closed
corrupt-tree recovery by removing the corrupt directory and re-running `setup`.

### Phase 1b (follow-ups on demonstrated need)

Add individually when real usage warrants them:

- `skill-pack install --source PATH` (inert local cache) and
  `skill-pack remove --name NAME`.
- `when.situations` (with `availableSituations` and situation-change reuse
  invalidation) and per-path `when.modules` + `when.paths` conjunction.
- Prefix-aligned store-locked skill-pack pruning coordinated from
  `cmd/code-polishy/cleanup_meta.go` (avoiding a `release` → `pack` module
  cycle).

### Phase 2 (conditional): allow-listed nesting, shared repair, and gate-level receipts

Add any of these capabilities only if Phase 1 demonstrates a concrete gap:

- **Allow-listed nested routing:** Introduce `routing: "allow-listed"` with
  pack-qualified `{ "pack", "skill" }` `allowedNestedSkills` (set-intersection
  merging on rule overlap, non-transitive `direct-only` inheritance for nested
  targets, and manifest per-mode invocations).
- **Shared quarantine-and-swap pack repair:** Add serialized quarantine repair
  shared by both language packs and skill packs if real-world store corruption
  warrants automatic in-place recovery.
- **Gate-level receipts:** Introduce `requiredAt` (`task` < `checkpoint` <
  `merge`) so `checkpoint-gate` and `merge-gate` can check receipts binding
  candidate identity, matched rule, pack `name`/`version`/`treeDigest`, `skill`
  ID, `routing`, and checks executed. A self-reported script receipt records an
  assertion rather than independent proof of execution unless an authenticated
  execution boundary produces and custodies it, and no receipt proves an LLM
  followed every prose instruction or made a sound judgment. Reuse existing
  `gate-run` storage and candidate identity patterns (treating `behaviorReview`
  as prior art only, with no dependency on its continued existence).
