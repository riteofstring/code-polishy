# Agent Workflows

Read this entry point when applicable workflow context is missing or invalidated.
Retain it while the locked release and relevant policy remain unchanged.
Use `./code-polishyw` for every `code-polishy` command below; in PowerShell use
`.\code-polishyw.ps1`. The wrapper selects the repository's exact release.
Read the conditional procedures only when their stated trigger applies.

## Start and complete ordinary work

1. Use the caller's checkout and preserve unrelated changes. Read-only questions
   need no task session or tests. Answer capability, footprint,
   and quality-trend questions with `capabilities --query "QUERY"`,
   `size [--base MERGE_TARGET]`, and `trends [--since DATE] [--branch NAME]`.
2. Retain the applicable workflow, design context, and selected skills while
   release, policy, scope, mappings, locked skill pins, and relevant documents
   remain unchanged. Retrieve missing scoped rationale, handoffs, and skills
   with `./code-polishyw design-context --files PATH...` or repeated
   `--module NAME`. Use repeatable `--new-path PATH` for intentional creation,
   alone or with `--files`; do not create placeholders or select the repository
   to obtain context. When `design-context` returns selected skills, read each
   verified `entrypointPath` directly, apply `invocation` as its mode/argument
   directive, run only returned `scriptPaths`, and never invoke ambient skills
   by bare name. An agent already executing a selected skill—or acting as a
   delegated child or checker spawned by one—must not re-enter or restart
   selected skills.
3. Record `git rev-parse HEAD` once when a task base is needed for changed-scope
   verification. HEAD does not certify a clean candidate; existing dirty changes
   remain visible. Read selected rationale and handoffs, refreshing only context
   that changed or was lost. Missing mappings alone require no maintenance task.
4. Implement the simplest end-to-end fix for the demonstrated need. Add machinery
   only when it reduces total complexity and failure risk. Honor
   `quality.allowComments`. Update mapped rationale when ownership, invariants,
   dependency direction, or consequential tradeoffs change. Mapping gaps alone
   do not block routine edits or require a document for every module.
5. Verify according to the event table below. Complete any requested review using
   its conditional procedure.
6. Commit task-owned progress at meaningful milestones, roughly every one to two
   hours during long work. Progress commits may be unfinished or failing; record
   what remains and verification status. Finish required verification and commit
   remaining task-owned changes before delivery unless the caller requested an
   uncommitted handoff. Public API cutovers must be coherent at merge or release.
   Push, publish, and pull-request operations require explicit authorization.

Context discovery is read-only and never initializes a task or runs checks.
See [task context](capabilities.md#start-a-task).

Python unused-code candidates and generated JavaScript semantic warnings are
optional advice. These warnings alone require no cleanup, investigation, waiver,
or acknowledgement to complete a task. Investigate when relevant to the requested
work or supported by evidence of a defect. A warning's reappearance alone does
not warrant repeating prior triage. Suggested follow-up commands and producer
instructions are optional investigation aids; ordinary verification selection
still governs which checks run.

## Choose verification from the event

If a selected gate immediately follows and subsumes the same checks and tests,
skip the completed-task `check` / `test --changed` sequence. Earlier exact tests
remain useful feedback during editing. `test-levels` is optional inspection,
never a required preliminary command. Capture each result once and inspect its
[saved report](reports.md#capture-once-inspect-the-saved-report) for other views;
changing display flags on an evaluation command executes verification again.

| Event                                                                                                | Action                                                                          |
| ---------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------- |
| Read-only question, status request, checkout, fetch, clean merge or rebase, tag, or push preparation | None                                                                            |
| Ordinary prose-only Markdown change                                                                  | Format and documentation checks                                                 |
| Coherent runnable source change or manually resolved source conflict                                 | One affected exact test                                                         |
| Completed source task with no final gate immediately next                                            | `check --git-changes` before committing, then `test --changed --base TASK_BASE` |
| Selected checkpoint review or accepted verification record needed                                    | `checkpoint-gate --base PREVIOUS_CHECKPOINT` after commit and selected review   |
| Genuine merge or release checkpoint                                                                  | One `merge-gate --base MERGE_TARGET` through its configured owner               |
| Stable release candidate                                                                             | Only explicitly selected supplemental suites                                    |

A checkpoint is selected when checkpoint review or an accepted verification
record is needed; branch longevity alone does not select one. It replaces the
same completion checks and changed-scope tests.

Control Markdown and product-input Markdown follow source verification. A
prose-only conflict remains documentation-only. Do not test after every edit or
chat turn, or run changed-scope tests immediately before the same final gate.

Ordinary task completion, a requested commit, and delivery do not select a merge
gate. At a genuine merge or release checkpoint, honor
`verification.finalGateOwner`: `local` is the default; `ci` assigns that one
execution to CI. Duplicate it only when the caller requests independent evidence.
Resolve the merge target from an explicit target, checked-in guidance,
`origin/HEAD`, then `origin/main` or `origin/master`. Task-scoped commands keep the
recorded task base; they do not substitute the merge target automatically.

Supplemental suites require an explicit caller request, a checked-in workflow
for the event, or a release-checklist selection. Declarations, including
`tests.requiredSupplementalKinds`, never schedule them. Use
`test --supplemental --resume` for selected retries. Run all only without trusted
evidence or after shared infrastructure, toolchain, selection, or unbounded-impact
changes. Credentialed, destructive, or live-provider probes require named
external approval. See [verification and evidence](policies/verification.md).

## Read conditional procedures when selected

Use `./code-polishyw docs read TOPIC...` to retrieve several release-owned
catalogue topics or exact document paths in one invocation. Use
`./code-polishyw docs read verification --section 'Reusable test evidence'`
for one section and its subsections. Retained context needs no reread as proof.
`docs find QUERY...` locates other policy references. Add `--situation NAME` to
`design-context` when the named situation actually applies; it selects
matching repository handoffs without authorizing their operations. The table
below identifies the corresponding release-owned procedure to read only when
its context is missing.

Published Python libraries use the [library dependency policy](policies/supply-chain.md#published-python-libraries):
declare exact manifests in `supplyChain.pythonLibraries`, keep consumer
compatibility ranges, and pair them with compatible exact development-group
pins and frozen locks. Build requirements and tool inputs remain exact.
Treat changes to compatibility metadata as package API changes.

| Trigger                                                                  | Topic and procedure                                                                                                                                                                                                                                                                                   |
| ------------------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Dependency change or advisory investigation (`--situation dependencies`) | `supply-chain`: [dependency updates](policies/supply-chain.md#dependency-updates) and [security decisions](policies/supply-chain.md#dependency-security-decisions)                                                                                                                                    |
| Adding or upgrading a pinned skill pack                                  | `skill-packs-design`: run `skill-pack inspect --output-dir DIR`, complete a two-agent malicious code and instruction audit (primary agent + independent second agent) unless the owner explicitly waives it, present both summaries, then record `skills.packs[].approval` and run `skill-pack setup` |
| Adoption or upgrade (`--situation adoption` or `upgrade`)                | `ai-adoption`: [bootstrap](ai-adoption.md#bootstrap-a-clean-policy-base) and [upgrades](ai-adoption.md#upgrades)                                                                                                                                                                                      |
| Release preparation (`--situation release`)                              | `release-checklist`: [release procedure](release-checklist.md)                                                                                                                                                                                                                                        |
| Requested agent or architecture review                                   | `agent-reviews`: [review boundaries](agent-reviews.md); `architecture`: [architecture review](policies/architecture.md#architecture-review-workflow)                                                                                                                                                  |
| Requested bug review                                                     | `bug-review`: [systematic bug investigation](bug-review.md)                                                                                                                                                                                                                                           |
| Selected reliability reminder                                            | `end-to-end-reliability`: [decision questions](policies/end-to-end-reliability.md)                                                                                                                                                                                                                    |
| Matching repository operational handoff                                  | `operational-handoffs`: [context selection and authority](operational-handoffs.md)                                                                                                                                                                                                                    |
| Genuine checkpoint, gate retry, or evidence transfer                     | `verification`: [checkpoints](policies/verification.md#verification-checkpoints), [receipts](policies/verification.md#reusable-test-evidence), and [retry rules](policies/verification.md#gate-reuse-and-failed-run-resume)                                                                           |
| Requested isolation or unattended work                                   | `task-sessions`: [scope and lifecycle](task-sessions.md)                                                                                                                                                                                                                                              |

During upgrades, outgoing guidance governs until the exact verified incoming
release atomically rewrites the lock. Only that incoming lock mutation is allowed
before cutover. Incoming guidance applies immediately afterward; follow the
upgrade procedure for any newly selected review requirement.
