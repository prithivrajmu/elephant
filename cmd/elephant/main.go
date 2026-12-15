package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	memory "github.com/prithivrajmu/elephant"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run() error {
	if len(os.Args) < 2 {
		return fmt.Errorf("usage: elephant <version|doctor|selftest|setup|language|fingerprint|init|automation|experiences|task-status|update|hook|recall|dream|dream-eval|dream-commit|dream-schedule|dream-worker|remember|imprint|status|inspect|why|scars|map|stats|palace|feedback|forget|approve|mcp|export|import|backup|restore|sync|team-submit|team-pull> [flags]; see docs/quickstart.md")
	}
	command := os.Args[1]
	if command == menuBarCommand {
		return runMenuBarHost()
	}
	if command == "version" {
		fmt.Println("Elephant " + memory.Version)
		return nil
	}
	if command == "help" || command == "--help" || command == "-h" {
		fmt.Println("Elephant " + memory.Version + "\nPersistent experience for coding agents.\nCommands: sync, team-submit, team-pull, version, doctor, selftest, setup, language, fingerprint, init, automation, experiences, task-status, update, recall, dream, dream-eval, dream-commit, dream-schedule, dream-worker, remember, imprint, status, inspect, why, scars, map, stats, palace, feedback, forget, approve, mcp, export, import, backup, restore.\nLegacy aliases: profile, record, list, ui.\nStart with: elephant init --root /path/to/project\nUse elephant <command> --help for flags.")
		return nil
	}
	originalCommand := command
	aliases := map[string]string{"fingerprint": "profile", "remember": "record", "imprint": "record", "status": "list", "palace": "ui", "why": "recall"}
	if alias, ok := aliases[command]; ok {
		command = alias
	}
	f := flag.NewFlagSet(command, flag.ContinueOnError)
	agent := f.String("agent", "both", "automatic adapter: codex, claude or both")
	configPath := f.String("config", "", "automation config path (hook command)")
	enabled := f.Bool("enabled", true, "pause or resume installed automatic memory")
	taskSession := f.String("task-session", "", "hashed task session supplied by a hook")
	taskID := f.String("task-id", "", "task receipt ID supplied by a hook")
	outcomes := map[string]bool{}
	outcomeFlag := func(helped bool) func(string) error {
		return func(id string) error {
			if id == "" {
				return fmt.Errorf("memory ID required")
			}
			if prev, ok := outcomes[id]; ok && prev != helped {
				return fmt.Errorf("conflicting outcomes for one memory")
			}
			outcomes[id] = helped
			return nil
		}
	}
	f.Func("helped", "task-status: recalled memory ID applied with observed benefit (repeatable)", outcomeFlag(true))
	f.Func("did-not-help", "task-status: recalled memory ID applied without benefit (repeatable)", outcomeFlag(false))
	reviewComplete := f.Bool("review-complete", false, "acknowledge that the requested lesson review completed")
	jsonOutput := f.Bool("json", false, "structured task/update status instead of one line")
	traceRecall := f.Bool("trace", false, "include local recall phase timings for diagnostics")
	updateCheck := f.Bool("check", false, "check published releases now")
	updateDismiss := f.Bool("dismiss", false, "dismiss the current release notice")
	initialize := f.Bool("initialize", false, "include project conventions in an explicit recall")
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	db := f.String("store", memory.DefaultStorePath(home), "SQLite store path (existing JSONL is migrated with backup)")
	steTarget := f.Int("ste-target", 0, "STE writing target, 80 to 100; default 80. This is not a compliance score")
	text := f.String("text", "", "summary for local language checks")
	output := f.String("output", "", "setup directory (default: ./elephant-setup); existing files are preserved")
	wizard := f.Bool("wizard", false, "show the interactive setup steps")
	autoSetup := f.Bool("auto", false, "setup: install automatic project hooks and check local health")
	root := f.String("root", ".", "project directory")
	project := f.String("project", "", "stable project ID (default absolute root)")
	unattached := f.Bool("unattached", false, "no project: skip cwd/manifest profiling")
	conversation := f.String("conversation", "", "conversation provenance ID; required for conversation scope")
	tenant := f.String("tenant", "local", "trusted local tenant label")
	user := f.String("user", "me", "trusted local user label")
	team := f.String("team", "", "trusted local team label")
	task := f.String("task", "", "current task")
	contextFile := f.String("context-file", "", "JSON file with explicit current features (max 128 KiB)")
	budget := f.Int("budget", 4000, "hard context byte budget")
	limit := f.Int("limit", 6, "max lessons")
	reviewOrder := f.String("review-order", "", "dream/dream-schedule: id or risk (within each bounded page)")
	probeFile := f.String("probe-file", "", "dream-schedule: trusted local retrieval probes JSON; empty disables")
	after := f.String("after", "", "dream: continue after this memory ID")
	idleDelay := f.Duration("idle", 10*time.Minute, "dream-schedule: quiet period after all sessions stop")
	idleCooldown := f.Duration("cooldown", 6*time.Hour, "dream-schedule: minimum interval between attempts")
	idleTimeout := f.Duration("timeout", 2*time.Minute, "dream-schedule: maximum runner time")
	idleMaxRuns := f.Int("max-runs", 4, "dream-schedule: maximum attempts per UTC day")
	idleMaxChanges := f.Int("max-changes", 3, "dream-schedule: maximum replacements per pass")
	idleRunner := f.String("runner", "codex", "dream-schedule: codex executable")
	idleCommand := f.String("runner-command", "", "dream-schedule: JSON file containing a trusted command argument array")
	idleReset := f.Bool("reset-sessions", false, "dream-schedule: clear abandoned active-session markers")
	file := f.String("file", "-", "input/output JSON path, - for stdio")
	id := f.String("id", "", "memory ID")
	feedbackID := f.String("feedback-id", "", "stable task/run ID")
	helpful := f.Bool("helpful", true, "observed usefulness")
	port := f.Int("port", 7331, "loopback UI port")
	cloudEndpoint := f.String("cloud", "", "explicit cloud HTTPS origin")
	cloudUser := f.String("cloud-user", "", "expected authenticated cloud subject")
	cloudTenant := f.String("cloud-tenant", "", "expected cloud tenant")
	cloudTeam := f.String("cloud-team", "", "authorized cloud team")
	syncScopes := f.String("sync-scopes", "", "explicit comma-separated private scopes to synchronize")
	resolve := f.String("resolve", "", "reviewed conflict resolution: local or remote, requires --id")
	if err := f.Parse(os.Args[2:]); err != nil {
		if err == flag.ErrHelp {
			return nil
		}
		return err
	}
	if f.NArg() != 0 {
		return fmt.Errorf("unexpected positional argument %q; boolean flags use --helpful=false", f.Arg(0))
	}
	if len(outcomes) > 0 && (command != "task-status" || !*reviewComplete || *taskID == "") {
		return fmt.Errorf("observed outcomes require task-status --review-complete and --task-id")
	}
	if *autoSetup {
		if command != "setup" || *wizard || *output != "" {
			return fmt.Errorf("--auto is for setup and cannot be combined with --wizard or --output")
		}
		command = "init"
	}
	abs, err := filepath.Abs(*root)
	if err != nil {
		return err
	}
	seenFlags := map[string]bool{}
	f.Visit(func(v *flag.Flag) { seenFlags[v.Name] = true })
	if command == "hook" {
		payload, e := io.ReadAll(io.LimitReader(os.Stdin, (1<<20)+1))
		if e != nil {
			return e
		}
		out, e := memory.RunHook(*configPath, *agent, bytes.NewReader(payload))
		if e != nil {
			fmt.Fprintln(os.Stderr, "Elephant automatic memory:", e)
			out = map[string]any{"systemMessage": "Elephant automatic memory failed: " + e.Error() + ". Run elephant automation and elephant doctor."}
		}
		if e == nil {
			var h memory.HookInput
			if json.Unmarshal(payload, &h) == nil && h.Event == "SessionStart" && h.AgentID == "" {
				if c, err := memory.ReadAutomation(*configPath); err == nil && c.Enabled {
					if u, err := c.Service().Store.Updates(memory.UpdateOptions{Check: true, Notify: true}); err == nil && u.State == "available" && u.Line != "" {
						out["systemMessage"] = u.Line
					}
				}
			}
		}
		return json.NewEncoder(os.Stdout).Encode(out)
	}
	if command == "task-status" {
		r, e := memory.TaskSummaryWithOutcomes(*configPath, *taskSession, *reviewComplete, outcomes, *taskID)
		if e != nil {
			return e
		}
		if *jsonOutput {
			return json.NewEncoder(os.Stdout).Encode(r)
		}
		fmt.Println(r.Line)
		return nil
	}
	if resolved, e := filepath.EvalSymlinks(abs); e == nil {
		abs = resolved
	}
	if command == "dream-worker" {
		if *configPath == "" {
			*configPath = filepath.Join(abs, ".elephant", "automation.json")
		}
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		return memory.WatchIdleDream(ctx, *configPath)
	}
	if c, found, e := memory.ConfigForRoot(abs); e != nil {
		return e
	} else if found && (command != "init" || c.Root == abs) {
		abs = c.Root
		if !seenFlags["store"] {
			*db = c.Store
		}
		if !seenFlags["tenant"] {
			*tenant = c.Identity.Tenant
		}
		if !seenFlags["user"] {
			*user = c.Identity.User
		}
		if !seenFlags["team"] {
			*team = c.Identity.Team
		}
		if !seenFlags["project"] && !seenFlags["unattached"] {
			*project = c.Project
			*unattached = c.Unattached
		}
		if !seenFlags["conversation"] {
			*conversation = c.Conversation
		}
		if !seenFlags["budget"] {
			*budget = c.Budget
		}
		if command == "init" && !seenFlags["agent"] && len(c.Agents) == 1 {
			*agent = c.Agents[0]
		}
	}
	if *unattached && *project != "" {
		return fmt.Errorf("--unattached and --project are mutually exclusive")
	}
	if *project == "" && !*unattached {
		*project = abs
	}
	if *tenant == "" || *user == "" {
		return fmt.Errorf("tenant and user required")
	}
	svc := memory.Service{Store: memory.Store{Path: *db}, Identity: memory.Identity{Tenant: *tenant, User: *user, Team: *team}, Root: abs, Project: *project, Unattached: *unattached, Conversation: *conversation}
	storeAbs, e := filepath.Abs(svc.Store.Path)
	if e != nil {
		return e
	}
	svc.Store.Path = storeAbs
	if command == "record" && *taskSession != "" {
		c, capture, e := memory.CaptureForTask(*configPath, *taskSession, *taskID)
		if e != nil {
			return e
		}
		svc = c.Service()
		svc.Task = capture
	}
	if *steTarget != 0 {
		if _, e := svc.Store.SetLanguagePolicy(*steTarget); e != nil {
			return e
		}
	}
	printJSON := func(v any) error { enc := json.NewEncoder(os.Stdout); enc.SetIndent("", "  "); return enc.Encode(v) }
	input := func() ([]byte, error) {
		if *file == "-" {
			return io.ReadAll(io.LimitReader(os.Stdin, 1<<20))
		}
		data, e := os.ReadFile(*file)
		if len(data) > 1<<20 {
			return nil, fmt.Errorf("input too large")
		}
		return data, e
	}
	switch command {
	case "dream-schedule":
		path := *configPath
		if path == "" {
			path = filepath.Join(abs, ".elephant", "automation.json")
		}
		config, e := memory.ReadAutomation(path)
		if e != nil {
			return e
		}
		settings := memory.DefaultIdleDreamConfig()
		if config.IdleDream != nil {
			settings = *config.IdleDream
		}
		changed := false
		for _, name := range []string{"enabled", "idle", "cooldown", "timeout", "max-runs", "max-changes", "runner", "runner-command", "budget", "limit", "reset-sessions", "review-order", "probe-file"} {
			changed = changed || seenFlags[name]
		}
		if !changed {
			r, e := memory.DreamScheduleStatus(path)
			if e != nil {
				return e
			}
			return printJSON(r)
		}
		if seenFlags["review-order"] {
			settings.ReviewOrder = *reviewOrder
		}
		if seenFlags["probe-file"] {
			settings.ProbeFile = *probeFile
			if settings.ProbeFile != "" {
				settings.ProbeFile, e = filepath.Abs(settings.ProbeFile)
				if e != nil {
					return e
				}
				if _, e = memory.ReadDreamProbes(settings.ProbeFile); e != nil {
					return e
				}
			}
		}
		if seenFlags["enabled"] {
			settings.Enabled = *enabled
		}
		if seenFlags["idle"] {
			settings.IdleSeconds = int(idleDelay.Seconds())
		}
		if seenFlags["cooldown"] {
			settings.CooldownSeconds = int(idleCooldown.Seconds())
		}
		if seenFlags["timeout"] {
			settings.TimeoutSeconds = int(idleTimeout.Seconds())
		}
		if seenFlags["max-runs"] {
			settings.MaxRunsPerDay = *idleMaxRuns
		}
		if seenFlags["max-changes"] {
			settings.MaxChanges = *idleMaxChanges
		}
		if seenFlags["budget"] {
			settings.ByteBudget = *budget
		}
		if seenFlags["limit"] {
			settings.Limit = *limit
		}
		if seenFlags["runner"] {
			settings.Adapter, settings.Runner = "codex", []string{*idleRunner}
		}
		if seenFlags["runner-command"] {
			if seenFlags["runner"] {
				return fmt.Errorf("choose runner or runner-command")
			}
			b, e := os.ReadFile(*idleCommand)
			if e != nil {
				return e
			}
			if len(b) > 32768 {
				return fmt.Errorf("runner command file too large")
			}
			if e = json.Unmarshal(b, &settings.Runner); e != nil {
				return e
			}
			settings.Adapter = "command"
		}
		r, e := memory.ConfigureIdleDream(path, settings, *idleReset)
		if e != nil {
			return e
		}
		return printJSON(r)
	case "dream":
		r, e := svc.Store.Dream(svc.Identity, svc.Project, svc.Conversation, memory.DreamRequest{ByteBudget: *budget, Limit: *limit, After: *after, ReviewOrder: *reviewOrder})
		if e != nil {
			return e
		}
		return printJSON(r)
	case "dream-eval":
		b, e := input()
		if e != nil {
			return e
		}
		var q memory.DreamEvalRequest
		if e = json.Unmarshal(b, &q); e != nil {
			return e
		}
		r, e := svc.EvaluateDream(q)
		if e != nil {
			return e
		}
		return printJSON(r)
	case "dream-commit":
		b, e := input()
		if e != nil {
			return e
		}
		v, e := svc.Call("commit_dream", b)
		if e != nil {
			return e
		}
		return printJSON(v)
	case "team-pull":
		r, e := svc.Store.PullTeamCloud(svc.Identity, memory.CloudSyncOptions{Endpoint: *cloudEndpoint, Token: os.Getenv("ELEPHANT_CLOUD_TOKEN"), Remote: memory.Identity{Tenant: *cloudTenant, User: *cloudUser}}, *cloudTeam)
		if e != nil {
			return e
		}
		return printJSON(r)
	case "team-submit":
		data, e := input()
		if e != nil {
			return e
		}
		r, e := memory.TeamCloud(memory.CloudSyncOptions{Endpoint: *cloudEndpoint, Token: os.Getenv("ELEPHANT_CLOUD_TOKEN"), Remote: memory.Identity{Tenant: *cloudTenant, User: *cloudUser}}, data)
		if e != nil {
			return e
		}
		return printJSON(r)
	case "sync":
		r, e := svc.Store.SyncCloud(svc.Identity, memory.CloudSyncOptions{Endpoint: *cloudEndpoint, Token: os.Getenv("ELEPHANT_CLOUD_TOKEN"), Remote: memory.Identity{Tenant: *cloudTenant, User: *cloudUser}, Scopes: strings.Split(*syncScopes, ","), Resolve: *resolve, ID: *id})
		if e != nil {
			return e
		}
		return printJSON(r)
	case "backup":
		if *output == "" {
			return fmt.Errorf("backup requires --output /path/to/new-backup.sqlite")
		}
		if e := svc.Store.Backup(*output); e != nil {
			return e
		}
		return printJSON(map[string]string{"backup": *output})
	case "restore":
		if *file == "-" || *output == "" {
			return fmt.Errorf("restore requires --file backup.sqlite --output NEW-store.sqlite")
		}
		if e := memory.RestoreStore(*file, *output); e != nil {
			return e
		}
		return printJSON(map[string]string{"restored_store": *output, "next_step": "Use --store with this new path; existing store was preserved."})
	case "update":
		var change *bool
		if seenFlags["enabled"] {
			change = enabled
		}
		// An interactive update request must not report a stale cached result.
		// Keep status reads and preference changes offline unless --check is set.
		check := *updateCheck || (!seenFlags["check"] && !*jsonOutput && !*updateDismiss && change == nil)
		r, e := svc.Store.Updates(memory.UpdateOptions{Check: check, Force: check, Notify: true, Dismiss: *updateDismiss, Enabled: change})
		if e != nil {
			return e
		}
		if *jsonOutput {
			return printJSON(r)
		}
		if check && r.State == "available" && r.Latest != nil {
			fmt.Printf("Elephant update: %s available — %s. Upgrade: %s\n", r.Latest.Version, r.Latest.Summary, r.Latest.URL)
		} else if r.Line != "" {
			fmt.Println(r.Line)
		} else {
			fmt.Printf("Elephant: %s\n", r.Message)
		}
		return nil
	case "init":
		binary, e := os.Executable()
		if e != nil {
			return e
		}
		hookLimit := 0
		if seenFlags["limit"] {
			if *limit < 1 || *limit > 20 {
				return fmt.Errorf("automatic recall limit must be 1..20")
			}
			hookLimit = *limit
		}
		r, e := memory.InitAutomationWithLimit(svc, binary, *agent, *budget, hookLimit)
		if e != nil {
			return e
		}
		d, e := memory.Doctor(svc)
		r.Checks = d.Checks
		if err := printJSON(r); err != nil {
			return err
		}
		return e
	case "automation":
		var change *bool
		if seenFlags["enabled"] {
			change = enabled
		}
		r, e := memory.Automation(abs, change)
		if e != nil {
			return e
		}
		return printJSON(r)
	case "experiences":
		p, e := svc.Profile()
		if e != nil {
			return e
		}
		d, e := svc.Store.Dashboard(svc.Identity, p)
		if e != nil {
			return e
		}
		return printJSON(map[string]any{"total": d.ExperienceCount, "recent": d.Experiences})
	case "language":
		policy, e := svc.Store.LanguagePolicy()
		if e != nil {
			return e
		}
		if *text != "" {
			r := memory.CheckLanguage(policy, *text)
			if err := printJSON(r); err != nil {
				return err
			}
			if !r.Accepted {
				return fmt.Errorf("summary fails local STE checks")
			}
			return nil
		}
		return printJSON(policy)
	case "inspect", "scars", "map", "stats":
		p, e := svc.Profile()
		if e != nil {
			return e
		}
		d, e := svc.Store.Dashboard(svc.Identity, p)
		if e != nil {
			return e
		}
		switch command {
		case "map":
			return printJSON(memory.BuildMemoryMap(d.Memories))
		case "stats":
			return printJSON(map[string]any{"memories": activeMemories(d.Memories), "recalls": len(d.Usage), "recall_counts": d.Recalls, "helpful": d.Helpful, "unhelpful": d.Unhelpful, "estimated_tokens_avoided": d.EstimatedTokensAvoided, "recall_tokens_injected_estimate": d.InjectedTokens, "baseline": "all eligible memory summaries; not historical conversations. estimated_tokens_avoided compares recall against loading all of them. It is not a saving against using no memory."})
		case "scars":
			scars := []memory.Memory{}
			for _, m := range d.Memories {
				if !m.Retired && memory.MemoryClass(m) == "scar" {
					scars = append(scars, m)
				}
			}
			return printJSON(scars)
		case "inspect":
			if *id == "" {
				return fmt.Errorf("inspect requires --id")
			}
			for _, m := range d.Memories {
				if m.ID == *id {
					return printJSON(m)
				}
			}
			return fmt.Errorf("memory not found or not visible")
		}
		return nil
	case "doctor":
		d, e := memory.Doctor(svc)
		if err := printJSON(d); err != nil {
			return err
		}
		return e
	case "selftest":
		d, e := memory.SelfTest()
		if err := printJSON(d); err != nil {
			return err
		}
		return e
	case "setup":
		binary, e := os.Executable()
		if e != nil {
			return e
		}
		if *wizard {
			return memory.SetupWizard(svc, binary, *output, os.Stdin, os.Stdout)
		}
		config, e := memory.SetupConfig(svc, binary)
		if e != nil {
			return e
		}
		if *output == "" {
			*output = "elephant-setup"
		}
		dir, e := filepath.Abs(*output)
		if e != nil {
			return e
		}
		if e = memory.WriteSetup(dir, config); e != nil {
			return e
		}
		return printJSON(map[string]any{"ok": true, "output": dir, "config": config})
	case "profile":
		p, e := svc.Profile()
		if e != nil {
			return e
		}
		return printJSON(p)
	case "recall":
		if originalCommand == "why" && *task == "" {
			return fmt.Errorf("why requires --task; it explains Recall for the current task")
		}
		profileStart := time.Now()
		p, e := svc.Profile()
		profileElapsed := time.Since(profileStart)
		if e != nil {
			return e
		}
		if *contextFile != "" {
			data, e := os.ReadFile(*contextFile)
			if e != nil {
				return e
			}
			if len(data) > 128<<10 {
				return fmt.Errorf("context file too large")
			}
			var context struct {
				Features map[string][]string `json:"features"`
			}
			if e = json.Unmarshal(data, &context); e != nil {
				return e
			}
			if e = memory.ValidateLabels(context.Features); e != nil {
				return e
			}
			for k, v := range context.Features {
				p.Features[k] = v
			}
		}
		request := memory.Request{Profile: p, Task: *task, ByteBudget: *budget, Limit: *limit, Initialize: *initialize}
		if *traceRecall {
			r, trace, e := svc.RecallWithTrace(request, profileElapsed)
			if e != nil {
				return e
			}
			return printJSON(map[string]any{"result": r, "trace": trace})
		}
		r, _, e := svc.RecallWithTrace(request, profileElapsed)
		if e != nil {
			return e
		}
		if originalCommand == "why" && *id != "" {
			for _, h := range r.Hits {
				if h.ID == *id {
					return printJSON(h)
				}
			}
			return printJSON(map[string]any{"id": *id, "selected": false, "reason": "Memory was not selected for this task, context, scope and budget.", "recall": r})
		}
		return printJSON(r)
	case "record":
		b, e := input()
		if e == nil {
			var v any
			if v, e = svc.Call("record_memory", b); e == nil {
				return printJSON(v)
			}
		}
		if svc.Task != nil {
			_ = svc.Store.ObserveCaptureFailure(svc.Identity, svc.Project, svc.Task, e)
		}
		return e
	case "feedback":
		return svc.Store.Feedback(svc.Identity, *project, *id, *feedbackID, *helpful, *conversation)
	case "forget":
		return svc.Store.Retire(svc.Identity, *id)
	case "approve":
		return svc.Store.Approve(svc.Identity, *id)
	case "list":
		p, e := svc.Profile()
		if e != nil {
			return e
		}
		d, e := svc.Store.Dashboard(svc.Identity, p)
		if e != nil {
			return e
		}
		return printJSON(d)
	case "mcp":
		return serveWithMenuBar(svc, "mcp", func(observed memory.Service) error { return memory.ServeMCP(observed, os.Stdin, os.Stdout) })
	case "ui":
		return serveWithMenuBar(svc, "palace", func(observed memory.Service) error { return memory.ServeDashboard(observed, *port) })
	case "export":
		data, e := memory.ExportTeam(svc)
		if e != nil {
			return e
		}
		b, e := json.MarshalIndent(data, "", "  ")
		if e != nil {
			return e
		}
		if *file == "-" {
			_, e = os.Stdout.Write(append(b, '\n'))
			return e
		}
		return os.WriteFile(*file, append(b, '\n'), 0600)
	case "import":
		b, e := input()
		if e != nil {
			return e
		}
		var bundle []memory.Memory
		if e = json.Unmarshal(b, &bundle); e != nil {
			return e
		}
		ids, e := memory.ImportTeam(svc, bundle)
		if e != nil {
			return e
		}
		return printJSON(ids)
	}
	return fmt.Errorf("unknown command %q", command)
}

// activeMemories counts memories that recall can still use; retired ones stay in the history.
func activeMemories(all []memory.Memory) int {
	n := 0
	for _, m := range all {
		if !m.Retired {
			n++
		}
	}
	return n
}
