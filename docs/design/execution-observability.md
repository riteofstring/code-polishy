# Execution Observability and Repository Facts

Repository classification depends on the fully composed policy. Code Polishy
therefore attaches a path-fact cache after packs and policy modules have been
applied, and replaces that cache whenever a different configuration is used.
Language, generated/data/test status, executable status, and module ownership
are computed once per path for that immutable configuration. Returned slices
are copied so a caller cannot change cached authority.

Root bootstrap wrappers are policy-sensitive inputs. When their bytes match the
active release's canonical templates, repository facts classify them as managed
control artifacts rather than project source. Drift removes that classification.
This preserves global policy selection without inventing application-module
ownership for release-managed onboarding files.

Glob matching uses a bounded process cache of compiled, anchored expressions.
This preserves the segment-aware `*`, `**`, `**/`, and `?` grammar while
avoiding compilation for every path-to-pattern comparison. The cache contains
derived policy machinery only; it does not retain repository contents.

Selected checks still run repository-wide coverage when a selected control
file can change global policy. They may add source-bound analyzer inputs for
declared runtime contracts, but they do not add unrelated project sources.
Reports expose requested and expanded paths, analysis-context paths, graph
size, total evaluation time, phase durations, exact analyzer commands, resource
wait, analyzer-owned Vulture subphases, and cache activity so retained evidence
identifies both scope and cost.
The observation wrapper forwards structured process results unchanged to suite
execution. Recording an exit status while discarding it from the caller would
make native test-artifact validation disagree with the command that produced it.
Configured prerequisite checks resolve registered executables through the
governed tool inventory. Doctor uses these absolute paths instead of ambient
PATH entries, so an ambient executable cannot conceal a missing member of an
installed tool bundle. Unregistered external commands retain ordinary host
discovery.
Gate execution forwards typed streams through the same planned-command, log,
and attempt-recording path. Consumers validate bounded records incrementally;
the diagnostic log retains its existing bounded head and tail. Streaming does
not introduce an aggregate capture limit or permit reuse without the facts.
Consumer failures remain failed command attempts.
Bounded capture overflow is an operational failure even when the child exits with
a normal test-failure code. A partial stream cannot establish native outcome
evidence or a regression-proof red result. Cancellation and timeout retain their
more specific failure categories.

Sealed commands receive one private writable temporary directory through
`TMPDIR`, `TMP`, and `TEMP`. Windows native tools use `TMP` or `TEMP` rather than
`TMPDIR`; omitting them can send compiler scratch files to the Windows directory.
The runner removes the private directory after the command and its descendants
finish. Ambient temporary-directory settings are not required for native tools.

Explicit environment selection uses operating-system name lookup: Windows names
are case-insensitive, while Unix names remain case-sensitive. Only requested
names are inherited, including values explicitly set to an empty string.

Test command validation unwraps literal `env NAME=value` prefixes before
applying the existing no-op, shell-evaluation, and empty-test checks. These
assignments are process-local values; they do not change the host inheritance
declaration or invoke a shell. Managed virtualenv executable resolution and
bounded Unix descendant cleanup follow the [Python runtime boundaries](python-adoption.md).

Repository-wide Python dead-code analysis runs only for an explicit complete
selection or merge gate. Focused Python checks run selected Ruff and ty work;
they do not construct global reachability evidence that cannot establish a
complete-project result. Vulture still reads the full project when selected,
but framework walks are limited to diagnostic targets, repeated exact ancestry
queries are memoized, and its response records source parsing, Vulture scan,
type-fact, contract, reachability, and diagnostic durations.

Cache lifetime follows its evidence lifetime. Repository facts are reused
within one command after configuration composition. Cross-process analyzer
results are reused only through an existing digest-bound receipt mechanism;
ordinary files are never trusted from a timestamp-only persistent cache.

[Rust and shader input coverage](rust-inputs.md) defines the Rust settings that
expand policy selection and WGSL's source classification. Language recognition
does not establish analyzer availability or Cargo workspace resolution.

Candidate test retries are outcome-bearing attempts, not baseline diagnostics.
The first full attempt establishes all tests except the observed failures; an
optional repository-declared retry command can establish those failures at a
narrower runner-native boundary. A passing retry therefore satisfies the suite
while both attempts remain immutable in the report, but only after a normal
test-command exit; infrastructure and artifact failures stay diagnostic.
Baseline replays remain diagnostic and cannot satisfy the candidate. The gate
runner, rather than the report renderer, authorizes the configured retry command
and writes the receipt for the resulting combined outcome.

Failed-run resume is an optimization over complete gate execution, not a
precondition for recovery. A valid failed report with the exact current gate
identity contributes only eligible ordinary-suite receipts. When no run exists
for that identity, the gate executes every phase. Once an exact run directory
exists, missing or invalid report evidence is an integrity failure and cannot
be reclassified as absence.

Artifact-security execution has an early preparation boundary and a post-build
scan boundary. The gate plan places daemon selection, scanner preparation and
database acquisition before ordinary suites, while the artifact owner retains
the private runtime and database until scanning or early exit. Keeping the same
runtime avoids a second network dependency after tests. Cleanup remains a planned
command on every exit, and expiry is rechecked after the intervening work. The
standalone artifact command uses those same phases without intervening tests.
Gate-specific recovery belongs to the engine because only it knows the original
base and failed-run receipts; standalone scanner diagnostics retain their own
command scope.

Some scanners use a nonzero exit to report findings rather than an operational
failure. The gate records such an attempt as report-bearing only when the
planned command declares a recognized protocol and its protocol-specific parser
accepts a complete, nonempty finding report. The original exit status remains
in evidence, while malformed, empty, timed-out, canceled, and operational
results remain failed commands. OSV-Scanner's exit status 1 is the first such
protocol; vulnerability assessment policy, not process status, decides whether
its accepted report permits the gate to pass.
Standalone scanner calls use the same exit conditions. A timeout or operational
failure remains a scanner finding even when an advisory was emitted before the
failure; assessing that advisory cannot erase the failed scan.

Dependency review is a separate pre-install phase. It compares historical
inventory and runs built-in candidate checks, with the same Git-evidence lifetime
as the full online profile. Repository provider capabilities do not establish
whether their commands install dependencies or invoke build backends. This phase
therefore never executes those providers, pack adapters, or artifact preparation.
It reports every deferred check and the required post-install command in both
normal terminal output and the durable report; installed license evidence is
also deferred. Coverage still validates provider
declarations. Full supply-chain verification and merge gates retain provider
execution and scanner self-checks. The boundary is phase selection, with no
command-name blacklist or new declaration claiming arbitrary code is read-only.

Scanner source paths can use either the caller's repository-root spelling or
its physical path. Scope normalization resolves only the repository root and
still rejects paths outside it. Projected scans validate the exact private input path before normalizing it to
the logical projection and attributing findings to the original lockfile; a root
alias does not authorize another projection or source. Captured scan inputs travel
through the planned runner with their logical commands. The snapshot owner alone
materializes and consumes the private input; the gate retains normal command
accounting on both execution and raw-result replay. See [Security evidence
lifetime](security-evidence.md).

Vulnerability reports identify the actual owner for every assessment, including
agent-owned decisions, without implying human sign-off. Assessed findings stay
visible with their disposition and expiry. See
[Dependency assessment decisions](dependency-assessments.md).

The final terminal result groups verdict, saved-report path, selection and at
most five actionable blockers first. Nonblocking findings and accepted outcomes
receive compact summaries. The quality boundary's `fields.analysisOutcome`
classification alone identifies optional candidates; generic warning severity
does not imply optionality. The complete managed report retains every occurrence,
remedy and assessment. Explicit filters, grouping, unlimited display and verbose
inspection retain detailed output and its requested bounds. Re-rendering saved
JSON needs no analyzer execution. Presentation never changes verdict or exit
status, and a missing report after operational failure is not success.

Formatting finalizes only its own findings and exact matching exceptions.
Configuration composition, data syntax and protected-write checks still guard
writes, but unrelated vulnerability/release-age assessments and exception
housekeeping belong to checks and gates. Policy-module and pack resolution remain
formatting prerequisites; unrelated GitLab dependency inspection does not.

Suite reuse carries original duration separately from zero current execution.
Plans expose cost, scope, comparable executed duration and age, resource wait,
and exact reuse or non-reuse reasons. Timing observations reuse validated gate
history or an exact receipt, never authorize reuse, and remain unknown without
suitable history. No new telemetry store or cache-maintenance step is needed.

When listing findings, the terminal renderer preserves individual facts while
referencing shared remedy, next-command, and producer blocks. These components
group independently by their complete values, so different rules can share
advice without conflating different command arguments, working directories, or
producer prerequisites. Assessment blocks likewise share only identical
assessments; each advisory retains its observed severity. Groups contain only
displayed occurrences and stay within their output stream so redirected failures
and nonblocking findings each retain their guidance. Grouping is presentation
only: complete machine reports retain every finding's remediation and assessment.

Nonblocking follow-up commands and producer instructions are labeled as optional
investigation. Suggested commands use `optional` rather than `next` in terminal
references and blocks. The existing failure distinction separates those
groups from blocking recovery. Machine consumers interpret available actions
using the finding's severity; command presence does not require execution or
acknowledgement.
Other task and policy obligations remain independent of these command labels.

Grouping indexes complete serialized values together with their output stream;
an ordered list retains first-seen group references. Lookup does not scan earlier
groups, so an unlimited display scales with its input and output size. Commands
use POSIX literal quoting on Unix and PowerShell literal quoting on Windows,
including the invocation operator for quoted executables. The displayed shell
syntax does not change command identity or the report's argument arrays.
PowerShell escaping includes its four Unicode single-quote delimiters as well as
the ASCII apostrophe, keeping paths containing these characters literal.

Test-quality guidance belongs in the verification policy, without per-report
reminder metadata or advisory-only checkpoint reads. Checkpoint receipts still
record the accepted base, candidate, review selection and passed gate evidence.
Receipt publication retains candidate and field validation; report and test
receipt readers retain their own evidence checks.

Findings also retain their producing verification phase, source or security,
through report composition and serialization. Coalescing preserves separate
observations across those phases so a security refresh replaces only its own
outcomes, including suppressed and assessed findings. Rule names do not confer
ownership. See [Security evidence lifetime](security-evidence.md).

Contained asset links have a read-only identity shared by formatting snapshots
and provider context. It binds link text, canonical target, and bounded target-file
hashes. Targets must contain owned image, media, font, or PDF assets; escaping,
broken, cyclic, nested-link, control, and executable targets fail verification.
Inventory retains link entries without traversing them. Formatting protects the
link and its target identity. Before any native, bundled, or provider formatter
is selected, every symbolic link is removed from both its file and candidate
inputs while remaining in the protected outcome inventory. Ordinary content reads
and all provider edit targets retain the strict regular-file boundary, including
every parent component; a link cannot become an authorized write route. No new
asset-link configuration is required.

Bounded directory inventory uses the same canonical, contained, non-linked parent
checks as regular-file reads. Opening must retain the inspected directory's
identity. It returns direct entries only and fails if the selected entry budget
is exceeded; callers still validate each selected file through the regular-file
boundary. Cargo's archive-license reader uses this to discover physical cache
directories without interpreting their opaque names as registry authority.
