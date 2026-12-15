# Automatic memory

From a project directory, run:

```sh
elephant init
```

This installs the Codex and Claude Code command hooks for that directory. Use `--agent codex` or `--agent claude` to install one adapter. Use an installed binary at a stable path. Restart the agent, complete its normal project trust steps, and approve the hooks. In Codex, open `/hooks` and trust Elephant's hooks. Changing hook commands can require approval again. Elephant does not change host trust, permissions or sandbox policy.

Codex hooks include an Elephant `statusMessage` for recall, tool outcome capture and lesson review. Codex controls how these messages appear. Run `elephant init` again to update an existing installation, then review the changed hooks in `/hooks`.

After that, work normally. You do not need to ask for recall or remind the agent to record each task. No extra model key or MCP registration is required for this route. The coding agent already in use performs the lesson review.

## What happens

| Event | Action |
| --- | --- |
| Session start | Fingerprint the project and recall relevant project knowledge. |
| Task submitted | Recall against the current task within a 4,000-byte default budget. |
| Tool returns | Save an Experience with the tool name, status and explicit exit code when supplied. |
| Agent finishes | Request one review only when the task had a failed tool call or a file edit and no background task is still running. Read-only tasks are not reviewed. The agent can save any distinct lessons supported by evidence, rate applied memories and return one task-status line. |
| Next related task | Recall the saved lesson if its scope, task terms and conditions match. |

The finish hook continues the agent once to perform its review. It does not repeatedly block completion. It respects the host's `stop_hook_active` guard and also keeps a local per-session review guard. A new user task resets the guard. If a new prompt interrupts a requested review, Elephant keeps that one review so its lessons save under its own task. If the host skips the finish hook, unreviewed edits carry to the next task. Hook errors report a warning and let the agent continue.

The engine does not derive a lesson from an exit code. The agent uses evidence already in its context. A test failure may produce a Warning or Scar only when the agent can explain what failed and what the evidence supports. Project scope is the default in review instructions. Personal scope is for transferable knowledge. Team promotion still requires review.

## Recall counts and outcomes

Local storage has no fixed lesson count. The overview previews the four most recent active memories. Each recall selects visible, applicable matches and fits complete entries inside the context budget. Long evidence, conditions and alternative warnings use some of that budget. A relevant lesson may be too large even when the count limit has room.

Use `elephant init --limit 10 --budget 8000` to allow up to ten results and 8,000 bytes for this project's hooks. The default is six results in 4,000 bytes. Hook limits range from 1 to 20 and budgets from 512 to 64,000 bytes. Repeating init preserves the installed values unless you change them. For a single query, use `elephant recall --task "query pool concurrency" --limit 10 --budget 8000`. The JSON result reports the matches and how many the budget and limit excluded.

`elephant stats` keeps the original `recalls` total. Its `recall_counts` breaks down all attempts for this user across projects, including session starts, task prompts and explicit calls. Repeated requests count separately. Old receipts have unknown origin. A request returning five memories is one attempt with results and five returned memories.

The helpful fraction uses explicit outcomes on owned and visible memories, including peer reports. No outcome is inferred from a retrieval, a save or a passing test. During a requested review, append `--helped ID` or `--did-not-help ID` to the supplied task-status command for each recalled lesson you applied and evaluated. Skip uncertain or unused results. The review accepts only IDs from that prompt's recall and reuses the task ID for deduplication. Read-only tasks still skip automatic review. Use manual feedback or `feedback_memory` for separately observed outcomes.

## Check it, pause it

```sh
elephant automation                 # Config and events actually received
elephant experiences                # Latest 100 events in this project
elephant status                     # Memory inventory and recall activity
elephant palace                     # Activity → Automatic capture
elephant automation --enabled=false # Pause all Elephant hook actions
elephant automation --enabled=true  # Resume
```

These commands find the nearest `.elephant/automation.json`, including when run from a project subdirectory. They reuse its store and identity. Explicit CLI flags override those defaults. `automation` changes the installed project's configuration; it does not accept a different journal via `--store`.

A configured hook does not prove the host has loaded it. Received events establish that it ran. `review_requested` does not prove a Memory was saved. Inspect actual Memories and their sources to verify learning. A completed tool call does not prove a task succeeded, and recall does not automatically count as a Save.

## Local files and data

`init` merges these files while preserving other settings and instructions:

- `.elephant/automation.json`: absolute binary/root/store paths, identity, budget, adapters and pause state.
- `.codex/hooks.json`: Codex hooks.
- `.claude/settings.local.json`: Claude Code hooks, including tool failure events.
- `AGENTS.md` and `CLAUDE.md`: a bounded Elephant guidance block.
- `.gitignore`: local config and backup exclusions.

Existing changed files receive content-addressed backups beside them. Repeating init is idempotent. Invalid JSON or symlink config paths stop installation. `init` can add another adapter without removing installed ones. Remove Elephant's command entries from the host hook file and its marked guidance block to uninstall an adapter. Do not remove other hooks or policies.

The SQLite WAL store holds Experience metadata and compact Memories. Prompts are used for retrieval but are not stored. Hooks do not open transcript paths or retain tool arguments, tool output, the last assistant message or raw error text. Session IDs are hashed. Review guards live beside the configured store in its `.sessions` directory. This is local trusted storage, not an authenticated enterprise service. Version 0.6 migrates JSONL stores with a preserved backup; older binaries reject the SQLite format. See [Storage](storage.md).

## Conversations without a project

In a working directory for the conversation, run:

```sh
elephant init --unattached --conversation research-001
```

The hooks stay bound to that directory, but Experiences have no project and the profiler skips repository manifests. Review instructions use personal scope. Signals and task terms still support recall. Unknown required facts continue to block a conditional Memory. This does not infer or assign a project from private conversations.

## Other agents and compatibility

Automatic installation currently supports macOS/Linux Codex and Claude Code hosts that implement the documented command hooks. Windows users and other agents can use `elephant setup` for MCP config and agent guidance, or connect the CLI JSON interface. Cursor and Pi are not claimed as automatic hook integrations.

The CLI `init` command now installs automation. Scripts that used the old discovery-only command must use `elephant recall --initialize`. The MCP `init_memory` tool is unchanged. If hooks already supplied Recall, agent guidance asks the agent not to repeat its routine `init_memory` call. Manual MCP calls remain available.

Hook adapters use the same engine and store as CLI/MCP. No agent-specific retrieval rules are added. Current retrieval uses task terms, fingerprint matches and applicability gates, not embeddings. Tool metadata increases database size. Current state and indexed receipts avoid historical replay; automatic retention remains future work.

## Validation

Run `go test -race ./...` and `python3 scripts/automation_acceptance.py ./elephant`. The subprocess check executes the exact generated hook and record commands, including paths with spaces, quotes and shell metacharacters. It simulates the host agent's extraction step. See [Validation](validation.md) for native-host validation limits.

Hook contracts checked against official documentation on 2026-10-03:

- [Codex hooks](https://learn.chatgpt.com/docs/hooks)
- [Claude Code hooks](https://code.claude.com/docs/en/hooks)


## User updates

The review supplies task-specific record and `task-status` commands. Saved counts use transactional SQLite receipts, and a stale `remember` command fails with a clear message instead of recording into a new task. A stale `task-status` command prints a read-only line. Session-start hooks also check cached release availability and can show one update notice per version. See [Update notifications](updates.md) for controls, privacy and native-test instructions.
