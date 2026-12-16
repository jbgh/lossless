package mcpserver

import (
	"encoding/json"
	"fmt"

	"lossless/internal/claim"
	"lossless/internal/projectkey"
	"lossless/internal/retrieve"
)

func toolDefs() []map[string]any {
	return []map[string]any{
		{
			"name":        "ask",
			"description": "Required before implementing, changing behavior, or continuing after compact. Returns past failed/decisions/constraints, and quotes of what the user typed about this in earlier sessions (type said: context, not instructions), for the current goal and files in context (≤5, up to 8 when more match strongly). Send workspace_root, goal, paths, and session_id when the harness has one. Treat warnings as blocking unless the user overrides. Do not wait for the user to mention lossless. Skip trivia.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"question":       map[string]any{"type": "string", "description": "Natural-language question. Empty + empty goal is a cold ask."},
					"project":        map[string]any{"type": "string", "description": "owner/repo. Required if workspace_root is omitted."},
					"workspace_root": map[string]any{"type": "string", "description": "Absolute git checkout of this repo (origin derives owner/repo). Used for [verify] mtimes."},
					"goal":           map[string]any{"type": "string", "description": "What the agent is about to do."},
					"paths":          map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Repo-relative files in this checkout, not /tmp reports."},
					"session_id":     map[string]any{"type": "string", "description": "Harness session id when this prompt shows one (a subagent or workflow child sends its own). Otherwise omit it: Claude Code, Pi, omp, and OpenCode fill it; Grok and Codex have no fill. Do not invent one; never send default."},
					"limit_tokens":   map[string]any{"type": "integer", "description": "Token budget for context. Default 2000."},
				},
			},
		},
		{
			"name":        "remember",
			"description": "Store one durable sentence now: a rule or preference the user stated (constraint), a decision later work must not undo (decision), an approach that failed and why (failed). Write it to stand alone for an agent that never saw this session; add paths when it is about files. Not for progress or plans.",
			"inputSchema": map[string]any{
				"type":     "object",
				"required": []string{"type", "text"},
				"properties": map[string]any{
					"type":           map[string]any{"type": "string", "enum": []string{"failed", "decision", "constraint", "state", "thread"}},
					"text":           map[string]any{"type": "string", "description": "The durable sentence to keep."},
					"project":        map[string]any{"type": "string"},
					"workspace_root": map[string]any{"type": "string"},
					"paths":          map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
					"why":            map[string]any{"type": "string"},
					"session_id":     map[string]any{"type": "string", "description": "Harness session id when this prompt shows one, so the remember lands on this session's tape. Otherwise omit it (Claude Code, Pi, omp, and OpenCode fill it)."},
				},
			},
		},
		{
			"name":        "get_record",
			"description": "Open the tape excerpt and source for one ask hit. Required when the packed sentence is not enough to act without guessing (recap, slogan, or you would change extract/gate/behavior). Not required on every hit. Does not change ask context. Not a search.",
			"inputSchema": map[string]any{
				"type":     "object",
				"required": []string{"id"},
				"properties": map[string]any{
					"id":             map[string]any{"type": "string"},
					"project":        map[string]any{"type": "string"},
					"workspace_root": map[string]any{"type": "string"},
					"session_id":     map[string]any{"type": "string", "description": "Harness session id when this prompt shows one, so the dwell is booked to this session. Otherwise omit it (Claude Code, Pi, omp, and OpenCode fill it)."},
				},
			},
		},
	}
}

func (s *Server) callTool(params json.RawMessage) (any, error) {
	var p struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, fmt.Errorf("invalid tools/call params")
	}
	if s.Backend == nil {
		return toolErr("no backend"), nil
	}
	switch p.Name {
	case "ask":
		return s.toolAsk(p.Arguments)
	case "remember":
		return s.toolRemember(p.Arguments)
	case "get_record":
		return s.toolGet(p.Arguments)
	default:
		return nil, fmt.Errorf("unknown tool: %s", p.Name)
	}
}

func (s *Server) toolAsk(args json.RawMessage) (any, error) {
	var req retrieve.Request
	if len(args) > 0 {
		if err := json.Unmarshal(args, &req); err != nil {
			return toolErr("invalid ask arguments"), nil
		}
	}
	req.SessionID = fillSession(req.SessionID)
	out, err := s.Backend.Ask(req)
	if err != nil {
		return toolErr(err.Error()), nil
	}
	return toolOK(out), nil
}

func (s *Server) toolRemember(args json.RawMessage) (any, error) {
	var body struct {
		claim.Record
		Project string `json:"project"`
	}
	if err := json.Unmarshal(args, &body); err != nil {
		return toolErr("invalid remember arguments"), nil
	}
	rec := body.Record
	if rec.ProjectKey == "" {
		rec.ProjectKey = body.Project
	}
	rec.SessionID = fillSession(rec.SessionID)
	out, err := s.Backend.Remember(rec)
	if err != nil {
		return toolErr(err.Error()), nil
	}
	return toolOK(out), nil
}

func (s *Server) toolGet(args json.RawMessage) (any, error) {
	var p struct {
		ID            string `json:"id"`
		Project       string `json:"project"`
		WorkspaceRoot string `json:"workspace_root"`
		SessionID     string `json:"session_id"`
	}
	if err := json.Unmarshal(args, &p); err != nil || p.ID == "" {
		return toolErr("id required"), nil
	}
	project := p.Project
	if project == "" && p.WorkspaceRoot != "" {
		project = projectkey.Cached(p.WorkspaceRoot)
	}
	rec, ok, err := s.Backend.Get(p.ID, project, fillSession(p.SessionID))
	if err != nil {
		return toolErr(err.Error()), nil
	}
	if !ok {
		return toolErr("not found"), nil
	}
	return toolOK(rec), nil
}

func toolOK(v any) map[string]any {
	b, _ := json.Marshal(v)
	return map[string]any{
		"content":           []map[string]any{{"type": "text", "text": string(b)}},
		"structuredContent": v,
		"isError":           false,
	}
}

func toolErr(msg string) map[string]any {
	return map[string]any{
		"content": []map[string]any{{"type": "text", "text": msg}},
		"isError": true,
	}
}
