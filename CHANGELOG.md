# Changelog

## Unreleased

- **`lossless update` and `setup` no longer print "load service: exit status 5" on macOS.** They loaded the new service before launchd had finished unloading the old one. They now wait for it.

## 0.1.49 — 2026-12-15

- **`ask` returns up to eight records when more than five match the goal strongly.** Many asks have more than five records worth reading, and the limit of five was hiding them. Five still come back as before; a sixth to eighth are added only when each matches strongly. On three sets of real asks labelled by blind judges this returns 0.25 to 0.7 more clearly useful records per ask, and a returned record is as useful on average as before. An answer is about a third longer on a large store; a small store keeps answers of five. The default `limit_tokens` goes from 1200 to 2000 to make room; an ask that sends its own limit keeps it.
- **`lossless doctor` checks for a split repository about four times faster,** and a `git` call that hangs is given up on after five seconds instead of holding an ask or a doctor run.
- **An omp subagent's transcript is no longer read as a session.** omp runs the lossless extension inside its subagents, so each one sent its own transcript, which opens with the parent agent's brief in the user's slot. Lines of the brief were stored as the user's rules and the user's own words. The watcher already skipped these files; now the hook does too. A subagent's own `ask` and `remember` calls still work and are still kept. `lossless inspect --prune` retires what was already stored from them.
- **In omp, a `remember` or `ask` that names no repository uses omp's working directory** instead of failing with "project or workspace_root required". Run `lossless setup` to refresh the extension.
- **After a compact, the checkout file usually has a goal again.** It is built from the last thing you typed, but Claude Code now writes a large bookkeeping line right after each compact, which filled the part of the tape lossless looked at, and harness notices counted as typing. Replayed on real compacts, a goal is found about three times in four, up from one in six.
- **`remember` checks the record type.** Clients do not enforce the list of types, so records were stored as "rule" or "lesson", which nothing else recognizes. "rule" and "preference" now become a constraint; any other unknown type is refused with the list. An agent can also no longer store a record as the user's own words.
- **A slow daemon is no longer reported as a missing one.** A call that times out now says the daemon is running and, for `remember`, that the record may already be stored, instead of telling the agent to start a second daemon.
- **On macOS the daemon no longer runs as a throttled background job.** launchd limits the CPU and disk I/O of a job that does not say what it is, and the daemon is what an agent waits on mid-turn. Run `lossless setup` to refresh the service.
- **"Background agent … was stopped by the user" is no longer kept as something the user said.**

## 0.1.48 — 2026-11-24

- **`ask` returns the records that match the goal best.** Records used to be picked by kind: a failure first, then at most two of each kind, then several rescue steps. Now they come back in order of how well their words match the goal, plus a bonus for each file they share with the ask. On 100 real asks whose every returned record was labelled by two blind judges, the answers went from 4.0 to 5.0 (of 10) on one set and from 5.2 to 6.6 on a second set the change had never seen; 64 answers got better and 17 got worse. Records judged not useful fell from about a third to about a fifth. `LOSSLESS_RANKER=v1` in the service's environment brings the old order back for this release.
- **About a third as many warnings, and they are right more often.** A warning now only ever points at a record in the context. The failed attempts a warning cited were useful for the goal 26% of the time before and 59% now.
- **The recurring-failure warning is gone.** It was meant to flag a script or check that keeps tripping, whatever the ask was about. In practice it keyed on ordinary hyphenated words, came back on most asks, and the rule it quoted applied to the goal 7% of the time. A standing rule that matches the ask still comes back, and warns, like any other record.
- **An older decision is no longer hidden when a later failure or a newer decision shares its file.** The records hidden this way were judged useful more often than not. Both now come back, with their dates. Of two records that say nearly the same thing one is kept: the one an agent recorded on purpose, otherwise the newer.
- **`lossless merge-project`** lists project keys that look like parts of one repository (an old remote name, a folder that later got a remote), and `lossless merge-project FROM INTO` moves one key's records and sessions under another, so one repository's memory is not split. A merge cannot be undone, so each one names its two keys; `--dry-run` shows the counts first. Restart the service afterwards. `lossless backfill` no longer undoes a merge: a session that has moved to another project is filed there. `lossless doctor` says when a repository looks split this way.
- **Docs** describe how a ranking change is measured before it ships ([docs/eval.md](docs/eval.md)).

## 0.1.47 — 2026-11-02

- **Remembered decisions keep their place in the context again.** 0.1.46 let the step that makes room for a standing rule push out any record that does not warn, and decisions stopped warning in that release. On a replay of real asks that changed about a third of the answers, usually swapping a decision recorded about the exact task for a looser rule. Decisions are protected again: on the same asks the context now matches 0.1.45 exactly, with the smaller set of warnings from 0.1.46 (about 1.7 per ask instead of 2.75).
- **Fewer real failures mistaken for tests that fail on purpose.** "The checkout test failed first with a timeout" and "red on CI and green locally" are failures, not test-first steps; wording like that now counts as a test-first report only beside a new test or a pass after it.
- **Docs** no longer describe a decision warning.

## 0.1.46 — 2026-11-02

- **Claude Code's copies of each request are no longer read as turns.** Recent Claude Code versions write every message they send to the model a second time, in an `api-request-blob` line. Every turn in it is also on its own line, so lossless was reading each one twice. The copy carries harness text in the user's slot, so compact resume instructions and pieces of skill files were stored as the user's rules, and harness lines such as "Permission granted for: …" were stored as the user's own words. Every claim in a copy was also written a second time, a couple of seconds later. Those lines are now skipped. Records they already produced stay in a store until they are retired by hand with `lossless supersede`.
- **A message queued while the agent works is read as its session's.** Claude Code writes a message you type mid-turn on a line with no note of how the session was started, so in a session a program started, a queued prompt was kept as something a person typed. It now takes the session's from the lines around it.
- **A test that fails on purpose is not stored as a failure.** Test-first reports ("every new test failed first and then passed", "RED: 12 failed against the old code") were stored as failed attempts and came back as "do not repeat" warnings on unrelated work. They are now dropped when a turn is read, and `lossless inspect --prune` retires stored ones. A report that also gives a cause ("failed first because …", "failed before the fix: the cache ignored the tenant") is kept, and records an agent wrote with `remember` are never retired.
- **Fewer warnings, and the ones left say something the context does not.** "Existing implementation may already cover part of this goal" came back on nearly every ask and only restated a decision already in the context, so decisions no longer warn; they still come back first in the context. A failed attempt warns only when an agent recorded it with `remember` or it shares a file or a code identifier with the ask (or matches it closely by meaning when an embedder is configured); one picked up from a conversation that only shares words with the goal still comes back in the context, without a warning. Standing rules warn as before.

## 0.1.45 — 2026-10-24

- **Warnings of the same kind come back as one line.** An ask often carried five or six warnings that were the same sentence with a different record id, and agents rarely opened any of them. Now each kind is one line that lists every id: `Prior attempts at this goal failed (see A, B). Do not repeat them without new evidence.` No warning and no id is dropped; a kind with a single record keeps its old sentence. On a replay of real asks this cut the lines per ask by about a third, with the same records packed.
- **A recurring-failure warning now says what the rule is.** It used to name a record id and ask the agent to open it; agents mostly did not, and then broke the rule the record described. When an agent wrote that rule with `remember` and it has no markup, the warning quotes its sentence, with its id and date. A rule picked up from a conversation, or one with markup in it, is still cited by id only: this warning fires on every ask and is treated as blocking, so it never carries text nobody chose to record. It still fires whatever the ask is about, so a trap is flagged even when the goal shares no words with it.
- **`ask` and `remember` with only a session id book to the right place.** A call that carried just the harness's session id now takes the project and the workspace from the session lossless already indexed, so it no longer fails for a missing project and the workspace-dependent steps (`[verify]` marks) still run. A project or workspace the caller sent always wins, the two are never mixed from different repositories, and a session id indexed under more than one project fills nothing rather than guessing. `remember` now ignores placeholder session ids such as `default`, the way `ask` already did.

## 0.1.44 — 2026-10-23

- **An idle watcher tick costs about an eighth of what it did.** 0.1.43 stopped re-reading transcripts every tick, but a tick still statted every known transcript, lstatted every harness directory, read the whole session table and opened the Codex state database, about 30 ms of CPU every 2 s on a store with a few thousand sessions. Now a file or directory unchanged for 10 minutes is looked at about every 30 s (15 ticks at the default interval, fewer with a longer `--watch-interval`) on a slot spread by its path, the session list is kept between ticks (re-read when any process adds, changes or removes a session, which a trigger-kept version number on the session table shows, or on the 5-minute full pass), the Codex state database is re-read only when it or its WAL changes, and the tick's working buffers are reused. The same tick now costs about 4 ms. Hooks still report each turn as it happens; the watcher, which catches what a hook missed, picks up a turn in a session idle for 10 minutes or more within about 30 s instead of 2 s.
- **Catch-ups redact about ten times faster.** Every new transcript line runs through the secret patterns before it reaches the tape, and that was most of a catch-up's CPU. Each pattern now first checks for a literal it cannot match without (`AKIA`, `ghp_`, a database URL scheme, a `password=`-style key), so most lines skip most regexes. What gets redacted is unchanged: a differential test and a fuzz test compare every line against the regex-only path.
- **Asks and hook catch-ups stop running git on every call.** Resolving a workspace to its project ran `git` once or twice per ask and per hook catch-up. The answer is now kept per workspace: an `owner/repo` key for 10 minutes, a key for a workspace with no remote yet for 30 seconds, so records move to `owner/repo` soon after you add one.
- **Session lookups use an index.** Looking a session up by id (every remember, every ask that carries one) and listing a project's sessions (an ask without one) read the whole session table; both now go through an index created on startup.
- **A catch-up that changes nothing writes nothing.** Re-recording an unchanged session row was a database write on every hook catch-up.
- **A slow ask leaves a line in serve.log.** An ask over a second logs where the time went: the ask-time catch-up and how many sessions it copied from, the project lookup, the rest, and the daemon's CPU over the same window. The line names no goal, path, project or session.

## 0.1.43 — 2026-10-22

- **The watcher no longer costs half a core while nothing happens.** Every 1 s tick walked every harness root and opened and parsed the head of every transcript to find its cwd — 2,400 opens and JSON parses a second on a machine with 9.8 GB of Claude projects — then ran a cursor query and the idle-seal stats for every one of 5,700 targets. `serve --watch` had used about 104 CPU-hours in 8 days. The watch loop now keeps what it learned between ticks: a transcript's cwd is peeked once (an empty one again when the file changes or on the 5-minute full pass), a directory is re-read only when its mtime moves, the OpenCode session list is re-read only when `opencode.db` or its WAL changes, and a target found caught up and seal-checked is skipped while its file's size and mtime (or its harness update time) hold. An idle tick on that machine went from about 720 ms of CPU to about 30 ms. Anything modified within the last 2 s is not trusted to the cache, and every 5 minutes a tick runs everything in full, so an idle seal comes at most 5 minutes past its threshold.
- **A catch-up that fails is not retried every tick.** A Pi subagent transcript (`subagent-artifacts/*_transcript.jsonl`) has no cwd, so its catch-up fails, and 80 of them were retried every second. A failed file is tried again when it changes or on the 5-minute full pass.
- **An OpenCode session is listed once per key.** Once ingested it is listed both under its virtual spool path and from `opencode.db`; the two listings used to overwrite each other's state, so every one of 2,290 sessions was checked on every tick.
- **The watcher polls every 2 s, and the interval is a flag.** `lossless serve --watch-interval 5s`, `lossless watch --interval 5s`.

## 0.1.42 — 2026-10-12

- **A store that is not there is no longer backed up as an empty one.** A run that found nothing while the bucket held files used to publish an empty generation as the newest one, so the next restore had nothing to restore — an unmounted volume or a home that moved looked exactly like a store whose files were all deleted. A root the backup reads (`raw/`, `export/`, `index/`) that is gone while the bucket still holds files from under it now fails the run, and the previous generation stays the newest; `lossless backup --allow-missing` publishes what is left on purpose. A root that is merely empty is a real change and still publishes.
- **A store root that is a symlink is backed up, and a root that cannot be read fails the run.** `raw/` (or `export/`, `index/`) moved to another volume and left as a symlink was silently skipped — the walk never followed the root itself — so the next generation dropped those files while the run reported success. The walk follows a symlinked root now, and a root that is there but unreadable fails the run instead of being quietly left out.
- **`restore` refuses only the daemon holding the home it is restoring into.** The check used to block on any lossless daemon on the configured sidecar URL, so the restore drill into a scratch home failed while the real daemon was up. `/health` now names the home it serves to a caller on the same machine, by a tag (a hash of the path, not the path; symlinks are resolved first, so two spellings of one home agree), and a daemon for another home no longer blocks the restore. A daemon too old to send the tag is still taken to hold the home.

## 0.1.41 — 2026-10-12

- **omp (oh-my-pi) is a supported harness.** `lossless setup` now writes omp's pieces too: `~/.omp/agent/extensions/lossless.ts` (catch-up on `turn_end`, `session_before_compact`, `session_compact`, `session_shutdown`), MCP in omp's native `~/.omp/agent/mcp.json`, the skill in `~/.omp/agent/skills/lossless/SKILL.md`, and the always-on rule in `~/.omp/agent/RULES.md`. `RULES.md` is omp's always-apply rule file; its `AGENTS.md` is deliberately left alone because that is the single user *context* file omp keeps, so a lossless block there would shadow the user's other global instructions (`~/.claude/CLAUDE.md` included). `lossless doctor` checks all four, and `~/.omp` relocations are honored (`OMP_HOME`, `PI_CONFIG_DIR`, `PI_CODING_AGENT_DIR`). New `lossless hook-omp`.
- **omp sessions read like Pi's tape, with omp's own shapes.** The file is `~/.omp/agent/sessions/<bucket>/<timestamp>_<uuid>.jsonl`; the bucket encodes the canonicalized cwd (`-<home-relative>` under home, `-tmp-<temp-relative>` under the temp root, else `--<absolute>--`) and is not reversible, so a session id handed over alone is looked for under every bucket. Written files open with a fixed-width 256-byte `type:"title"` slot before the `session` header, which is where the cwd peek reads. Subagent transcripts (`<ts>_<id>/<AgentName>.jsonl`, beside the tape) are skipped, like Claude's `agent-*.jsonl` dumps.
- **omp's bookkeeping lines are not memory, and neither is an inlined `@file` mention.** The new entry types (`title`, `title_change`, `model_usage`, `service_tier_change`, `reset_boundary`, `ttsr_injection`, `credential_pin`, `session_init`, `mode_change`) are skipped and `compaction` still marks a compact. `bashExecution` and `pythonExecution` count as tool output, and a `fileMention` — the inlined contents of an `@file` mention, which used to be read as something the user typed — is dropped; that role exists in Pi's tape too, so Pi sessions get the same fix.
- **omp has no session-id environment variable, so the extension stamps the id.** omp mounts MCP servers as `xd://` device paths, so `ask` / `remember` / `get_record` arrive as a `write` to `xd://mcp__lossless_ask` with a JSON `content` string; the extension rewrites that JSON with the harness's own session id (the id from `ctx.sessionManager.getSessionId()` wins over anything the model sent), and a direct `mcp__lossless_*` tool name is stamped as well. The `session_id` description on all three tools and the installed skill now name omp.
- **A `remember` from any harness kept its session id again.** `lossless mcp` reaches the daemon over HTTP, and the remember request dropped `session_id` (and `harness`) on the way, so every remember that a harness had stamped was booked to the session "manual" instead of the one it came from. Ask and get_record were unaffected. Found by running the omp adapter end to end.
- **A catch-up hook is no longer in its harness's process group.** The Pi and omp extensions run `hook-pi` / `hook-omp` in the background so a turn never waits on it, which also meant a harness that exits right after `turn_end` or `session_shutdown` could take the child with it before it had read its payload. The child is now detached, so the copy finishes either way; `session_before_compact` still waits synchronously. (Five print-mode omp runs landed the tape before and after the change, so this is hardening against a timing window rather than a reproduced loss.)

## 0.1.40 — 2026-10-12

- **The rule for what counts as your typing is stricter and is applied when records are read, too.** A turn is stored as `said` only if it carries no block markup: any closing tag, any tag shaped like the ones tools write (a hyphen, underscore, or colon in the name), and any comment or declaration turn the whole turn away. The two wrappers that are still accepted (an editor's open-file or selection block at the front, and the wrapper around a message delivered mid-turn) must be in their exact form with no markup inside. `ask` runs the same check on stored records, so one written by 0.1.36 to 0.1.39 under a looser rule stops appearing.

## 0.1.39 — 2026-10-12

- **A turn with a paste or tool output in it is not stored as something you said.** 0.1.37 and 0.1.38 tried to cut pasted and tool-written blocks out of a turn and keep the rest. Text inside a block can contain the block's own closing tag, so no cut is reliable. The rule is now the other way round: after an editor's open-file and selection blocks at the front, and the wrapper around a message delivered mid-turn, any block markup left anywhere in the turn means the turn is not stored as `said` at all. Typing about markup ("`<div>` wrappers should be flex", "set it to `<your_key>`") is still kept. Sentence-level extraction is unchanged.

## 0.1.38 — 2026-10-12

- **Pasted text cannot escape its block.** 0.1.37 removed `<pasted_content>` blocks by matching opening and closing tags in pairs, but pasted text can contain those tags itself, close its own block, and leave the rest of the paste looking like something you typed. Everything from the first opening tag to the last closing tag is now removed, a closing tag with no opening tag takes everything before it, and the check runs on the whole turn rather than on the shortened copy of a long one.
- **Only editor context is stripped from the front of a turn.** The open-file and selection blocks an IDE adds are removed and your words after them kept. A turn that opens with any other closed tag block (a notification, a reminder, a hook's output) is not stored as something you said.
- **How a session was started is read from the transcript line's own field,** so the same text inside a message cannot make a program-started session look like one a person typed in.

## 0.1.37 — 2026-10-12

- **A `said` record is only written for text a person typed.** 0.1.36 stored every user-side turn as something the user said. Three kinds of text are no longer stored that way: the turns of a session a program started (Claude Code's `sdk-…` entrypoints), anything inside a `<pasted_content>` block (the words you typed around a paste are kept), and text lifted out of a `<user_query>` block in the middle of a turn (the wrapper is honoured only when the harness put it at the start). Without this, pasted or machine-written text could come back in a later session labelled as your own words.
- **A `said` record is presented as a quote, not an instruction.** The skill and the tool description now tell agents to use it as context for the current request, to check its date, and never to treat it as permission for something the current request does not ask for.
- A `said` record that still holds a pasted block stops appearing in asks.

## 0.1.36 — 2026-10-12

- **What you type is now kept, word for word.** lossless used to keep a sentence of yours only when it contained a cue word such as "never" or "don't", so most instructions ("use the smaller model for subagents", "keep the export columns in this order") never became memory. Every turn a person types is now stored whole as a record of type `said`, with the files it names and a link back to the turn. `ask` returns one when a later task is about the same thing, in your words, dated, and never as a warning.
- **`lossless backfill` reads your stored tapes again** and adds what this version keeps that older versions did not, so sessions from before the upgrade are covered too. It is safe to run twice and to run while the daemon is up, `--dry-run` reports exactly what a real run would add, and `--project` limits it to one repository. Run it once after updating.
- **`ask` no longer pads its answer.** It used to fill all five slots by record type and age when nothing in the project matched the goal, so an ask about a settings page could come back with an unrelated timeout and an unrelated rule. A record now has to share a file, a code identifier, or enough of the goal's words with the ask. Fewer than five records, or none, is a normal answer. `inspect --ask` lists what was left out as `off-topic`.
- **Agents are told when to write memory.** The skill, the always-on rule, and the tool descriptions now say to call `remember` when you state a lasting rule or preference, when a decision is made, and when an approach fails for a reason worth keeping. The old text told them to use it only as a last resort. Run `lossless setup` after updating so each harness gets the new text.
- **What is not stored as `said`:** slash commands, harness notices and status lines, text a tool put in the user's place, briefs one agent writes for another, turns that only ask a question, and turns that only steer the current session ("don't push yet"). The opening prompt of a Claude Code session you started from a terminal is always yours, however long. A prompt that opens the same way in three or more sessions is treated as a template.
- **A `said` record never crowds out other memory.** At most two come back per ask. They are searched separately, so ranking and speed for other records are unchanged, and they never outrank a record that carries a warning. When a typed record was extracted from the same turn, `ask` returns that one. Your own turns from the last ten minutes of the asking session are left out, unless the session was compacted in between.
- **Matching understands word forms for `said` records and for the padding rule:** "languages" meets "language", "back ups" meets "backup".
- `get_record` finds the transcript excerpt for a record that is dated earlier than the month it was ingested in.
- `inspect` shows a `said=` count per project; its record counts and yield notices still refer to extracted records.
- README rewritten to be shorter and easier to read on a first visit. Docs describe `said`, the backfill, and the relevance rule.

## 0.1.35 — 2026-10-06

- **Pasted diffs, code blocks, and JSON no longer turn into constraints.** When a prompt carried a unified diff (an automated code review sends the whole change) or a JSON list of findings, lossless read its lines as things the user said. A code comment such as `// never null` or a finding's `"fix": "Do not log …"` became a standing constraint, and a project reviewed this way could end up with almost nothing else in its constraint list. Lossless now reads a turn without its diff hunks, its fenced blocks that name a source or data language (```` ```go ````, ```` ```diff ````, ```` ```json ````), and JSON that stands on its own lines. What counts as pasted data is decided on the whole turn, so the end of a large diff no longer slips through when a long turn is shortened. The raw tape still keeps the full text.
- **Lines of code are not stored as memory.** A line that is plainly source rather than a sentence (a diff-marked comment or indented line, a line opening with `// ` or `/*`, a docstring opener, a statement with a trailing comment, a bare call statement) no longer becomes a constraint, decision, or failure, whichever role it came from. A bullet (`- Never push to main`) is not mistaken for a removed line, and names (`-race`, `+page.server.ts`), counts (`+1`), sentences that quote code in backticks, and text in a bare, log, or shell code fence are read as before.
- **Structured agent reports store only through workflow findings.** A JSON report used to be cut into sentences, and fragments of its string values were stored. Findings from a workflow report (`asked` with `findings`) still store as failures, whole.
- **Records of those shapes that are already stored stop appearing in asks**, and `inspect --prune` retires them. Records written with `remember` are never affected.
- Codex transcripts get the same treatment: pasted data is identified on the whole turn before a long one is shortened.

## 0.1.34 — 2026-09-26

- **Pi: MCP config follows pi-mcp-adapter 3.0.** The adapter now reads `~/.pi/agent/mcp-adapter.json` and ignores `~/.pi/agent/mcp.json`, which is reserved for Pi's own upcoming MCP support. `lossless setup` and `install-mcp` now write the lossless server to `mcp-adapter.json`, so a fresh install gets the lossless tools in Pi again, and remove lossless's old entry from `mcp.json` (other servers in that file are kept) so it cannot start twice once Pi reads that file itself. An adapter older than 3.0 still gets `mcp.json`.
- **`doctor` checks the files Pi actually reads.** It accepts the lossless server in `~/.pi/agent/mcp-adapter.json`, `~/.config/mcp/mcp.json`, or `~/.agents/mcp.json`, and no longer reports Pi as missing after the adapter update.

## 0.1.33 — 2026-09-26

- **Test and status reports no longer store as failures.** Verification narration was being stored as failures: gate summaries ("npm test 882 passed/16 skipped/0 failed; playwright 39 passed/1 failed"), self-labeled known or flaky failures ("the failure is the known worktree-only font test"), clean pass reports ("5/5 consecutive runs pass"), and non-failure statuses ("CI is pending (not failed)"). One flaky test re-reported on every gate run could fill the failure list. These no longer store.
- **The first report of a new failure still stores.** A status report that names a test stores the first time that test fails and stops repeating after that. Several cases still store as failures: a bare failing count that does not call the failure known ("playwright has 18 failures"), a failure with a stated cause ("which I bisected to commit 9e452fc", "the failure is a shared test-DB drift"), a finding that only mentions a pass ("the unit tests pass either way, but the button never receives the tap"), and a known/flaky label quoted as text. A real failure that mentions a pass elsewhere also still stores.
- **`inspect --prune` retires failures already stored as status reports.** It applies the same rule, supersedes rather than deletes, and keeps the earliest report of each failure.
- **`lossless supersede <id> [reason]` retires a record.** It stops packing and warning; the row, its text, and its export stay, and `get_record` still returns it. The reason is saved as a linked `decision` record, redacted and on the manual tape like any remembered record, and its id is printed. It works offline on the local store and refuses a remote home.
- **Incident constraints stop warning once they go stale.** A constraint written during an outage ("Since 2026-09-13 the prod key is EXPIRED, do not merge") used to block every deploy-shaped ask long after the incident closed. Now an end date (`until`, `expires`) stops the warning once the latest date named has passed, and a start date (`since`, `as of`) on incident wording (expired, down, broken, blocked, outage, not deployed) stops it after 14 days (`LOSSLESS_STALE_WINDOW`, a Go duration), unless the constraint names a later `until` date. A standing rule ("since 2026-01, CI requires Go 1.23") and a constraint with no date never decay. A decayed constraint still packs with its date; it just stops interrupting, including through recurring-failure warnings.
- **A newer constraint can re-enable a decayed one**, but only by a deterministic match: the same claim, or at least two of the same code-like identifiers. `inspect --prune` lists decayed constraints as candidates for `supersede`; it never retires them itself.
- **Sealing a tape verifies the copy before removing anything.** A seal now decompresses what it wrote and checks it against the original before unlinking it, holds the writers' lock for the whole copy, and refuses to overwrite an existing `.zst`. Every writer (hook catch-up, append, `remember`) re-checks after taking the lock that its tape was not sealed underneath it, so a line written during a seal lands in the next part instead of being lost.
- **Plain tapes nothing revisited get sealed.** The daemon sweeps `raw/` hourly and seals any uncompressed tape idle for a day, such as subagent dumps from before they were excluded or sessions whose transcript is gone. Idle-seal also now finds a session's tape in an earlier month's folder. `lossless inspect --seal-raw` shows what a sweep would seal, as a dry run.
- **`lossless bench` leaves nothing behind in `-home`.** Each run used to leave a `TestBench*` directory in the live home.
- Docs: new [supersede](docs/supersede.md) page; the algorithm and write docs describe decay and sealing.

## 0.1.32 — 2026-09-22

- **Asks record the session that made them.** In Claude Code, lossless now reads the session id that Claude Code gives its MCP servers. It only does so when the server's parent process is Claude Code itself, so a Pi or OpenCode session started from a Claude shell does not borrow the Claude id, and a nested `claude -p` records its own. Claude subagents share their parent's MCP server and record under the parent session.
- **Pi and OpenCode attach their own session id.** The Pi extension and the OpenCode plugin add the harness's session id to every lossless `ask`, `remember`, and `get_record` call, including calls made through pi-mcp-adapter's proxy tools.
- **Made-up session ids are ignored.** A `session_id` sent by the model is kept only if it looks like a real harness id (a UUID, an OpenCode `ses_…` id, or a Claude `agent-…` id). A UUID with a suffix attached is trimmed back to the UUID. Anything else falls back to the harness fill.
- **Simpler instructions for models.** The tool descriptions and the skill no longer ask models to run `echo $PI_SESSION_ID`. Send `session_id` only when the prompt shows it. Grok and Codex have no automatic fill, so send it there whenever you have it.
- **Redaction removes the secret, not the whole line.** A transcript line containing a secret used to be replaced entirely with `{"_redacted":true}`, which also threw away any decision or failure in that turn. Now only the secret becomes `[redacted]`: a token, a connection-string password, the value of a `NAME=value` assignment, or a private key block. The blank runs to the end of the token, so no tail of the secret is left behind. A private key split across several JSON strings (as in an edit patch), and any line that is not JSON, still drop whole.
- **Fewer redaction false positives.** Placeholders (`<password>`, `${DB_PASSWORD}`, `$DB_PASSWORD`), code references (`process.env.API_KEY`, `session.refreshToken`), CI secret names (`from_secret: deploy_key`), package paths (`next/font`), and file paths or git refspecs are no longer treated as secrets. Each exception covers only that shape: weak snake_case passwords, passphrases, and base64 values that start with `/` are still redacted.
- **Less narration stored as memory.** Guesses about a failure ("the push may have failed", "Either … or …"), reverts offered to the user ("Revert them if you want …"), the agent's own rejected tool calls, and hypotheticals ("… would still pass") no longer become failed or decision records. Records of those shapes that are already stored stop appearing in asks, and `inspect --prune` retires them. A real failure or revert stated next to a guess still stores.
- **Project keys for self-referencing origins.** A repository whose `origin` points at its own `.git` directory got a malformed key ending in `/`. It now gets `parent/name`, like any other local-path origin. Records already stored under the old key are not moved automatically.

## 0.1.31 — 2026-09-22

- **Pi skill text no longer turns into constraints.** Pi injects skill documents into the conversation as user text, wrapped in `<skill …>` tags, and their rules and examples were being stored as user constraints. These wrappers are now stripped along with the rest of the harness markup. Tag stripping also handles tags with attributes, and leaves a user's own angle brackets alone.
- **MCP calls fill in a missing session id from the environment.** When a call omits `session_id`, lossless uses `LOSSLESS_SESSION_ID` or `PI_SESSION_ID` if either is set. The values `default`, `none`, `null`, and `undefined` count as missing. Pi does not expose `PI_SESSION_ID` to MCP servers, so this release also taught models to read it from the shell; 0.1.32 replaces that workaround.

## 0.1.30 — 2026-09-21

- **Recurring traps warn even when the ask does not mention them.** Every warning route used to need the ask to share words, paths, or symbols with the stored record, so a rule that kept being broken could go unmentioned. After packing, lossless now groups the project's active failures and constraints from the last 60 days by code-like identifier (a CI job, a flag, a script name). A group warns when it has at least three records, no more than max(10, 5% of the window), spans at least two days or sessions, and includes a constraint. There is at most one such warning per ask, and none when the constraint has already warned.
- **Strong constraints can take a pack slot.** A constraint that lost the race for the five slots can now displace a weaker record when it has shipped overlap, a strong vector match, or the top full-text score among at least two candidates. It never displaces a top failure or a record that carries a warning, and a constraint added on text score alone does not raise a warning.
- **Guessed paths no longer switch off inference.** Agents often send paths that match nothing. When none of an ask's paths match, lossless now runs the same two-hop inference it runs for an ask with no paths.
- **Bench:** seven replay cases for recurring-trap warnings, including negative cases (no constraint in the group, another project's records, double warnings, identifiers that are too common).
- Docs: the algorithm, retrieval, pipeline, ask, and architecture docs describe the new routes.

## 0.1.29 — 2026-09-21

- **OpenCode: a reply that is still streaming no longer corrupts the tape.** lossless renders each OpenCode session from `opencode.db` and copies the result by byte offset. A reply that grew between two reads shifted the lines after it, producing truncated JSON that was then skipped, so much of the model's text from OpenCode sessions never reached extraction. The render now stops at the first message that can still change: an assistant step counts once it has completed, errored, or been followed by another step. Empty steps are skipped.
- **OpenCode tool output is captured.** It was read from the wrong field and had never been copied. It is now stored as a clipped `tool_result`, as for other harnesses, and stays out of extracted records.
- **Catch-up recovers from a cursor that is not on a line boundary**, the same way it recovers from a file that shrank: it seals the tape and copies again from the start. This also moves OpenCode sessions captured by 0.1.28 onto the new format at their next catch-up.

## 0.1.28 — 2026-09-18

- **The watcher no longer runs `git` for every idle session on every tick.** Each OpenCode (and Codex desktop) session without a known project was resolved with `git remote get-url` every second. On a store with a thousand or so sessions, one tick took most of a minute and spawned `git` constantly. Known sessions now reuse their stored project, and a new workspace resolves at most once every ten minutes. Ticks are back to tens of milliseconds.
- **Extraction is deterministic.** When a batch had more than twelve candidate records, the subset kept was random. It now follows transcript order.
- **`inspect` never splits a multi-byte character** when it clips text, which had produced invalid UTF-8.
- Filters: "I'll dispatch / re-dispatch / wait …" is planning; `failure-reason` is a field name, not a failure; quoting ask's own "prior attempt failed" warning is not a new failure; "the one-string revert" names a change rather than reporting a revert, while "we had to revert …" still stores.
- `serve` usage and docs state that it watches harness session files unless you pass `--watch=false`.

## 0.1.27 — 2026-09-18

- 0.1.26 was tagged but its release build failed. This release includes the object-storage backup from 0.1.26.
- **Fewer word-overlap warnings on long asks.** The number of shared words needed for a warning now grows with the length of the goal, and function words and the project's own name no longer count. Path, identifier, symbol, and vector warnings are unchanged.
- **Claude Code subagent reports are read as assistant text.** Subagent hand-backs and turns that only carry a `<task-notification>` were read as user text, so a subagent's self-report ("never merged, never added labels") could be stored as a user constraint. A user typing next to a notification is still the user.
- **Sentence splitting respects code.** A period inside a code span, or the dot that starts a dotfile or relative path, no longer ends a sentence: ``Never touched `.github/**`.`` used to store as "Never touched .". Sentences that end in a code span are no longer dropped.
- Filters: test summaries with zero failures ("1,200 passed / 0 failed"), lead-ins that end in a colon, "Looking into / Diagnosing / Investigating …" narration, and waits scoped to the current turn are no longer stored.
- **Shorter `inspect` output.** Sessions whose source file is gone collapse into one count, and path-only projects with no live source fold into one line.
- The watcher logs a spool replay only when it moved data or failed.

## 0.1.26 — 2026-09-17

Tagged but not released; shipped in 0.1.27.

- **Opt-in encrypted backup:** `backup init`, `backup`, and `restore` copy `raw/`, `export/`, and index snapshots to an S3-compatible bucket (AWS S3, Cloudflare R2, Backblaze B2, MinIO). Each file gets its own key (chunked AES-256-GCM) and an HMAC'd object name, the manifest is written last, the last five generations are kept, and an object is deleted only when no kept generation uses it. `restore --list` and `restore --at` pick a generation. A bucket last written by another install is refused unless you `restore` from it or pass `--take-over`.
- `serve --watch` runs backups on a schedule: hourly by default, two minutes after start when overdue, and again after fifteen minutes when a run fails. `doctor` shows backup status.
- No new dependencies: the S3 client (SigV4 signing) is built in.
- Fixed before release: with `keep=1`, retention could delete objects the current generation still needed; the scheduler survives a failed run and picks up interval changes; an empty store reports "nothing to back up"; configuration errors show in `doctor`; files removed during a backup are skipped; `restore` only treats lossless's own `/health` response as a running daemon; a refused redirect fails at once with a region hint.

## 0.1.25 — 2026-09-11

- **Grok sessions captured through Claude hooks are filed correctly.** Grok 1.0.13 runs Claude-scope hooks and passes its `updates.jsonl` event stream as the transcript, so Grok sessions were stored as Claude sessions. lossless now maps them to Grok's `chat_history.jsonl`, refuses `updates.jsonl` outright, and `inspect --prune` removes the misfiled rows.
- **The hook spool replays automatically.** Catch-ups queued while the daemon was down used to wait for a manual `ensure`. The watcher now replays them on every tick and cleans up staging files older than a day.
- **`install-hooks` repairs stale hook commands** (an old binary path or a development build) instead of treating any lossless hook as installed, and removes duplicates while leaving other tools' hooks alone. `doctor` reports hooks that point at a different binary.
- **Long turns are clipped on sentence boundaries.** Turns up to 4 KB are kept whole; longer ones keep 1.5 KB from the start and 1.5 KB from the end. The old 400-byte mid-word clip caused records that started mid-word, and dropped the middle of long subagent reports.
- Claude `queue-operation` entries are read as user turns, and a `<task-notification>` keeps only its result, so "Background command … failed" summaries are no longer stored as failures.
- Filters: sentences wrapped in a single harness tag, test-runner status lines (XCTest, `go test`, `npm ERR!`), and clipped fragments that start mid-word.
- `serve` waits up to 15 seconds for its port during a restart and timestamps its log lines. `inspect` summarizes caught-up sessions and lists only the ones that need attention.
- `release-notes.sh` matches versions exactly. CI runs with read-only permissions, a timeout, `gofmt`, and `go vet`.

## 0.1.24 — 2026-09-01

- **Claude Code markup no longer becomes memory.** Skill bodies, slash-command tags, meta shell output, and subagent prompts that arrive as user text are skipped, and compact summaries are not extracted again. A real user constraint in the same turn still stores.
- **Ranking:** "continue" needs a shared primary path; strong overlap uses the ask's own symbols (symbols inherited from the session still rank but never force a record in); two-hop inference matches full paths; the one-word targeted rule needs a question ("why not jose" warns, "add tests" does not); symbol similarity needs two shared symbols.
- Short asks fill in from the asking session's own recent tape, not the newest tape in the project.
- **`remember` records skip every read-time filter**, and paths attached to decisions are trusted. Decisions also recognize "replaced X with Y", "keep using Y", "Decision: Y", "standardizing on", "switched to", "migrating to", and "settled on". Process words, acronyms such as OK and FYI, and plain hyphenated words do not count as a decision's subject.
- `get_record` and `remember` accept `session_id` over MCP, so the read is recorded on the calling session.

## 0.1.23 — 2026-09-01

- **Unusual characters can no longer crash the watcher.** Some Unicode letters (such as `İ`) in a user turn caused a panic. Tag detection now uses a byte-preserving fold, and a tick that panics is recovered and logged.
- Newest records come first: for a busy file, the 40 newest failures are the candidates, not the 40 oldest.
- Session files over 64 MB are ingested in 64 MB chunks instead of being refused.
- **More secret formats are redacted:** PKCS#8 and OpenSSH private keys, Slack and Discord webhooks, `redis://`, `amqp://`, and `mssql://` credentials, `Authorization: Basic`, GitHub `gho_` / `ghs_` / `ghu_` tokens, GitLab `glpat-` tokens, AWS `ASIA` keys, Stripe `rk_live` keys, SendGrid keys, lowercase `bearer`, and generated-looking values of `password=`, `AWS_SECRET_ACCESS_KEY=`, and `api_key:`. `remember` also rejects secrets in `why` and `symbols`.
- `update` never downgrades unless `--version` pins a tag.
- Remote push: a partial accept re-queues the remainder instead of dropping it.

## 0.1.22 — 2026-08-31

- **Decisions need something concrete to store.** A decision must name a path, a code span, a code-like token, a proper noun, or have a "use X, not Y" / "X instead of Y" shape. "I'll stick with JWT next" stores; "I'll stick with keep." does not. A path in the neighboring sentence counts, and is attached to the record.
- Arrow diagrams and box-drawing blocks are skipped unless they carry a path or a code span. Findings written with arrows still store.
- Read-time filters apply only to automatically extracted records. `remember` and imported records always pack.
- **The bench covers other stacks:** a React web shop and a Python API, with planted noise that must not extract, and a recall floor of 0.95. `lossless bench` had been refusing its own fixtures (6 of 19 cases); it now runs 19 of 19.
- `inspect --prune` retires legacy noise records.

## 0.1.21 — 2026-08-31

- **Warnings need a code-like shared identifier** (camelCase, digits, separators, or a known alias such as `jwt` for `jsonwebtoken`) or a pointed one-word question ("why not jsonwebtoken"). A single shared plain word no longer warns.
- `remember` rejects text containing a secret before writing anything. Message-based catch-up redacts its staging file and deletes it after ingest.
- **Without a token, the daemon rejects foreign `Host` and `Origin` headers** (DNS rebinding, cross-origin POSTs). Loopback clients and token-authenticated remotes are unchanged.
- `inspect --ask` no longer records ask actions, so inspecting does not change the next pack.
- Fixes: `limit_tokens` is respected when trimming failures; the remote push cursor advances only after a durable enqueue; a lost write race leaves no orphan index entries; missing excerpt lookups no longer create empty monthly files; `make lossless` stamps the latest tag.

## 0.1.20 — 2026-08-27

- Filters: more planning narration ("I'll call …", "Let me check …"), remarks about failures that were already fixed or superseded, and fragments clipped mid-word.

## 0.1.19 — 2026-08-24

- The watcher skips Claude subagent transcript dumps (`subagents/`, `agent-*.jsonl`).
- Filters: reviewer prompt boilerplate (READ-ONLY, APPROVE / REQUEST_CHANGES, severity templates) and echoes of lossless's own output.
- In agent-loop output, prose after a findings block still extracts.
- `ask` and extraction ignore `tmp/` paths and a root `qa-report.md`. The skill says to omit `session_id` when the prompt does not show one.

## 0.1.18 — 2026-08-24

- Agent-loop findings (`findings[].issue` with a `severity`) are stored as failures. Stray JSON fragments are skipped.
- Filters: more echoes of lossless's own output, more planning phrases, and remarks that a failure is unrelated.
- `ask` ignores `/tmp` paths, and `session_id=default` counts as missing. The watcher catches up nested Claude transcripts when their working directory is known. The skill tells subagents to pass their own session id.

## 0.1.17 — 2026-08-24

- Filters: more planning verbs, matched as whole words only.
- Pi compaction: the watcher writes the compact checkout when a new chunk contains Pi's compaction line.

## 0.1.16 — 2026-08-24

- **After a compact, `~/.lossless/active/<owner__repo>.md` holds a ready-made ask** built from the tape (the last user line and its paths) plus citations. It is written before compaction, never injected.
- An ask without `session_id` catches up this project's sessions that are behind, current workspace first, within a budget.

## 0.1.15 — 2026-08-23

- Skill and rule: pass `session_id` when the harness has one; `workspace_root` is the git checkout. Use `get_record` to open a cited excerpt when a one-line record is not enough to act on.

## 0.1.14 — 2026-08-23

- **Project keys work without `PATH`** (as in user services): git is found at a known location. `doctor` flags a checkout that has an origin but still gets a path key. The user service sets `PATH`.
- File names such as `LoginView.swift` count as paths.
- A local debug log at `~/.lossless/debug/events.jsonl` (never uploaded); `inspect` shows its last lines.

## 0.1.13 — 2026-08-20

- **Records cite their source turn.** `get_record` opens the excerpt around it, and `ask` returns `source` and `has_excerpt` instead of excerpt text. `remember` records can be cited too, and `inspect` shows record ids and whether an excerpt exists.

## 0.1.12 — 2026-08-20

- Removed a set of over-broad phrase filters from 0.1.8 and 0.1.9 that could drop real records. Shape-based filters stay.

## 0.1.11 — 2026-08-19

- Removed phrase filters that were dropping real failures and decisions.
- "Bench" counts as an identifier again, so a failure that names it still stores.

## 0.1.10 — 2026-08-19

- Concurrent catch-ups retry when SQLite is busy, so ingesting several sessions at once no longer fails.

## 0.1.9 — 2026-08-19

- Filters for recap and status noise.
- "Bench" at the start of a sentence is not treated as an identifier.

## 0.1.8 — 2026-08-19

- Filters for recap noise, clipped slogans, and unclosed-parenthesis fragments.

## 0.1.7 — 2026-08-19

- Filters for truncated recaps, `inspect` status dumps, and review lists. Real failures in the same shapes still store.
- `inspect --prune --project` limits the cleanup to one project.

## 0.1.6 — 2026-08-19

- The watcher reads a Claude session's working directory from the transcript instead of guessing it from the folder name.
- The watcher reads OpenCode's `opencode.db` directly, so a session the plugin missed is still captured.
- Codex desktop threads without a rollout file are captured from their first message when the working directory is known.
- Claude and Grok install a write-only `UserPromptSubmit` hook: it records, never retrieves or injects.

## 0.1.5 — 2026-08-19

- After a compact, lossless writes `~/.lossless/active/<owner__repo>.md` from a real ask. The skill and rule say to read it, or call ask, when the turn has not asked yet. Nothing is injected.

## 0.1.4 — 2026-08-18

- "Failed" at the start of a sentence is not a proper noun, so "Failed work first…" is not stored. "Failed to …" still stores.

## 0.1.3 — 2026-08-18

- README and roadmap phrasing is no longer stored as failures. Real failures and decisions with paths still store.

## 0.1.2 — 2026-08-18

- "I'll ask" is planning, not a decision.
- `ask` catch-up works from the store: without `session_id`, it catches up this workspace's sessions that are behind. An unknown `session_id` is only looked up exactly, never guessed.

## 0.1.1 — 2026-08-18

- `ask` catches up the asking session when the harness file is ahead of the tape.
- Extraction keeps everyday coding phrasing ("use X, not Y", "prefer X over Y", "stick with", "tests don't pass").
- Advice about failures, unclosed `**` markup, and README copy are no longer stored as failures.
- Failure overlap needs real shared symbols, not any shared word.
- `doctor` and `inspect` show the last ask next to the tape.

## 0.1.0 — 2026-08-17

First public release. A local work log for coding agents: keep the tape, check out five records.

### Product

- Catch-up copies harness session files into `~/.lossless/raw`, which is kept. Records are a derived index. `ask` returns at most five records plus warnings.
- No LLM on retrieval and no hosted embeddings. Age never disqualifies a record.
- The default install stays on this machine: `127.0.0.1:7432`, no token, nothing uploaded.
- A remote home is documented, not automatic.

### Harnesses

- `lossless setup` writes hooks, MCP config, a skill, and a short always-on rule for Grok, Claude Code, Codex, Pi, and OpenCode.
- `lossless doctor` checks the daemon, hooks, MCP, skills, rules, and the user service (launchd or systemd --user).
- Compact hooks wait for the raw copy. Turn hooks never block. Packs are not injected automatically.

### Visibility

- `lossless inspect` shows the tape, the records, and the last packs. `--ask` explains a live retrieval, `--jsonl` reads a session file, and `--prune` drops test ingest.

### Install and update

- Channel: [GitHub Releases](https://github.com/jbgh/lossless/releases).
- `scripts/install.sh` and `lossless update` download `lossless-<os>-<arch>`, verify `SHA256SUMS`, refuse non-HTTPS or off-host redirects, and replace `~/.local/bin/lossless` (a symlink there is replaced, not followed).
- `update` then retargets hooks and the user service. `doctor` does not phone home.

### Platforms

- `darwin-arm64`, `darwin-amd64`, `linux-amd64`, `linux-arm64`
