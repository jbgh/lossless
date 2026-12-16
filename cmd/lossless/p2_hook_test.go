package main

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"lossless/internal/harness"
	"lossless/internal/store"
)

// A Grok session fires the Claude-scope hooks with transcript_path set
// to its updates.jsonl. hook-claude must store the Grok tape, not an
// event stream under harness=claude.
func TestRunHookClaudeRoutesGrokPayload(t *testing.T) {
	old := os.Stdin
	t.Cleanup(func() { os.Stdin = old })
	t.Setenv("LOSSLESS_SIDECAR", "off")
	home := t.TempDir()
	t.Setenv("LOSSLESS_HOME", home)
	root := t.TempDir()
	t.Setenv("GROK_HOME", filepath.Join(root, ".grok"))
	ws := t.TempDir()
	sid := "01a0557f-15b5-70a0-971c-efb01960423d"
	dir := filepath.Join(root, ".grok", "sessions", harness.EncodeCWD(ws), sid)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	hist := filepath.Join(dir, "chat_history.jsonl")
	upd := filepath.Join(dir, "updates.jsonl")
	if err := os.WriteFile(hist, []byte(`{"role":"assistant","content":"We decided to use jose, not jsonwebtoken, for Edge."}`+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(upd, []byte(`{"timestamp":1,"method":"session/update"}`+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.WriteString(w, `{"session_id":"`+sid+`","transcript_path":"`+upd+`","cwd":"`+ws+`","hook_event_name":"Stop"}`)
	_ = w.Close()
	os.Stdin = r
	if runHookClaude() != 0 {
		t.Fatal("hook must fail open")
	}
	st, err := store.Open(home)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	sess, _ := st.ListSessions()
	if len(sess) != 1 || sess[0].Harness != "grok" || sess[0].JSONL != hist {
		t.Fatalf("sessions %+v", sess)
	}
}

// omp loads the lossless extension in its subagents too, so hook-omp is
// fired for their transcripts. Those open with the parent agent's brief in
// the user's slot; storing it would file an agent's words as the user's.
func TestRunHookOmpSkipsSubagentTranscript(t *testing.T) {
	old := os.Stdin
	t.Cleanup(func() { os.Stdin = old })
	t.Setenv("LOSSLESS_SIDECAR", "off")
	home := t.TempDir()
	t.Setenv("LOSSLESS_HOME", home)
	ws := t.TempDir()
	dir := t.TempDir()
	stem := "2026-12-16T03-14-22-782Z_01a27cd8-09be-73fa-9121-38dd44da2226"
	header := `{"type":"title","v":1,"title":""}` + "\n" + `{"type":"session","version":3,"id":"x","cwd":"` + ws + `"}` + "\n"
	user := `{"type":"message","id":"c","message":{"role":"user","content":[{"type":"text","text":"You must never edit README.md."}]}}` + "\n"
	main := filepath.Join(dir, stem+".jsonl")
	custom := filepath.Join(dir, "work.jsonl")
	sub := filepath.Join(dir, stem, "Explore.jsonl")
	if err := os.MkdirAll(filepath.Dir(sub), 0o755); err != nil {
		t.Fatal(err)
	}
	for path, body := range map[string]string{
		main:   header + user,
		custom: header + user,
		sub:    header + `{"type":"session_init","id":"b","task":"brief"}` + "\n" + user,
	} {
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for path, sid := range map[string]string{
		main:   "01a27cd8-09be-73fa-9121-38dd44da2226",
		custom: "01a27cd8-0000-73fa-9121-38dd44da2226",
		sub:    "01a27cd8-29bd-769c-bb68-dda5ea40c337",
	} {
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.WriteString(w, `{"session_id":"`+sid+`","transcript_path":"`+path+`","cwd":"`+ws+`","hook_event_name":"turn"}`)
		_ = w.Close()
		os.Stdin = r
		if runHookOmp() != 0 {
			t.Fatal("hook must fail open")
		}
	}
	st, err := store.Open(home)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	sess, _ := st.ListSessions()
	got := map[string]bool{}
	for _, s := range sess {
		got[s.JSONL] = true
	}
	if len(got) != 2 || !got[main] || !got[custom] {
		t.Fatalf("want the two main tapes only, got %+v", sess)
	}
}
