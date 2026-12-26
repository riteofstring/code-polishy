# Changelog

## 0.36.0-beta.2 - 2026-12-26

- Return a verified **Available skills** menu (with 1-line descriptions parsed
  from `SKILL.md` frontmatter, verified entrypoints, invocations, and scripts)
  in `design-context` output for approved installed skill packs so agents know
  when to pick up non-default pack skills automatically.
- Format the signed `artifact-security/scanner.json` envelope with Prettier.

## 0.36.0-beta.1 - 2026-12-24

- Add Skill Packs Phase 1a: `skill-pack inspect`, `skill-pack lock`, and
  `skill-pack setup` with isolated read-only private storage, canonical
  `skillPacks[]` lockfile entries, owner-approved `.code-polishy.json`
  configuration, phased `design-context` skill discovery (`intake`, `work`,
  `verify`), `dependency-review` skill-pack reporting, and release-authenticated
  `riteofstring-skills` 1.0.0 preset support (manifest version 9).
- Remove `behavior-review` and `internal/finalstate` while preserving
  architecture reviews and `checkpoint-gate`.
- Bundle published scanner package `1.0.3` on aged Trivy `0.76.2` with a
  14-day beta reassessment window through `2027-01-04`.

## 0.35.1 - 2026-12-04

- Prepare the artifact scanner and download its vulnerability database before
  merge-gate test suites and builds. Reuse that private database for subsequent
  artifact scans, retain freshness checks, and clean up after early failures.
- Point artifact-security failures within a merge gate to the exact
  `merge-gate --base REF --resume` command so unchanged retries can reuse
  eligible passing test suites.

## 0.35.0 - 2026-11-26

- Make ordinary workflow context reusable and initialization conditional; expose
  review requirements in scoped context, support explicit planned paths, and
  preserve dirty checkouts during discovery and required pre-edit intent
  boundaries through direct behavior-review capture.
- Batch catalogue documentation reads and retrieve named sections with source
  identification, exact path aliases, atomic errors and one wrapper verification.
- Put verdicts, saved-report paths, selection and five principal blockers first;
  summarize nonblocking findings and inspect saved JSON without rerunning checks.
- Isolate formatting from unrelated security assessment and exception expiry
  while retaining write protection, syntax checks and applicable exceptions.
- Show observed suite cost and reuse reasons, separate historical receipt duration
  from current execution, and document focused-suite and eligible-reuse adoption.
- Measure current and base source counts with `size --base REF`; propose
  milestone headroom in ordinary prose while retaining explicit approval, hard
  ceilings and complete receipt invalidation.
- Retire `task-start` and the `fix` alias, `verify --tests-only`, `doctor --strict`,
  and budget-proposal options. Use `design-context`, direct
  `behavior-review capture-intent`, `format`, `test --all`, and plain `doctor`.
- Remove test-reminder metadata and its checkpoint-reading machinery. Select
  checkpoint gates only for checkpoint review or an accepted verification record;
  they replace the same completion checks and changed-scope tests.
- Include explicitly selected empty modules and their reverse dependents when
  discovering required behavior reviews before editing.
- Stream non-source historical assets during source-line comparisons and
  sparse-checkout counting to keep memory use bounded.

## 0.34.1 - 2026-11-20

- Keep scanner and application verification working when advisory data stops
  reporting a previously assessed vulnerability. Unused valid non-exposure
  assessments warn and authorize no suppression; exact matching, expiry,
  signatures, incomplete scans and new findings retain their enforcement.
- Keep unused risk-acceptance exceptions blocking, while unused package
  `not-affected` assessments produce maintenance warnings.
- Add fresh installed scanner and scratch-image verification to the daily
  publisher check, using the latest published scanner package.
- Bundle published scanner package `1.0.2` and remove the Trivy early-age
  admission now that the unchanged version meets the ordinary waiting period.

## 0.34.0 - 2026-11-16

- Bundle published scanner package `1.0.1`, renewing its exact Trivy `0.76.1`
  assessments through December 7, 2026 after fresh installed verification on
  Linux amd64 and arm64. Preserve the pinned scanner image and execution contract.
- Summarize optional analysis advisories in default terminal output, with full
  details available in the complete report or explicit inspection. Preserve
  other warnings, prioritize blockers and keep machine evidence complete.
- Bound Python runtime-mapping command identities so nested source and runtime
  paths cannot exceed the gate's command-name limit.
- Make Python unused-code and generated JavaScript warning guidance explicitly
  optional, with no required cleanup, investigation, waiver or acknowledgement.
  Label nonblocking follow-up commands and producer instructions as optional
  investigation aids while retaining blocking recovery guidance.
- Preserve exact Go advisory identities from govulncheck so existing vulnerability
  assessments apply. Use public CVE Program scores where available and retain
  exact GitHub classifications for scoreless records. Preserve raw source-scan
  evidence, and keep incomplete scans and unknown severity blocking.
- Allow explicitly configured test and check timeouts up to 24 hours while
  retaining existing defaults and execution-profile requirements.
- Report unused container vulnerability assessments only after their target
  scan completes; retain operational failures, assessment expiry, and stale
  assessment detection for successfully scanned targets.
- Check the latest published scanner package daily and require publisher renewal
  seven days before expiry, without adding consuming-repository configuration.
- Correct installed Pydantic verification to expect advisory unused-code warnings
  and a successful exit status.
- Report Python unused-code candidates as advisory warnings, including unused
  callback arguments, while retaining blocking unreachable control flow and
  analysis failures. Focused checks explicitly identify deferred dead-code work.
- Report shared semantic lint on generated JavaScript as warnings. Preserve
  blocking authored lint, generated syntax, coverage and security checks, and
  distinguish review guidance from instructions to repair a confirmed defect.
- Add exact `scope.pythonTypecheckEnvironments` mappings for files executed in
  separately locked Python runtimes. Preserve source ownership, validate the
  selected project and environment, and record which files ty analyzed there.
- Migration: Code Polishy upgrades preserve the current scanner selection.
  Explicitly preview and apply the published
  [scanner 1.0.1 manifest](https://github.com/riteofstring/code-polishy/releases/download/scanner-v1.0.1/scanner.json)
  with SHA-256
  `38522b5ea64b80359fb17586cf2be4965128972f83e1e52d4093ad3b7d8c9b19`
  using `scanner-update --manifest URL --sha256 DIGEST`, then repeat with
  `--apply`. Upgrading Code Polishy alone does not renew an expired scanner pin.

## 0.33.2 - 2026-11-10

- Consolidate repeated remedies, recovery commands, generated-code producer
  instructions, and vulnerability assessment details in terminal reports while
  preserving every finding's facts, output stream, and complete JSON and SARIF
  data. Keep rendering responsive for large `--display-limit all` reports.
- Render recovery and generation commands with native PowerShell invocation and
  literal argument escaping on Windows, including paths containing spaces or
  apostrophes.
- Restore the direct communication rule in canonical agent guidance: agents lead
  with the outcome in plain language, default to one short paragraph or at most
  five bullets, and include only facts and decisions that concern the user
  unless asked for more. Preserve the 5 KiB canonical guidance budget by removing
  redundant configuration and review reminders.
- Add a systematic bug-review guide with shared questions and frontend, backend,
  and cross-component follow-ups. Read it with `docs read bug-review` when a bug
  review is requested.

## 0.33.2-beta.1 - 2026-11-09

- Add a systematic bug-review guide with shared questions and frontend, backend,
  and cross-component follow-ups. Read it with `docs read bug-review` when a bug
  review is requested.

## 0.33.1 - 2026-11-08

- Validate MkDocs documentation links using default Python-Markdown heading
  anchors and explicit IDs when `attr_list` is enabled. Preserve GitHub heading
  anchors, including leading and trailing hyphens, outside MkDocs documentation
  directories.
- Run the same documentation link validation in local checks and gates,
  including incoming links from unchanged files and MkDocs configuration
  changes. Keep generated Markdown exempt from cosmetic checks.
- Retry failed HTTP downloads when installing pinned Windows policy tools.

## 0.33.0 - 2026-11-08

- Update the Trivy scanner and its security assessments independently of Code
  Polishy through publisher-signed scanner packages. `scanner-update` previews
  an exact HTTPS package and `--apply` records its complete signed manifest in
  the repository lock. Scanner images, assessments, evidence and reassessment
  deadlines are authenticated by the publisher key carried in the release.
- Preserve compatible scanner selections across Code Polishy upgrades. Reject
  incompatible publishers or execution contracts, and prevent a scanner update
  from overwriting a concurrent release or scanner selection. Expired
  assessments block security acceptance while update and recovery remain
  available.
- Publish scanner packages through the protected scanner publication workflow,
  with installed scanner checks on Linux amd64 and arm64 before publication.
  Reports and reusable gate evidence identify the selected scanner manifest.
- Assess CVE-2026-78661 for the exact Trivy 0.76.1 scanner images after inspecting
  both Linux architectures. The affected HTML parser is absent from both
  executables; the authenticated assessment retains the finding visibly.
- Migration: after upgrading to this release, explicitly preview and apply a
  published scanner package with `scanner-update --manifest URL --sha256 DIGEST`
  and then the same command with `--apply`. Artifact-security checks require
  this selection; the bundled bootstrap fixture is not a default selection.

## 0.32.2 - 2026-11-05

- Document finding a release index digest by hashing the immutable release's
  index over HTTPS; GitHub CLI is no longer needed to adopt, upgrade or
  release.
- Report every packed file that fails bundled-dependency verification as its
  own `architecture.importCoverage` finding; failures in several files were
  merged into one. An unresolved relative declaration import now names the
  consumer configurations that cannot resolve it, counts the other unresolved
  imports in that file, and suggests the explicit extension NodeNext requires
  when the target is packed, instead of reporting it as a missing artifact.

## 0.32.1 - 2026-11-04

- Fix `merge-gate` aborting during artifact-security scanner self-scanning by
  matching the planned scanner image command names and order to execution.
- Allow exact `scope.bundledDependencies` declarations for packages inlined from
  `devDependencies`. A declaration authorizes the owning package's source
  imports of the listed names and names the package's packed `.tgz`, whose
  shipped JavaScript and public declarations are statically inspected for
  visible imports of those names. Leaked imports, missing or unreadable archives
  and artifacts, and contradictory manifest declarations fail. An empty result
  is not proof of runtime independence; validate shipped behavior with the
  package's own packed-consumer tests. Upgrade the locked release before using
  the new configuration.

## 0.32.0 - 2026-11-03

- Remove the 12-item limit on `AGENTS.md` project principles. The section remains
  limited to 5 KiB, with at most 400 UTF-8 bytes per principle.

## 0.31.10 - 2026-10-30

- Use GitHub immutable releases for future publications, with automatically
  signed records binding the release tag, source commit and asset digests.
  Document how to obtain a verified index digest and authenticate downloads
  with GitHub CLI. Existing releases through `0.31.9` remain unattested.

## 0.31.9 - 2026-10-30

- List the declared modules when `--module` names an unknown module, in every
  command that accepts one.
- Name the JSON pointer and target of a stale `scope.pythonContracts` entry in
  its diagnostic, including in plans written by older releases. Record each
  diagnostic's line and subject in upgrade plans and the `upgrade plan` terminal
  output once the outgoing release has this change. The plan is where to read an
  incoming release's new findings before cutover.
- Show how many advisories each fix covers in the `VULNERABLE PACKAGES` table
  instead of listing every advisory ID. The JSON report keeps the full list.
- Name the reported fixed versions and the assessment workflow in vulnerability
  remedies.
- Accept `--display-limit all` to list every finding in the human report.
- Add `check --git-changes` to the task-completion step in the agent workflow, so
  lint findings surface before a merge gate.
- Document how to find a release's index URL and digest, and that the published
  digest detects corruption only.
- Allow exact, expiring `risk-accepted` assessments for High findings, in
  dependencies and in declared container artifacts through the `container`
  ecosystem. Critical, unknown-severity and known-exploited findings stay
  ineligible, and OpenVEX remains the only container non-exposure surface.
- Require a person's approval for every `risk-accepted` assessment, named in the
  new `approvedBy` field. Existing Low and Moderate acceptances without it still
  load, but they stop applying and report
  `policy.vulnerabilityAssessmentApproval` until someone approves them.
- Report high and critical findings that passed under an assessment on an
  always-visible `ASSESSED HIGH OR CRITICAL` line.
- Identify container vulnerabilities by declared target name. Existing container
  findings get new fingerprints, so open ones appear as new errors in the next
  upgrade plan.
- Check the CISA Known Exploited Vulnerabilities catalog in the focused
  `artifact-security` command, not only in `supply-chain`.
- Match container assessments to the exact vulnerability ID reported by Trivy.
  Vendor bulletins that cover multiple vulnerabilities no longer act as aliases
  or merge distinct findings in the package summary.
- Update the optional JavaScript provider's transitive `source-map-js` dependency
  to the aged `1.2.2` fix and remove its expired vulnerability assessment.
- Assess minimatch's globparts amplification advisory against the exact resolved
  implementations and disabled optimization paths, with expiring non-exposure
  records for both JavaScript dependency graphs.

## 0.31.8 - 2026-10-30

- Recognize pytest hook implementations as framework callbacks. Resolved
  `pytest.hookimpl` decorators are preserved in any form, including import
  aliases, wrappers and plugin classes, as are module-level `pytest_*` functions
  in `conftest.py`. Exact `pytest.hookimpl` decorator contracts remain valid but
  are no longer required.
- Classify `conftest.py` at any depth as test infrastructure. Root files no longer
  need `tests.paths`, and an existing declaration remains valid. A repository
  that kept `conftest.py` in a production module must now declare its test
  ownership in `tests.ownership`.
- Reject stale `scope.pythonContracts` declarations that built-in evidence made
  appear resolved. Autouse fixtures, `pytestmark` and `daemon_threads` no longer
  count as a contract's match, so a stale declaration they previously hid now
  fails with its existing diagnostic.

## 0.31.7 - 2026-10-30

- Run artifact scans on rootless Docker daemons. The scanner uses `0:0`, the
  calling user inside the daemon's namespace, for its cache, input and output
  mounts while keeping its container restrictions.
- Honor `DOCKER_HOST`, `DOCKER_CONTEXT`, `DOCKER_CONFIG`, `DOCKER_TLS_VERIFY` and
  `DOCKER_CERT_PATH` for Docker commands. Refuse remote endpoints before contacting
  them, because scans bind-mount private local files.
- Name the failing phase, Docker daemon and mode, scanner user and private mounts
  in artifact operational failures, with a remedy specific to the failure.
- Allow one vulnerability assessment to list `advisories` for the same package,
  version and scope. Each advisory is still matched, reported and enforced
  separately. Consumers must upgrade their lock before declaring the field.
- Explain how to re-review an assessment after a severity increase instead of
  directing its removal.
- Add a `VULNERABLE PACKAGES` table to human reports, and carry reported fixes
  from OSV and Trivy in `vulnerability.fixedVersions`.
- Document script-free installation with Python Git sources through a reviewed,
  hash-constrained build step.

## 0.31.6 - 2026-10-28

- Support published Python library compatibility constraints in runtime and
  optional metadata through exact `supplyChain.pythonLibraries` manifest paths.
  Require matching exact development-group pins covering dependency extras and
  environment markers, and check version membership with the pinned PEP 440
  parser, including prereleases and local version suffixes.
- Use the same tested development pins for external Python dependency contracts,
  retaining exact lock and installed-distribution evidence with library ranges.
- Preserve distinct Python registry constraints through inventory and retain
  frozen lock verification for dependency resolution. Development requirements,
  build requirements, tool pins and resolved dependency audits remain enforced.
- Preserve Python dependency groups, extras and markers in dependency review,
  and identify published compatibility changes as package API changes even when
  the lock is unchanged.
- Document library adoption and clean-wheel minimum-version verification.
  Consumers must upgrade their Code Polishy lock before declaring
  `supplyChain.pythonLibraries`; existing configurations retain exact-pin policy.
- Authorize command producers to receive the private artifact output path and
  override inherited output settings so generated artifacts stay within the
  private evidence directory. Contributed by
  [Jeff Musgrave](https://github.com/JeffMusgrave) in
  [#18](https://github.com/riteofstring/code-polishy/pull/18).
- Assess CVE-2026-116587 for the pinned scanner's isolated execution paths with
  an exact OpenVEX statement and source-backed review. Preserve the observed
  finding in the accepted-findings report.

## 0.31.5 - 2026-10-26

- Shorten the mandatory agent workflow and route conditional work to its specific
  procedures. Make dependency-update gate instructions honor the actual event
  and configured local or CI owner.
- Keep ordinary task-start output focused on selected context and follow-ups;
  disclose optional review in one line and select workflow documents from actual
  situations, handoffs, and review requirements.
- State wrapper invocation at the top of the mandatory workflow entry point and
  expose the canonical JSON verdict contract through report help and
  documentation.
- Show dependency removals separately and name packages directly in preferred-age
  warnings. Document task-local comparisons without weakening merge-wide review.
- Allow exact `SPDX-License-Identifier` and `SPDX-FileCopyrightText` notices in
  a source file's leading comment header under `quality.allowComments: false`.
  Identifiers must be valid SPDX expressions; other SPDX tags, trailing prose,
  and notices after code remain findings.
- Preserve MkDocs admonitions and expandable details during Markdown formatting,
  including `!!!`, `???`, and `???+` blocks with or without a blank line before
  their content. Keep nested blocks, containing lists and blockquotes, and
  fenced Markdown examples intact while formatting surrounding content.
- Preserve adjoining list markers around extension blocks so separately numbered
  or bulleted lists cannot merge during formatting.
- Keep EOF-terminated fenced examples stable across formatting passes while
  preserving their trailing spaces and blank lines.
- Use the same preservation in formatting checks and writes, preventing valid
  extension blocks from being reported as needing a destructive rewrite.
- Reserve time within Unix process cleanup for forced termination and pipe
  drainage, preventing a cancelled process that ignores TERM from being
  misreported as an escaped descendant after KILL.
- Retry permission-denied cleanup signals through the full cleanup deadline,
  allowing descendants under another UID to finish within the existing budget.

## 0.31.4 - 2026-10-26

- Match PyPI release timestamps by PEP 440 version identity, including equivalent
  wheel spellings such as `13.0.3.0` and `13.0.3`, while rejecting missing or
  ambiguous evidence.
- Select the pinned Ruff's Python 3.13, 3.14, and 3.15 targets independently of
  the bundled CPython 3.12 source parser. Report unsupported source syntax as an
  analyzer-upgrade requirement.
- Validate test commands after literal `env NAME=value` assignments, retaining
  rejection of empty commands, no-ops, shell evaluation, and empty-test flags.
- Support project virtualenv interpreter symlinks whose `pyvenv.cfg` home and
  version agree with an exact adjacent `.python-version`, using the same
  resolution in doctor and execution while retaining virtualenv identity.
- Allow bounded Unix daemon cleanup within the existing five-second budget,
  retain failures for persistent escaped descendants, bound inherited output
  drainage, and report the launched process and elapsed cleanup time.
- Document the first-adoption bootstrap commit and subsequent clean request
  capture without weakening final coverage or verification requirements.

## 0.31.3 - 2026-10-23

- Compile and lint governed Cargo replacement packages through their consuming
  project, retain forced lint diagnostics, and omit warnings located entirely
  inside external macro implementations while preserving caller diagnostics.
- Report the original pnpm failure when JavaScript license listing fails,
  instead of treating its error response as a package inventory.

## 0.31.2 - 2026-10-23

- Keep raw package scanner output in report artifacts and show bounded summaries.
  Recognize authenticated outgoing canonical wrappers during upgrade previews,
  and explain selected test suites and bounded upgrade verification.
- Read upstream OSV severity labels and report their provenance and disagreement.
  Allow exact, evidence-backed critical `not-affected` assessments for at most
  seven days, retaining blocks for unknown severity, known exploitation and
  critical risk acceptance. Preserve dependency release-age requirements.
- Reuse matching sealed pnpm audits and explicit OSV uv/Cargo inventory scans for
  at most 24 hours across review and verification stages. Identify and scan the
  same captured inputs, and reevaluate current assessments on every invocation.
  Always execute recursive OSV scans without cache lookup. Evaluate security on
  every unchanged online gate through that raw-result cache, without repeating
  successful source checks or tests. Retain failed refreshes and report scan
  freshness separately from historical verification. Complete deferred providers
  and actual image scans independently of package reuse.
  Reclaim security scan and refresh evidence with `cleanup --reports`.
- Retire assessments for the withdrawn braces advisory and record exact,
  expiring Zod non-exposure assessments for the generated Knip configurations
  in both JavaScript graphs, preserving their aged dependency versions.

## 0.31.1 - 2026-10-22

- Update the pinned scanner to official Trivy 0.76.1, built with Go 1.27.3 and
  an updated CA bundle, to fix CVE-2026-111943 in advisory database downloads.
  Remove obsolete scanner vulnerability assessments while retaining blocking
  self-checks for new findings.
- Run the installed scanner and minimal-image verification in ordinary Linux CI
  before tagging, using the same fixture as release publication.

## 0.31.0 - 2026-10-22

- Keep pre-install dependency review limited to built-in checks. Report repository
  providers, artifact scans, and installed license checks deferred until after
  frozen installation, while retaining them in full supply-chain verification.
- Attribute scanner self-check findings to the locked Code Polishy release and
  identify the pinned scanner. Direct remediation to a verified patched release,
  explicitly report when no fixed release is established, and retain scan failures.
- Hand off upgrade planning to the authenticated incoming release when its
  manifest schema is newer, while keeping supported-schema parsing strict.
  Resolve relative repository roots before running either release's diagnostics.
- Have new repository wrappers use the launcher inside their locked release,
  so installing an older release for another repository cannot replace it.
- Enforce pnpm security and lifecycle settings against the pinned pnpm version,
  including `allowBuilds` and removed settings in pnpm 11.
- Require common Node pin files and `setup-node` selections to be covered by
  the release-artifact inventory. Check upstream Node support dates online in
  addition to release age, and reject missing lifecycle evidence.
- Verify that exact development dependencies satisfy their npm peer ranges.
- Update both JavaScript dependency graphs to the aged `smol-toml` 1.9.0 fix
  for quadratic key parsing and remove the corresponding vulnerability assessments.
- Look up npm alias release dates by the canonical package name, validate the
  package and download URL against registry metadata, and retain installation paths.
  Keep Git and local sources distinct, and allow dependency review to compare
  and remove historical registry entries independently of current admission.
  Preserve arbitrary npm artifact URL layouts and report changes to their URLs.
- Require a supported gate command in a dedicated CI step, including repository
  wrappers. Keep setup in earlier steps or jobs; reject arbitrary shell scripts,
  disabled or optional gates, and schedule-only declarations.
  Report rejected declarations at their workflow and job, with the specific
  setting or command form that prevents CI ownership.
- Include the version's changelog in GitHub release notes, including removals
  and migration instructions. Validate the complete section before publication.

## 0.30.0 - 2026-10-20

- Build and ship Go 1.26.10 to reject compromised certificate intermediates
  covered by GO-2026-6809. Pin all native archives and document the bounded
  security-fix admission before the ordinary 30-day waiting period.
- Add `cleanup` to remove installed releases that no known repository still
  locks. Installed releases record the repositories they run for in the shared
  prefix, and cleanup rereads each recorded lock before keeping its release;
  `--dry-run` reports what would be removed and the space it would free.
  Recording and cleanup are serialized across processes, so concurrent
  commands cannot lose a registration.
- Add `cleanup --reports` and `cleanup --artifacts` to preview or remove generated
  repository reports, verification caches, and completed owned test output.
  Preserve active runs, review and upgrade records, and unrelated files outside
  generated trees. Combine the scopes with `--dry-run` to inspect paths and sizes.
- Report Go functions that no program can reach. Complete selections and gates
  run the pinned `deadcode` whole-program analysis for each Go module with a
  `main` package on the five supported release targets and report functions
  unreachable on every target that builds a program and compiles them,
  including exported and test-only functions that Staticcheck `U1000` cannot
  see. Programs that export Go functions to C through cgo, or whose repository
  packages declare `//go:linkname`, are also linked, so functions called from C
  or through a linkname alias and their callees stay reachable. Release manifests
  move to version 8 to record the carried `deadcode` version.
- Remove the orphaned Python import, runtime-check, loader, and TypedDict-read
  resolvers left behind when architecture moved to the Ruff graph, and build
  releases with the native manifest writer instead of a shell copy.
- Remove the unused `task-session-artifacts`, `task-session-receipt`, and
  `governed-environment` commands and the `test-plan` alias; use
  `test-levels`. Parse `go.mod` and `go.work` with `golang.org/x/mod`, so a
  malformed manifest is reported as `supplyChain.goModule` instead of
  line-by-line version findings.
- Recognize pinned Go tools on Windows during quality checks, and replace test
  receipts atomically on Windows instead of deleting the previous receipt
  first.
- Reject native release verification for a different host before inspecting
  installed content.

## 0.29.3 - 2026-10-18

- Resolve cyclic Rust glob exports and root `extern crate` aliases without
  losing valid imports, and use bounded, distinct Cargo command identities in
  gates while preserving their original manifest arguments.
- Govern explicit Cargo replacement sources through the actual consumer lock.
  Verify exact source bindings and that every replacement is consumed, retain
  root dependency pins, and expose local-source provenance limits as findings.
- Preserve explicitly classified RustSec unmaintained notices as warnings.
  Vulnerabilities, severity-bearing records and incomplete classifications
  remain subject to the existing security checks.
- Save built container images by immutable Docker identity and compare Trivy
  reports with the saved configuration digest. Support Docker's legacy and
  containerd image stores while rejecting missing or ambiguous archive identity
  and mismatched scanner reports.

## 0.29.2 - 2026-10-18

- Preserve governed source counts and line-budget headroom when workspace-only
  paths are unreadable. Size reports mark workspace totals incomplete and list
  unreadable paths instead of aborting the analysis.
- Authenticate historical outgoing manifests and capability evidence during
  upgrade planning and application. Document bootstrapping through the verified
  incoming engine when the outgoing engine cannot read its manifest schema.

## 0.29.1 - 2026-10-17

- Declare the required test ownership in the installed artifact-security
  fixture so Linux release jobs can validate the scanner and target image.

## 0.29.0 - 2026-10-17

This version was not published because the Linux artifact-security fixture
failed configuration validation before scanning.

- Add an optional, enforced repository line budget. `quality.lineBudget` caps
  non-blank lines of handwritten production source, test source, or both
  together. Checks and gates fail when a scope is exceeded, `size` and
  `task-start` show the remaining lines, and base comparisons warn when the
  budget changes. Tracked files outside a sparse checkout count from their
  indexed content.
- Include the native Rust beta capabilities and portability fixes from the
  0.29.0 prereleases. Rust and Nextest remain an optional authenticated
  companion; unsupported semantics still produce blocking coverage findings.
- Update the release-owned Trivy scanner to 0.74.0 and disable its unnecessary
  HTTP/2 client transport. Reassess the remaining exact findings so scanner
  self-analysis permits artifact checks without weakening target policy.
  Verify installed artifact security on both native Linux release hosts.
- Update `brace-expansion` to the aged 1.1.21 and 5.0.12 releases in both
  JavaScript graphs and the provider's `fast-uri` to 3.1.8, resolving their
  remaining advisories and retiring the expired assessments.

## 0.29.0-beta.3 - 2026-10-17

- Resolve configured prerequisites through the installed tool inventory, including
  the optional Cargo companion, without relying on ambient PATH entries.
- Stream Rust syntax facts as bounded source records so expanded results larger
  than 8 MiB retain complete coverage. Oversized individual results remain
  explicit coverage failures while valid sibling sources remain available.
- Route Rust syntax workers through the shared Python program transport and
  preserve their planned command identities, bounded logs, and failed attempts
  throughout gate execution.

## 0.29.0-beta.2 - 2026-10-16

- Recognize pinned OSV-Scanner, ty and Python tools on Windows, where files
  carry no execute permission bits. Windows Cargo, Python and dependency
  policy no longer reports installed tools as missing; the 0.29.0-beta.1 tag
  was not published because its Windows release build failed this check.
- Exercise the installed native Rust release on Windows in ordinary CI before
  a release tag depends on it.

## 0.29.0-beta.1 - 2026-10-15

- Add native Rust beta support for contained Cargo projects: discovery,
  selected formatting, compiler and Clippy diagnostics, written-source quality
  and architecture checks, Cargo dependency policy, native tests and doctests.
  Unsupported macro expansion, configuration and source resolution remain
  blocking coverage findings; this beta does not claim general Rust parity.
- Keep the Rust SDK and Nextest out of the default portable installation.
  `install-rust` installs or repairs the official companion authenticated by
  the core release. Missing or altered tools cannot disable required checks.
- Validate Cargo's actual workspace, lock and source containment before native
  test execution or receipt reuse. Require nonempty structured test outcomes
  and preserve compiler, test, timeout and operational failure distinctions.
- Carry upstream Rust notices and reviewed Nextest source license evidence.
  Native transitive SBOM composition remains explicitly incomplete; target
  dependency checks remain mandatory.
- Adopt aged brace-expansion fixes in both JavaScript dependency graphs and
  fast-uri 3.1.8 in the JavaScript provider, removing obsolete assessments.

## 0.28.3 - 2026-10-09

- Build and ship Go 1.26.9 to fix the reported standard-library vulnerabilities,
  including Windows junction escapes during repository-contained directory creation.
- Apply generated JavaScript complexity and comment exemptions before lint
  results consume the analyzer's transport budget. Preserve syntax, semantic
  lint, producer verification, and authored-source checks.
- Page applicable JavaScript lint results within bounded responses, retaining
  all diagnostics and comment facts even when one file exceeds a page.

## 0.28.2 - 2026-10-08

- Keep native shell and Go check identifiers bounded and distinct for paths
  containing spaces, accents, punctuation, or long names. Preserve original
  command arguments and shell diagnostic paths so merge and checkpoint gates
  run the intended checks and still report invalid shell syntax.
- Update the JavaScript provider's transitive `fast-uri` dependency to the aged
  3.1.7 release and retire the assessments for its two resolved advisories.
- Bound repository-selected glob nesting before JavaScript dependency expansion,
  preserving ordinary matches and reporting excessive nesting as incomplete analysis.
- Update the selector parser and Go text dependencies to aged security fixes;
  record exact, expiring assessments for unreachable TOML and source-map paths
  and the guarded glob expansion path.

## 0.28.1 - 2026-10-01

- Preserve declared Python contract attribute writes through stable receivers
  captured by nested functions, while keeping shadowed and rebound receivers
  under dead-code analysis.
- Add exact `callbackParameters` declarations to Python type contracts so
  externally supplied callback arguments remain part of the interface.
  Report stale declarations and retain unused-code findings for unrelated
  parameters, including extra optional callback arguments.

## 0.28.0 - 2026-09-30

- Let repositories append a bounded, validated `## Project principles` section
  to managed `AGENTS.md` guidance and preserve it byte-for-byte across policy
  synchronization. Stop creating `CLAUDE.md`, remove only exact obsolete
  managed stubs during adoption updates, and leave custom files untouched.
- Let agents own evidence-backed vulnerability and release-age assessments
  without human sign-off. Remove vulnerability approval and separate tracking
  fields; retain exact evidence, ownership, expiry, and severity limits.
- Require advisory-specific input, API, and impact analysis before considering
  a security-fix age admission. Admit fresh code only when waiting is demonstrably
  riskier and no aged fix or practical mitigation suffices; record both risks.
- Retain aged JavaScript dependency releases under exact, expiring
  non-exposure assessments with documented call paths and update dates.
- Keep the JavaScript bundle contract running when local cache directories are
  present beside the source files.

## 0.27.15 - 2026-09-28

- Add `trends`, a weekly report of how new code holds up on the branch being
  worked on: the share rewritten within 14 days (adjustable with
  `--rewrite-days`) and the changes whose lines were most often rewritten,
  rework in commits that change the Code Polishy version, copied blocks,
  modules touched per change, reverts, flaky test suites from local gate
  records, and the Code Polishy version in effect each week.
- Keep `size` from failing because of unrelated policy status, such as an
  expired exception or assessment.

## 0.27.14 - 2026-09-27

- Let OSV vulnerability scans accept validated dependency-free pnpm projects
  while remaining fail-closed for malformed, mixed, ignored, nested, and
  submodule package sources.

## 0.27.13 - 2026-09-27

- Preserve declared Python contract attributes after comprehensions by isolating
  comprehension targets without hiding enclosing-scope receiver rebinding.
- Reuse a fully verified installed release during upgrade planning and remove
  the fixed whole-transfer deadline from digest-bounded release downloads.

## 0.27.12 - 2026-09-27

- Preserve declared Python contract attributes written through proven type
  parameters inside loops while keeping rebound and unrelated attributes under
  dead-code analysis.
- Treat managed-wrapper freshness according to Git-representable executability
  so checkout umasks do not make byte-identical wrappers perpetually stale.

## 0.27.11 - 2026-09-23

- Add scoped end-to-end reliability reminders to task start, checkpoint, and
  merge output without changing review selection, execution, or gate status,
  while preserving canonical guidance for simple root-cause fixes, explicit
  compatibility authorization, and useful accurate comments.

## 0.27.10 - 2026-09-21

- Let failed tag publications resume from the exact retained native artifacts,
  and include the complete verified Linux publication in the GHCR image build.
- Continue the remaining planned test suites after a passing merge-gate retry
  instead of advancing to the next phase with an incomplete execution plan.

## 0.27.9 - 2026-09-21

- Direct implementation agents and architecture reviewers to prefer the
  least-complex end-to-end solution and reject locally robust machinery that
  increases total complexity and failure modes.
- Publish the digest-pinned GHCR image from the version-tag release workflow by
  reusing the already verified Linux x64 archive and release engine.

## 0.27.8 - 2026-09-19

- Make cross-version upgrades independent of lock-file formatting by keying
  plans and capability evidence to the release identity and normalizing
  authenticated legacy evidence before cutover.

## 0.27.7 - 2026-09-19

- Make release preparation verify the clean pushed candidate and absent local
  and remote tag before presenting maintainer tagging commands.

- Seed the native Windows acceptance repository with a publication-backed v2
  lock fixture instead of invoking removed optionless lock creation.
- Emit formatter-compatible v2 lock files and let POSIX setup consume their
  multiline archive records.
- Avoid duplicate installed-release verification, reuse the archive digest
  already produced by Windows builds, and remove checksum mirrors for
  repository-owned scanner files and publication descriptors.
- Tell agents to reserve digests for trust boundaries, immutable content, and
  reusable evidence instead of local change detection or redundant rehashing.
- Keep task context discovery available when unrelated global policy records
  expire, while preserving those failures in doctor and enforcement commands.
- Allow one task-start packet to cover several paths or declared modules.
- Separate pre-install dependency review from installed license evidence, with
  an explicit frozen-install and offline verification handoff.
- Make date-only exception and assessment expiry output explicit about UTC.

## 0.27.5 - 2026-09-19

- Hash the written publication index directly instead of treating its
  human-readable creation report as a bare digest.

## 0.27.4 - 2026-09-19

- Keep outgoing self-host launchers module-owned while incoming source is
  validated, without crossing the lock authority boundary before publication.

## 0.27.3 - 2026-09-18

- Publish the complete native archive set and canonical release index from
  annotated version tags without repeating ordinary CI test suites.
- Generate release SBOMs from pnpm's isolated and hoisted package maps, fixing
  Windows publication when package keys are installation paths.
- Streamline the README's setup and repository-wrapper guidance.
- Require publication-backed v2 locks, remove v1 and source-backed lock
  creation, and document direct AI-guided replacement for pre-v2 repositories.

## 0.27.2 - 2026-09-18

- Record the content-addressed receipt path and digest in fresh reusable-suite
  test evidence so later merge-gate reuse can be verified from the test report.
- Preserve exact-suite reuse and subsequent suite and build ordering with
  dedicated regression coverage.
- Remove obsolete consumer-specific adoption history and fixture names.

## 0.27.1 - 2026-09-18

- Add two-phase upgrade planning for exact clean local source checkouts, with
  the same capability and diagnostic preview, stale-evidence checks, and
  transactional lock-last apply used by published releases.
- Keep private and unpublished upgrades source-backed without inventing archive
  authority, while removing the separate install, lock, and agent-sync cutover.

## 0.27.0 - 2026-09-18

- Replace wrapper clone-and-build bootstrap with bounded, checksum-pinned native
  archive setup while retaining explicit local-source recovery for private and
  legacy locks.
- Let public adoption write publication-backed locks immediately, keeping fresh
  clones on one-command setup without embedding Code Polishy or its toolchain.
- Add two-phase upgrade planning and apply with authenticated capability deltas,
  outgoing-versus-incoming diagnostics, stale-evidence rejection, and explicit
  acceptance of new findings without source cleanup or a merge gate.
- Synchronize managed guidance and wrappers transactionally during upgrades and
  replace the repository lock last at the authority cutover.
- Print the canonical publication-index SHA-256 and require one release digest
  across all host artifacts.

## 0.26.0 - 2026-09-18

- Add managed repository wrappers that bootstrap the exact locked release with
  one setup command, remain offline for ordinary dispatch, and require staged
  source installations to satisfy the target lock before publication.

## 0.25.1 - 2026-09-16

- Keep local formatting writes confined to selected writable files, preventing
  analysis expansion and project-command fallback from rewriting clean source.

## 0.25.0 - 2026-09-13

- Add capability-scoped analysis providers through pack manifest version 2 and
  protocol version 3, with exact runtime identity, input evidence, explicit
  coverage, and separate diagnostic and write authority.
- Add an optional, separately built JavaScript and TypeScript provider with
  formatting, linting, type checking, function metrics, unused-code analysis,
  architecture facts, and Astro source mapping.
- Preserve native analysis outside explicit provider claims, generated-source
  package context, contained read-only assets, and protected literal JavaScript
  data while rejecting incomplete coverage and unsafe writes.
- Separate quick-suite ownership from integration-test execution, honor declared
  workflow runner labels, and retain provider execution in gate identities and
  managed reports.
- Make the optional provider's frozen build reproducible from a clean checkout
  and exercise its symlink-free packaged artifact in the quick boundary suite.
- Bind discovered asset-link topology into provider evidence and keep nested
  package framework context distinct when packages inherit one configuration.

## 0.25.0-beta.5 - 2026-09-09

- Replace the prerelease provider protocol with version 3, carrying effective
  package ownership, lint policy, analysis units, and separate diagnostic/write
  scopes. The optional JavaScript provider remains opt-in.
- Restore dependent type errors, package-wide unused-code findings, focused
  architecture dependency closures, nested package roots, alternate TypeScript
  configuration names, and literal entry-point semantics.
- Preserve native diagnostics outside unavailable pack claims, bound provider
  source facts and text, and reject invalid UTF-8 before formatting writes.
- Resolve generated-source package imports and nested TypeScript configuration
  aliases during unused-code analysis while preserving physical relative imports.
- Respect effective generated-source module formats and conditional exports in
  provider type checking and architecture analysis.
- Update js-yaml to 4.3.2 in both JavaScript tool graphs to fix CPU exhaustion
  through empty YAML merge sources (GHSA-2883-xcg3-v3hh).

## 0.25.0-beta.4 - 2026-09-08

- Allow owned integration tests and imported helpers to declare their full-profile
  execution suite while retaining their module's quick boundary suite.
- Reject separate test execution that leaves the referenced quick suite without
  owned test source.

## 0.25.0-beta.3 - 2026-09-08

- Prepare provider commands consistently for execution and gate evidence, retaining
  exact runtime, request, working-root, and operation-selection checks.
- Preserve contained asset-directory links during formatting and provider reads;
  reject linked write targets.
- Protect explicitly declared literal JavaScript data modules without evaluating
  or rewriting them.
- Keep external browser-script boundaries visible while analyzing local code;
  retain strict JavaScript checks within the nearest compilation unit.
- Restrict the optional JS/TS provider format profile to formatting.

## 0.25.0-beta.2 - 2026-09-07

- Retain TypeScript import-equals and framework script-source dependencies in
  provider analysis, including unused-code reachability and original locations.
- Resolve contained image, media, font, and PDF assets while retaining missing
  file findings and incomplete coverage for unsupported executable formats.
- Evaluate provider function metrics once in the core and use the same policy
  decisions for conformance fixtures.
- Document the shared native and provider JS/TS checks for unreachable code,
  duplicate conditions and cases, constant binary expressions, unsafe finally
  blocks, invalid typeof comparisons, and incorrect NaN comparisons.

## 0.25.0-beta.1 - 2026-09-07

- Allow exactly selected analysis providers to replace native capabilities through
  pack protocol v2, with verified runtime identity, original-source facts,
  complete coverage accounting, and core-owned policy checks.
- Add a separately built JS/TS provider with framework adapters, including Astro
  analysis from existing project metadata; keep framework tool dependencies
  outside the core release.
- Respect declared self-hosted runner labels and resolve contained stylesheet
  imports while retaining dependency boundaries and missing-file findings.
- Support exact prerelease versions in local release installation and preflight
  checks.

## 0.24.19 - 2026-09-13

- Include Doctor-time Python ownership analysis in merge-gate execution plans so
  unmapped tests produce actionable ownership findings instead of operational
  command-plan failures.
- Name attempted and expected commands plus changed identity-field categories
  when an execution-plan mismatch still occurs.
- Retire the temporary Go and x/mod release-age assessments after their exact
  security-fixed releases reached the ordinary admission age.

## 0.24.18 - 2026-09-11

- Keep task-start scoped to ordinary task delivery and prevent requested commits
  or handoffs from selecting a branch-wide merge gate.
- Reserve merge-gate guidance for separately established genuine merge or
  release checkpoints while preserving the configured final-gate owner.

## 0.24.17 - 2026-09-11

- Add repository size analysis that separates workspace and governed content,
  attributes size by category, module, and language, and compares candidate
  growth with a Git merge base.

## 0.24.16 - 2026-09-10

- Make task-start default to a bounded human summary while preserving the
  complete task-start/v2 packet behind explicit `--format json` output.
- Let merge-gate resume execute the complete gate when no matching failed-run
  artifact exists, while rejecting damaged matching evidence and reusing only
  validated ordinary-suite receipts.

## 0.24.15 - 2026-09-10

- Record OSV-Scanner exit status 1 as report-bearing gate evidence only for a
  valid, nonempty vulnerability report, preserving the exit status while
  vulnerability assessments decide the gate result.
- Keep malformed, empty, timed-out, canceled, and operational scanner results
  as failed commands.

## 0.24.14 - 2026-09-10

- Retain task intent only when configured or explicitly requested behavior
  review will consume it, and make that decision explicit in task-start output.
- Accept bounded intent through standard input, limit correction guidance to
  artifact-affecting requests, and add explicit cleanup for review evidence.

## 0.24.13 - 2026-09-10

- Accept a passing candidate test retry as suite evidence while retaining the
  initial failure and intermittent diagnosis in the gate report.
- Let non-reusable suites declare a validated `retryArgv` that reruns only the
  test runner's recorded failures instead of repeating an expensive full suite.

## 0.24.12 - 2026-09-09

- Publish installed release roots with traversal permissions so OCI images can
  run through their declared non-root user.
- Resolve pushed OCI indexes from their raw registry bytes, pull the exact
  digest, and exercise the installed launcher before reporting success.
- Prefer waiting for security fixes to reach the dependency-age threshold when
  an exact approved assessment proves the advisory is not reachable.
- Update js-yaml and smol-toml to their smallest releases fixing malformed-input
  denial-of-service advisories.

## 0.24.11 - 2026-09-06

- Treat semantically resolved TypedDict fields as structural schema members in
  Python dead-code analysis while retaining findings for unused schema classes
  and ordinary annotated attributes.

## 0.24.10 - 2026-09-06

- Treat code-file length as a review signal at 1,000 physical lines and a
  blocking backstop above 2,500 lines. Keep both thresholds lowerable and
  require exact owned, justified, expiring exceptions above the shared maximum.
- Remediate long files by reviewing behavioral and dependency cohesion instead
  of demanding arbitrary splits or forwarding-only fragments.

## 0.24.9 - 2026-09-06

- Compile the bounded path-pattern grammar once and cache immutable repository
  classification facts after policy composition. Selected checks and Markdown
  formatting retain required global coverage without repeatedly rebuilding the
  same language, generated, test, and ownership facts.
- Record total evaluation and phase durations, exact analyzer subprocess
  durations and arguments, resource wait, requested and expanded scope, graph
  size, cache activity, and Vulture subphase timings in structured reports and
  verbose human output.
- Run repository-wide Python dead-code analysis only for explicit complete
  selections and merge gates. Focused checks retain Ruff and ty, while Vulture
  walks reuse exact ancestry results and scan framework contracts only
  where diagnostics are requested.
- Preserve imports guarded by `TYPE_CHECKING` as type-only graph edges and
  exclude them from runtime dependency-cycle findings.

## 0.24.8 - 2026-09-06

- Run Python architecture checks directly from the pinned Ruff dependency graph
  and validate ownership, module direction, and cycles in Go. Focused checks now
  analyze only selected sources instead of constructing a whole-project Python
  semantic model; full gates retain whole-project cycle coverage.
- Keep computed imports, external plug-ins, and operator-controlled loaders as
  explicit source-bound repository declarations. Their validation no longer
  expands a focused graph or invalidates unrelated project evidence.

## 0.24.7 - 2026-09-06

- Build each selected Python project's source facts and architecture evidence in
  one bounded streaming resolver, retaining whole-project context without
  repeatedly parsing and transporting the same compact model.
- Derive dynamic import edges from exact loader calls instead of treating
  arbitrary module-shaped string literals as source dependency evidence.

## 0.24.6 - 2026-09-06

- Apply file-line budgets to programming source, scripts, and application
  components. Exclude JSON/JSONC, YAML, TOML, HTML, CSS, SQL, and Proto while
  retaining their other applicable checks.
- Match lockfile exemptions by actual filename conventions, so ordinary source
  such as `clock.py` receives its line budget.

- Add repository-declared operator-controlled Python runtime loader boundaries,
  with exact source, grammar, nested attribute walk, and runtime protocol checks.
- Preserve normal dependency direction checks for known local loader targets and
  report unknown runtime targets explicitly as delegated architecture authority.

## 0.24.5 - 2026-09-05

- Adopt pinned Astroid inference for contained Python ancestry and nested runtime
  exports without importing target dependencies.
- Add repository-owned Python runtime contracts for types, decorators, module
  bindings, and entry points. Pytest uses bundled declarations; Pydantic,
  pydantic-settings, Hypothesis, and other third-party integrations require
  explicit configuration.
- Keep React Hooks checks on authored source without applying them to generated
  bundles; retain other applicable generated-code checks.
- Include Astroid's license, corresponding source, and exact SBOM identity in
  native release artifacts.

## 0.24.4 - 2026-09-05

- Track SQLite connection construction at each write, including instance
  attributes and construction inside `try` blocks after `None` initialization.
  Reassignments and uncertain control-flow paths retain dead-code findings.
- Recognize inherited Hypothesis stateful registrations, buffered raw-I/O
  callbacks, and HTTP request-handler dispatch and logging methods, including
  their required callback parameters. Preserve unrelated same-named methods.

## 0.24.3 - 2026-09-05

- Recognize pytest autouse fixtures and module-level pytest marks, SQLite
  connection row factories, and Hypothesis state-machine teardown overrides
  automatically during Python dead-code analysis.
- Resolve framework imports, aliases, inheritance, and connection bindings
  without importing project dependencies. Keep unrelated and ambiguous
  same-named definitions visible.

## 0.24.2 - 2026-09-05

- Make signed Git CI assessments opt-in with `supplyChain.gitEvidence.required`.
  Local dependency review retains public registry scanning and minimum-age
  checks, and warns about unverified Git-source coverage without requiring a
  custom attestation service.

- Preserve TypedDict key-read evidence for Callable fields with empty, explicit,
  or ellipsis parameter lists, including aliases and nested annotations.
- Identify the source file, location, TypedDict, and field when a duplicate key
  or unsupported field expression prevents complete Python analysis. Report
  expected type-resolution errors without an internal traceback.

## 0.24.1 - 2026-09-05

- Allow non-promoting task sessions to finish after independent caller commits.
  Promotion still requires an unchanged clean caller and a contained candidate.
- Parse modern npm dependency range maps separately from legacy recursive
  lockfile records. Preserve modern inventory precedence and decoder causes
  in dependency-review failures.
- Split oversized Python fact responses and retry smaller source partitions,
  retaining complete fact coverage and existing project resource limits.

## 0.24.0 - 2026-09-05

- Require configuration schema 4. Declare executable tests through `tests.paths`
  and exact `tests.ownership` mappings to production modules and quick focused
  suites. Remove `scope.tests`, implicit test ownership, free-standing Python
  dynamic symbols, and the former flat external-attribute receiver shape.
- Return one canonical finding and report model across direct commands, gates,
  JSON, and SARIF, including semantic identities, selection relationships,
  remediation, warning counts, and preserved reviewed or suppressed outcomes.
- Detect source-level cycles before projecting dependencies onto modules.
  Preserve complete cycle evidence for production, generated, and test source,
  and exclude unrelated Go and JavaScript projects from focused analysis.
- Add architecture-review packets and receipts tied to the current graph and
  candidate. Include unchanged implementation source in adoption reviews so
  configuration-only changes can be assessed against the actual boundaries.
- Require exact producers for project-generated executable output. Preserve
  generated formatting while retaining non-style checks and reproducibility
  coverage, and run JavaScript dead-code analysis from its owning package root.
- Resolve Python imports and reachability across bounded source partitions.
  Preserve proven TypedDict and Pydantic contracts and support exact typed-local
  and instance attribute writes without suppressing unrelated assignments.
- Bind dynamic Python targets to exact callsites, governed registry inputs, or
  dependency-owned external contracts. Validate installed contract definitions
  without importing dependency code and invalidate gate acceptance when those
  dependency inputs change. Keep external plug-in composition evidence separate
  from local dead-code reachability.
- Accept historical dependency inputs when reviewing a repair while enforcing
  exact pins on the candidate. Support authenticated security and age evidence
  for exact Git commits, including private dependencies, and bind that evidence
  to reports and gate reuse.
- Preserve historical review obligations when comparing an older repository
  configuration with a schema 4 candidate, without admitting retired forms as
  active policy.
- Recommend exact direct versions from the current authoritative lock scope,
  reporting ambiguous or unavailable resolutions instead of guessing.
- Add repository-aware capability discovery, explicit behavior-feature lookup,
  bounded task-start context, and authenticated upgrade capability deltas.
  Surface declared operational handoffs through normal context workflows while
  keeping managed `AGENTS.md` canonical.
- Direct adopting agents to map useful design rationale and maintain it when
  consequential boundaries change. Reuse retrieved design context until its
  scope, mappings, or relevant documents change.
- Clarify that agents commit progress at milestones, roughly every one to two
  hours of active editing on long tasks. Checkpoints may contain unfinished work
  or known failures; final verification and atomic public cutovers apply at
  delivery, merge, or release.
- Route the Ubuntu CI gate through change classification so documentation-only
  candidates install only their documentation toolchain, while source,
  ambiguous, and failed classifications retain the full fail-safe platform
  workflow.

## 0.23.0 - 2026-09-04

- Validate runtime configuration against the shipped JSON Schema before typed
  decoding, while retaining explicit defaults and semantic relationship checks.
- Replace handwritten Python packaging and source interpretation with one
  bounded adapter backed by the carried CPython runtime and PyPA `packaging`,
  including exact computed-import declarations and a pinned Ruff graph
  protocol.
- Replace handwritten Markdown, shell, and GitHub Actions structure parsing
  with goldmark, `mvdan/sh`, and actionlint while keeping Code Polishy's policy
  decisions fail closed and removing duplicate parser authority.
- Pin the official SPDX license and exception data, retain a bounded
  fail-closed expression grammar, and reject identifiers outside the admitted
  snapshot.
- Generate complete release dependency graphs with official CycloneDX models
  and deterministic in-toto provenance metadata without presenting local
  metadata as authenticated publication evidence.
- Limit cross-candidate test-receipt reuse to explicitly reusable suites with
  complete enforceable inputs and a sealed read-only execution view.
- Require exact, independently approved, expiring vulnerability assessments
  and complete release-age and vulnerability coverage for newly adopted
  dependency forms.

## 0.22.0 - 2026-09-03

- Publish deterministic verified native archives with checksums, internal
  manifests, CycloneDX SBOMs, SLSA provenance, one five-host release index, and
  digest-pinned non-root Linux OCI images built from those same archives.
- Give every test execution a managed artifact directory, validate declared
  JUnit and Cobertura XML, retain digest-bound evidence in gate reports, and
  safely prune only older completed Code Polishy-owned runs.
- Reuse successful suites only when their complete release, platform,
  toolchain, command, configuration, environment, ownership, and file-input
  identities match; support authenticated CI receipt bundles, exact
  supplemental resume, already-passed gates, and one declared final-gate owner.
- Separate test ownership from the production dependency graph, require every
  governed test to have one module and focused suite, expose architecture
  concentration facts, and execute exact duplicate or explicitly covered suites
  only once while retaining evidence for every requirement.
- Let generated JavaScript and TypeScript inherit the real source package's
  workspace, toolchain, TypeScript, lint, dead-code, dependency, and module
  context without synthetic manifests or lockfiles.
- Model exact typed Python attribute writes consumed by external runtimes while
  rejecting stale or broad declarations and leaving adjacent unused attributes
  visible to Vulture.
- Let the native pnpm audit survive short registry outages with five bounded
  attempts while continuing to fail closed after retry exhaustion.
- Classify documentation-only CI changes in a cheap independent job so Ubuntu,
  macOS, and Windows verification can start in parallel for source changes.

## 0.21.6 - 2026-09-03

- Keep sealed installations immutable across all policy-owned Python and
  Vulture commands by using one isolated, no-bytecode execution boundary and
  verifying the complete release after sequential installed commands.
- Recognize statically proven Pydantic model fields, configuration, validators,
  serializers, and computed fields as reachable while leaving lookalikes and
  ordinary unused symbols visible to Vulture.
- Let `merge-gate` govern a first-adoption candidate when the exact base policy
  is absent. Candidate policy forces a full gate; malformed or removed policy
  and missing candidate locks still fail closed.
- Use base-aware CI selection, skip platform jobs for ordinary Markdown, split
  the old nine-command tooling bundle by affected paths, and state that clean
  Git operations and pre-gate `test --changed` reruns require no new evidence.
- Split Vulture mutation coverage from unrelated quality analysis so a bounded
  dead-code change can run and retry one exact supplemental suite.

## 0.21.5 - 2026-09-03

- Support root-owned Python packages below validated in-tree build-backend
  paths, and share those source roots across Ruff, ty, Vulture, and
  architecture analysis. Report an unsupported layout once at the project
  boundary instead of cascading tool failures.
- Keep Vulture's 60% dead-code baseline while recognizing its version-matched
  standard-library whitelists, standard syntax-bound Python hooks, and exact
  in-tree PEP 517 backend hooks. Prevent managed Python analysis from writing
  bytecode into the sealed installed release.
- Define the authority transition during a Code Polishy upgrade and replace
  the repository lock atomically before the incoming guidance takes effect.

## 0.21.4 - 2026-09-03

- Make recurring external security monitoring opt-in through
  `supplyChain.recurringSecurityMonitoring`, without changing local or CI
  vulnerability checks.
- Allow nonempty `#SBATCH` directives at column one before executable shell
  code when prose comments are disabled.

## 0.21.3 - 2026-09-03

- Derive each managed Ruff invocation's Python target from
  `project.requires-python`, pass detected package roots explicitly, and use a
  shared policy-owned line length of 88 for formatting and linting. Reject
  missing or unusable Python targets and conflicting Ruff line-length settings
  before formatting can write.

## 0.21.2 - 2026-09-02

- Expand the sealed Python Ruff lint baseline to `B`, `C4`, `E`, `F`, `I`,
  `PIE`, `RUF`, `SIM`, and `UP`, while keeping `C901` in its dedicated
  policy-owned complexity pass.

## 0.21.1 - 2026-09-02

- Make the policy-owned Vulture adapter safe for durable gate command
  identities, so Python checkpoint and merge gates can run dead-code analysis.
- Keep the stable launcher able to verify and run already-installed releases
  with manifest versions 2 and 3 after installing a manifest-version-4 release.

## 0.21.0 - 2026-09-02

- Keep a language-pack staging root writable through its atomic rename, then
  seal the published root so pack installation works on macOS 15.
- Add one validated Python project inventory for flat, `src`, namespace, and
  nested layouts, with built-in module-direction enforcement and fail-closed
  import coverage.
- Split Python lint from dead-code analysis: seal Ruff `E4`, `E7`, `E9`, and
  `F` lint plus C901, use policy-owned Vulture 2.16 at fixed 60% confidence
  through carried CPython `3.12.13+20260728` from python-build-standalone,
  infer PEP 621 entry points, and accept only exact validated
  `scope.pythonDynamicReferences`; report `ty` diagnostics separately and
  select each dependency-bearing project's contained `.venv` explicitly.
- Accept PEP 508 Git dependencies only at full commits, validate build-system
  requirements, and require matching Git source and commit evidence in
  `uv.lock` without inventing registry facts.
- Govern GitLab CI roots and recursive local fragments as control inputs,
  require immutable images and external includes, recognize built-in template
  includes separately, and define the external weekly-monitoring evidence
  contract that static YAML cannot prove.
- Recognize shell source by its shebang when an unfamiliar extension, including
  `.sbatch` and `.sbatch.template`, has no other language owner.
- Add `scope.data` for parse-validated hand-written JSON and YAML whose bytes
  formatting never rewrites, while keeping generated executable source under
  the documented quality and architecture checks.
- Keep supplemental mutation and risk suites out of ordinary adoption,
  development, lock upgrades, and gates; run them only for an explicit trigger
  or once on a frozen release candidate.
- Make stable-candidate supplemental retry evidence composable: run all suites
  once, then rerun only failed or invalidated suites; reserve full repeats for
  shared mutation infrastructure, toolchain, selection, or unbounded impact.
- Keep canonical agent guidance focused on repository-specific commands, scope
  boundaries, and expensive-operation warnings; leave longer rationale in
  on-demand policy documents.

## 0.20.0 - 2026-09-02

- Add locally installed, content-addressed language packs with exact
  project selection, conformance fixtures, structured adapter evidence, and
  normal quality, architecture, build, supply-chain, doctor, and gate coverage.
- Add `docs list`, `docs find`, and `docs read` so agents can retrieve bounded,
  deterministic documentation from the exact installed release without a
  network request or guessed file path.
- Remove the source-only Polishy skill, use versioned CLI documentation as the
  detailed agent reference, and make the managed `CLAUDE.md` use Claude Code's
  native `@AGENTS.md` import.
- Add optional feature-scoped behavior-regression review with pre-implementation
  intent capture, additive task requests, `on-request`, `merge`, and
  `checkpoint` policy, concise gate status, clean-context review packets, and
  independently replayed red/green proofs bound to the exact decision.
- Extend selected behavior review with ordered dirty-state correction capture,
  evidence-bound final-state checks for task narration and rejected-code
  residue, and explicit `FINAL STATE` gate reporting.
- Add `checkpoint-gate --base REF` for accepting one completed task on a
  long-lived branch. It no-ops for an unchanged candidate, runs the Markdown
  contract for documentation-only work, validates selected behavior evidence,
  runs affected checks and focused tests, and binds the accepted HEAD plus its
  behavior-review status to the exact durable passed run report.
- Add durable checkpoint and merge run reports with bounded command logs,
  fact-based failure evidence derived from matching exact-base suites, explicit
  changed-test comparisons, and merge-wide plus latest-task test reminders.
  Add `merge-gate --resume` to reuse only validated ordinary-test receipts from
  an identical failed run; every proof, check, build, and security phase runs
  again.
- Add command-local `--help`, `-h`, and `help COMMAND` pages with syntax,
  selectors, side effects, exits, examples, and targeted usage corrections.
- Make the `agents` workflow preserve project-owned ignore rules while
  transactionally installing `/.code-polishy-reports/`; make its check and
  `doctor --strict` reject a missing report-artifact rule.

## 0.19.0 - 2026-08-28

- Make the self-mutation runner enforce its declared efficacy and mutant-
  coverage thresholds, exclude host-inactive Go source, and canonicalize
  artifact-security temporary roots before containment checks on macOS.
- Remove tautological, private-choreography, and human-snapshot tests; replace
  them with independently calculated release and artifact evidence plus
  observable boundary coverage. Correct the copyable setup URL in the README.
- Preserve source comments by default and let repositories set
  `quality.allowComments` to `false` to activate fail-closed language scanners,
  a closed machine-directive registry, and mapped design rationale.
- Add the `design-context` command for bounded source-specific rationale.
- Select an authorization-free documentation merge level for ordinary Markdown
  with zero application tests, builds, supply-chain providers, or artifact
  checks.
- Enforce sealed Markdown formatting and cross-platform UTF-8, containment,
  local-link, image, fragment, deletion-safety, and product-input escalation.
- Print a prominent non-blocking reminder when tests change, and define
  tautological and change-detector tests in canonical policy.
- Enforce Python cyclomatic complexity through policy-owned Ruff C901 with a
  shared fails-at threshold of 10, and type check Python by default with
  policy-owned `ty` 0.0.65 at its normal diagnostic severity.
- Add a one-time AI adoption setup wizard that presents optional choices with
  their defaults and repository-specific recommendations before configuration.
- Clarify that both the agent and user are CEOs with ADHD while shortening
  generated guidance without changing its remaining policy meaning.
- Advance the exact release manifest contract to version 3 and record the
  carried `ty` executable.

## 0.18.0 - 2026-08-27

- Apply the 30-day admission policy to standalone third-party executable pins,
  with fixed upstream timestamp resolvers and exact expiring assessments.
