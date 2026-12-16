package write

import (
	"encoding/json"
	"fmt"
	"strings"
	"syscall"
	"time"

	"lossless/internal/claim"
	"lossless/internal/projectkey"
	"lossless/internal/redact"
	"lossless/internal/store"
)

// RememberRefused reports whether Remember would refuse rec as carrying a
// secret. It is the one probe: a caller that must check before changing
// anything else (supersede, before retiring a record) asks the same
// question Remember will.
func RememberRefused(rec claim.Record) bool {
	probe := strings.Join(append([]string{rec.Text, rec.Why}, rec.Symbols...), "\n")
	return redact.ShouldDropClaim(probe, redact.FilterPaths(rec.Paths))
}

// rememberType maps what a caller sent to a kind the store knows. MCP
// clients do not enforce the schema's enum. "said" is not accepted: it
// means the user's own words, and only catch-up, reading a tape, knows those.
func rememberType(sent string) (string, error) {
	switch t := strings.ToLower(strings.TrimSpace(sent)); t {
	case "failed", "decision", "constraint", "state", "thread":
		return t, nil
	case "rule", "preference":
		return "constraint", nil
	}
	return "", fmt.Errorf("unknown type %q: use constraint (a rule or preference), decision, failed (an approach that failed and why), state, or thread", sent)
}

func Remember(st *store.Store, rec claim.Record) (CatchUpResult, error) {
	var out CatchUpResult
	if rec.Text == "" || rec.Type == "" {
		return out, fmt.Errorf("type and text required")
	}
	typ, err := rememberType(rec.Type)
	if err != nil {
		return out, err
	}
	rec.Type = typ
	// A harness-stamped session id locates the session the watcher already
	// indexed (harness, workspace, project), so a remember the model sent
	// without a workspace_root still books to the right project and keeps
	// its harness instead of falling back to "other". Caller-sent fields
	// win: project and workspace are filled together, and only when the
	// caller sent neither, so they never come from two different repos. A
	// field the session's rows disagree on is not filled.
	rec.SessionID = claim.CleanSessionID(rec.SessionID)
	if sess, ok := st.SessionIdentity(rec.SessionID); ok {
		if rec.Harness == "" {
			rec.Harness = sess.Harness
		}
		if rec.ProjectKey == "" && rec.WorkspaceRoot == "" {
			rec.ProjectKey = sess.Project
			rec.WorkspaceRoot = sess.Workspace
		}
	}
	if rec.ProjectKey == "" && rec.WorkspaceRoot != "" {
		rec.ProjectKey = projectkey.Cached(rec.WorkspaceRoot)
	}
	if rec.ProjectKey == "" {
		return out, fmt.Errorf("project or workspace_root required")
	}
	rec.ProjectKey = projectkey.Normalize(rec.ProjectKey)
	rec.Paths = redact.FilterPaths(rec.Paths)
	// Every other ingest door redacts. Reject before any write so the
	// secret reaches neither the manual tape nor the claim store.
	if RememberRefused(rec) {
		return out, fmt.Errorf("text looks like it contains a secret; redact it and retry")
	}
	if rec.Harness == "" {
		rec.Harness = "other"
	}
	if rec.Source == "" {
		rec.Source = "remember"
	}
	if rec.SessionID == "" {
		rec.SessionID = "manual"
	}
	if rec.ClaimHash == "" {
		rec.ClaimHash = claim.Hash(rec.ProjectKey, rec.Type, rec.Text)
	}
	if rec.ID == "" {
		rec.ID = claim.NewID()
	}

	line, _ := json.Marshal(map[string]any{
		"type": "remember", "role": "user", "text": rec.Text, "claim_type": rec.Type,
	})
	// The part's exclusive lock is what append.go holds for one write and
	// what backup's copyLive waits on (LOCK_SH), so a backup never copies a
	// half-written remember line. openLiveLocked also re-checks that the
	// raw sweep did not seal last month's file between the open and the
	// lock (a remember that straddles the month boundary).
	f, err := openLiveLocked(func() string { return st.ManualRawPath(time.Now()) }, false)
	if err != nil {
		return out, err
	}
	rawPath := f.Name()
	base := fileByteSize(f)
	_, _ = f.Write(append(line, '\n'))
	_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
	_ = f.Close()
	out.RawPath = rawPath
	msg := Message{Role: "user", Text: rec.Text, Offset: base}
	ref := messageSpan(msg)
	ref.SessionID = rec.SessionID
	rec.TranscriptRef = &ref
	if xs := ChunkExcerpts(rec.SessionID, rec.ProjectKey, []Message{msg}); len(xs) > 0 {
		if err := st.WriteExcerpts(time.Now().UTC().Format("2006-01"), xs); err != nil {
			return out, err
		}
	}

	sup, err := st.WriteClaim(rec)
	if err != nil {
		return out, err
	}
	out.IDs = []string{rec.ID}
	out.Extracted = 1
	if sup != "" {
		out.Superseded = []string{sup}
	}
	_ = st.AppendActions([]store.Action{{
		ProjectKey: rec.ProjectKey,
		SessionID:  rec.SessionID,
		Kind:       store.ActionRemember,
		ClaimID:    rec.ID,
		Paths:      rec.Paths,
		Tokens:     claim.Tokens(rec.Text),
		At:         time.Now().UTC().Format(time.RFC3339),
	}})
	return out, nil
}
