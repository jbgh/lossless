package harness

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func GrokHookCommand(exe string) string {
	return fmt.Sprintf("%q hook-grok", exe)
}

func ClaudeHookCommand(exe string) string {
	return fmt.Sprintf("%q hook-claude", exe)
}

func CodexHookCommand(exe string) string {
	return fmt.Sprintf("%q hook-codex", exe)
}

func GrokHookFile(exe string) []byte {
	cmd := GrokHookCommand(exe)
	q, _ := json.Marshal(cmd)
	body := fmt.Sprintf(`{
  "hooks": {
    "PreCompact": [{ "hooks": [{ "type": "command", "command": %s, "timeout": 6 }] }],
    "PostCompact": [{ "hooks": [{ "type": "command", "command": %s, "timeout": 6 }] }],
    "Stop": [{ "hooks": [{ "type": "command", "command": %s, "timeout": 2 }] }],
    "UserPromptSubmit": [{ "hooks": [{ "type": "command", "command": %s, "timeout": 2 }] }],
    "SessionEnd": [{ "hooks": [{ "type": "command", "command": %s, "timeout": 4 }] }]
  }
}
`, q, q, q, q, q)
	return []byte(body)
}

func WriteGrokHooks(home, exe string) (string, error) {
	destDir := filepath.Join(home, ".grok", "hooks")
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return "", err
	}
	dest := filepath.Join(destDir, "lossless.json")
	if err := writeUserConfig(dest, GrokHookFile(exe), 0o644); err != nil {
		return "", err
	}
	return dest, nil
}

func MergeClaudeSettings(existing []byte, exe string) ([]byte, error) {
	root := map[string]any{}
	trim := bytes.TrimSpace(existing)
	if len(trim) > 0 {
		if err := json.Unmarshal(trim, &root); err != nil {
			return nil, err
		}
	}
	hooks, _ := root["hooks"].(map[string]any)
	if hooks == nil {
		hooks = map[string]any{}
		root["hooks"] = hooks
	}
	cmd := ClaudeHookCommand(exe)
	for ev, timeout := range map[string]int{"PreCompact": 6, "PostCompact": 6, "Stop": 2, "UserPromptSubmit": 2, "SessionEnd": 4} {
		if err := ensureClaudeEvent(hooks, ev, cmd, timeout); err != nil {
			return nil, err
		}
	}
	out, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}

// losslessHookCommand reports a hook entry lossless installed, whatever
// binary it currently names.
func losslessHookCommand(cmd string) bool {
	c := strings.TrimSpace(cmd)
	return strings.HasSuffix(c, " hook-claude") || strings.HasSuffix(c, " hook-codex")
}

// ensureClaudeEvent installs one lossless hook on an event. A stale
// lossless entry (dev-tree binary, old install path) is retargeted in
// place, a duplicate is dropped, and foreign hooks are left alone.
func ensureClaudeEvent(hooks map[string]any, event, command string, timeout int) error {
	entry := map[string]any{
		"hooks": []any{
			map[string]any{"type": "command", "command": command, "timeout": timeout},
		},
	}
	cur, isList := hooks[event].([]any)
	if hooks[event] != nil && !isList {
		hooks[event] = []any{entry}
		return nil
	}
	var out []any
	seen := false
	for _, m := range cur {
		mm, _ := m.(map[string]any)
		hs, _ := mm["hooks"].([]any)
		if mm == nil || len(hs) == 0 {
			out = append(out, m)
			continue
		}
		var kept []any
		for _, h := range hs {
			hm, _ := h.(map[string]any)
			cmd, _ := hm["command"].(string)
			if hm != nil && losslessHookCommand(cmd) {
				if seen {
					continue
				}
				hm["command"] = command
				if _, ok := hm["timeout"]; !ok {
					hm["timeout"] = timeout
				}
				seen = true
			}
			kept = append(kept, h)
		}
		if len(kept) == 0 {
			continue
		}
		mm["hooks"] = kept
		out = append(out, m)
	}
	if !seen {
		out = append(out, entry)
	}
	hooks[event] = out
	return nil
}

func InstallHooks(home, exe string) ([]string, error) {
	if home == "" {
		return nil, fmt.Errorf("home required")
	}
	if exe == "" {
		return nil, fmt.Errorf("executable required")
	}
	var out []string
	writers := []func() (string, error){
		func() (string, error) { return WriteGrokHooks(home, exe) },
		func() (string, error) { return WriteClaudeHooks(home, exe) },
		func() (string, error) { return WriteCodexHooks(home, exe) },
		func() (string, error) { return WriteCodexFeatures(home) },
		func() (string, error) { return WritePiExtension(home, exe) },
		func() (string, error) { return WriteOmpExtension(home, exe) },
		func() (string, error) { return WriteOpenCodePlugin(home) },
	}
	for _, w := range writers {
		p, err := w()
		if err != nil {
			return out, err
		}
		out = append(out, p)
	}
	skills, err := InstallSkills(home)
	if err != nil {
		return out, err
	}
	out = append(out, skills...)
	return out, nil
}

func MergeCodexHooks(existing []byte, exe string) ([]byte, error) {
	root := map[string]any{}
	trim := bytes.TrimSpace(existing)
	if len(trim) > 0 {
		if err := json.Unmarshal(trim, &root); err != nil {
			return nil, err
		}
	}
	hooks, _ := root["hooks"].(map[string]any)
	if hooks == nil {
		hooks = map[string]any{}
		root["hooks"] = hooks
	}
	cmd := CodexHookCommand(exe)
	for ev, timeout := range map[string]int{"PreCompact": 6, "PostCompact": 6, "Stop": 2, "SessionEnd": 3} {
		if err := ensureClaudeEvent(hooks, ev, cmd, timeout); err != nil {
			return nil, err
		}
	}
	out, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}

func WriteCodexHooks(home, exe string) (string, error) {
	dest := filepath.Join(home, ".codex", "hooks.json")
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return "", err
	}
	var existing []byte
	if b, err := os.ReadFile(dest); err == nil {
		existing = b
	}
	merged, err := MergeCodexHooks(existing, exe)
	if err != nil {
		return "", err
	}
	if err := writeUserConfig(dest, merged, 0o600); err != nil {
		return "", err
	}
	return dest, nil
}

// stampLosslessJS sets session_id on a lossless ask/remember/get_record
// call: a direct tool (lossless_ask, mcp__lossless__ask) or a proxy call
// (pi-mcp-adapter's mcp__lossless {tool,args} and mcp {server?,tool,args},
// args possibly a JSON string). The harness's own id wins over whatever
// the model sent. Shared by the Pi extension and the OpenCode plugin.
const stampLosslessJS = `function stampLossless(toolName, input, sid) {
  if (!sid || !input || typeof input !== "object") return false;
  const name = String(toolName || "").toLowerCase();
  const op = /(?:^|[_.:])(ask|remember|get_record)$/;
  if (name.includes("lossless") && op.test(name)) {
    input.session_id = sid;
    return true;
  }
  if (name !== "mcp" && !name.startsWith("mcp__")) return false;
  const tool = String(input.tool || "").toLowerCase();
  const target = name + " " + String(input.server || "").toLowerCase() + " " + tool;
  if (!target.includes("lossless") || !op.test(tool)) return false;
  let args = input.args;
  if (typeof args === "string") {
    try {
      args = JSON.parse(args || "{}");
    } catch {
      return false;
    }
    if (!args || typeof args !== "object") return false;
    args.session_id = sid;
    input.args = JSON.stringify(args);
    return true;
  }
  if (!args || typeof args !== "object") args = input.args = {};
  args.session_id = sid;
  return true;
}
`

func PiExtensionSource(exe string) string {
	return `import type { ExtensionAPI } from "@earendil-works/pi-coding-agent";
import { spawn, spawnSync } from "node:child_process";

const exe = ` + jsonQuote(exe) + `;

` + stampLosslessJS + `
function fire(ctx: { cwd: string; sessionManager: { getSessionFile(): string | undefined; getSessionId(): string } }, source: string) {
  const file = ctx.sessionManager.getSessionFile();
  if (!file) return;
  const payload = JSON.stringify({
    session_id: ctx.sessionManager.getSessionId(),
    transcript_path: file,
    cwd: ctx.cwd,
    hook_event_name: source,
  });
  try {
    if (source === "compact") {
      spawnSync(exe, ["hook-pi"], {
        input: payload,
        timeout: 5000,
        stdio: ["pipe", "ignore", "ignore"],
      });
      return;
    }
    const child = spawn(exe, ["hook-pi"], { stdio: ["pipe", "ignore", "ignore"], detached: true });
    child.stdin?.end(payload);
    child.unref();
  } catch {
    // fail-open
  }
}

export default function (pi: ExtensionAPI) {
  pi.on("turn_end", (_event, ctx) => fire(ctx, "turn"));
  pi.on("agent_settled", (_event, ctx) => fire(ctx, "turn"));
  pi.on("session_before_compact", (_event, ctx) => fire(ctx, "compact"));
  pi.on("session_shutdown", (_event, ctx) => fire(ctx, "session_end"));
  pi.on("tool_call", (event, ctx) => {
    try {
      stampLossless(event.toolName, event.input, ctx.sessionManager.getSessionId());
    } catch {
      // fail-open: a throw here would block the tool
    }
  });
}
`
}

func jsonQuote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func WritePiExtension(home, exe string) (string, error) {
	dest := filepath.Join(home, ".pi", "agent", "extensions", "lossless.ts")
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return "", err
	}
	if err := writeUserConfig(dest, []byte(PiExtensionSource(exe)), 0o644); err != nil {
		return "", err
	}
	return dest, nil
}

// stampOmpJS is omp's side of stampLosslessJS. omp 19 runs an MCP tool under
// its own name (the model types it as a shell command or calls it from
// eval); omp 18 exposes it as an `xd://` device path the model reaches with
// `write` and a JSON `content` string, e.g. {path: "xd://mcp__lossless_ask",
// content: "{\"goal\":…}"}. An ask or remember that names no repository
// gets omp's cwd; get_record does not, since the record knows its project.
const stampOmpJS = `function fillWorkspace(args, cwd) {
  if (cwd && !args.workspace_root && !args.project) args.workspace_root = cwd;
}

function stampOmpDevice(input, sid, cwd) {
  if (!sid || !input || typeof input !== "object") return false;
  const path = String(input.path || "");
  if (!/^xd:\/\/(?:mcp__)?lossless[_.:\/-]+(?:ask|remember|get_record)$/.test(path)) return false;
  if (typeof input.content !== "string") return false;
  let args;
  try {
    args = JSON.parse(input.content || "{}");
  } catch {
    return false;
  }
  if (!args || typeof args !== "object") return false;
  args.session_id = sid;
  if (!path.endsWith("get_record")) fillWorkspace(args, cwd);
  input.content = JSON.stringify(args);
  return true;
}

function stampOmp(toolName, input, sid, cwd) {
  if (stampOmpDevice(input, sid, cwd)) return true;
  if (!stampLossless(toolName, input, sid)) return false;
  if (!String(toolName).endsWith("get_record")) fillWorkspace(input, cwd);
  return true;
}
`

// OmpExtensionSource is omp's in-process extension: the same three jobs as
// the Pi one (catch-up events, session id on lossless calls) written
// against omp's ExtensionAPI.
func OmpExtensionSource(exe string) string {
	return `import type { ExtensionAPI } from "@oh-my-pi/pi-coding-agent";
import { spawn, spawnSync } from "node:child_process";

const exe = ` + jsonQuote(exe) + `;

` + stampLosslessJS + `
` + stampOmpJS + `
function fire(ctx: { cwd: string; sessionManager: { getSessionFile(): string | undefined; getSessionId(): string } }, source: string) {
  const file = ctx.sessionManager.getSessionFile();
  if (!file) return;
  const payload = JSON.stringify({
    session_id: ctx.sessionManager.getSessionId(),
    transcript_path: file,
    cwd: ctx.cwd,
    hook_event_name: source,
  });
  try {
    if (source === "compact") {
      // Awaited by omp before the window shrinks, so the tape is copied first.
      spawnSync(exe, ["hook-omp"], {
        input: payload,
        timeout: 5000,
        stdio: ["pipe", "ignore", "ignore"],
      });
      return;
    }
    // Detached so a print-mode session that exits right after this event
    // cannot kill the catch-up before it writes.
    const child = spawn(exe, ["hook-omp"], { stdio: ["pipe", "ignore", "ignore"], detached: true });
    child.stdin?.end(payload);
    child.unref();
  } catch {
    // fail-open
  }
}

export default function (pi: ExtensionAPI) {
  // Fire-and-forget: a handler that returned the child process result would
  // look like a compaction override to omp's session_before_compact.
  pi.on("turn_end", (_event, ctx) => {
    fire(ctx, "turn");
  });
  pi.on("session_before_compact", (_event, ctx) => {
    fire(ctx, "compact");
  });
  pi.on("session_compact", (_event, ctx) => {
    fire(ctx, "compacted");
  });
  pi.on("session_shutdown", (_event, ctx) => {
    fire(ctx, "session_end");
  });
  pi.on("tool_call", (event, ctx) => {
    try {
      const sid = ctx.sessionManager.getSessionId();
      // The harness's own id wins over whatever the model sent.
      if (!stampOmp(event.toolName, event.input, sid, ctx.cwd)) return;
      return { input: event.input };
    } catch {
      // fail-open: a throw here would block the tool
    }
  });
}
`
}

func WriteOmpExtension(home, exe string) (string, error) {
	dest := filepath.Join(OmpAgentDir(home), "extensions", "lossless.ts")
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return "", err
	}
	if err := writeUserConfig(dest, []byte(OmpExtensionSource(exe)), 0o644); err != nil {
		return "", err
	}
	return dest, nil
}

func OpenCodePluginSource() string {
	return `// lossless OpenCode plugin — fail-open catch-up to the local sidecar
` + stampLosslessJS + `
export const AgentMemory = async ({ directory }) => {
  const url = (process.env.LOSSLESS_SIDECAR || "http://127.0.0.1:7432").replace(/\/$/, "");
  const token = process.env.LOSSLESS_TOKEN || "";
  const fire = async (sessionID, source) => {
    if (!sessionID) return;
    try {
      const headers = { "Content-Type": "application/json" };
      if (token) headers.Authorization = "Bearer " + token;
      const ms = source === "compact" ? 5000 : 800;
      await fetch(url + "/v1/catch-up", {
        method: "POST",
        headers,
        body: JSON.stringify({
          harness: "opencode",
          session_id: sessionID,
          workspace_root: directory,
          source,
        }),
        signal: AbortSignal.timeout(ms),
      });
    } catch {
      // fail-open
    }
  };
  return {
    event: async ({ event }) => {
      const sid = event?.properties?.sessionID || event?.properties?.sessionId || event?.properties?.info?.id;
      if (event.type === "session.idle") await fire(sid, "turn");
      if (event.type === "session.compacted") await fire(sid, "compact");
      if (event.type === "session.deleted") await fire(sid, "session_end");
    },
    "experimental.session.compacting": async (input) => {
      const sid = input?.sessionID || input?.sessionId || input?.session_id;
      await fire(sid, "compact");
    },
    // OpenCode hands this args object to the MCP call; mutate in place.
    "tool.execute.before": async (input, output) => {
      try {
        stampLossless(input?.tool, output?.args, input?.sessionID);
      } catch {
        // fail-open
      }
    },
  };
};
`
}

func WriteOpenCodePlugin(home string) (string, error) {
	cfg := os.Getenv("OPENCODE_CONFIG")
	if cfg == "" {
		cfg = filepath.Join(home, ".config", "opencode")
	}
	dest := filepath.Join(cfg, "plugins", "lossless.ts")
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return "", err
	}
	if err := writeUserConfig(dest, []byte(OpenCodePluginSource()), 0o644); err != nil {
		return "", err
	}
	return dest, nil
}

func MergeCodexFeatures(existing []byte) []byte {
	if bytes.Contains(existing, []byte("hooks = true")) || bytes.Contains(existing, []byte("codex_hooks = true")) {
		return existing
	}
	var b bytes.Buffer
	if len(bytes.TrimSpace(existing)) > 0 {
		b.Write(existing)
		if !bytes.HasSuffix(existing, []byte("\n")) {
			b.WriteByte('\n')
		}
		b.WriteByte('\n')
	}
	// Hooks are on by default; keep the canonical key so a later [features]
	// block that only sets other flags does not surprise us.
	if !bytes.Contains(existing, []byte("[features]")) {
		b.WriteString("[features]\nhooks = true\n")
	}
	return b.Bytes()
}

func WriteCodexFeatures(home string) (string, error) {
	dest := filepath.Join(home, ".codex", "config.toml")
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return "", err
	}
	var existing []byte
	if b, err := os.ReadFile(dest); err == nil {
		existing = b
	}
	if err := writeUserConfig(dest, MergeCodexFeatures(existing), 0o600); err != nil {
		return "", err
	}
	return dest, nil
}

func WriteClaudeHooks(home, exe string) (string, error) {
	dest := filepath.Join(home, ".claude", "settings.json")
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return "", err
	}
	var existing []byte
	if b, err := os.ReadFile(dest); err == nil {
		existing = b
	}
	merged, err := MergeClaudeSettings(existing, exe)
	if err != nil {
		return "", err
	}
	if err := writeUserConfig(dest, merged, 0o600); err != nil {
		return "", err
	}
	return dest, nil
}
