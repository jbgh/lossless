package mcpserver

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"lossless/internal/claim"
	"lossless/internal/env"
	"lossless/internal/retrieve"
	"lossless/internal/store"
	"lossless/internal/write"
)

// Backend is the store-facing API MCP tools call. Local serve uses the
// in-process store. stdio mcp is an HTTP client of the daemon.
type Backend interface {
	Ask(req retrieve.Request) (retrieve.Response, error)
	Remember(rec claim.Record) (write.CatchUpResult, error)
	// Get opens one record and books the dwell on the caller's session.
	Get(id, project, session string) (store.RecordView, bool, error)
}

type Local struct {
	Store *store.Store
}

func (l Local) Ask(req retrieve.Request) (retrieve.Response, error) {
	return retrieve.Ask(l.Store, req)
}

func (l Local) Remember(rec claim.Record) (write.CatchUpResult, error) {
	return write.Remember(l.Store, rec)
}

func (l Local) Get(id, project, session string) (store.RecordView, bool, error) {
	rec, ok := l.Store.View(id)
	if ok {
		if project == "" {
			project = rec.ProjectKey
		}
		l.Store.RecordDwell(project, session, id)
	}
	return rec, ok, nil
}

type HTTP struct {
	BaseURL string
	Token   string
	Client  *http.Client
}

func (h HTTP) client() *http.Client {
	if h.Client != nil {
		return h.Client
	}
	return &http.Client{
		Timeout: 10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return fmt.Errorf("redirects disabled")
		},
	}
}

func (h HTTP) Ask(req retrieve.Request) (retrieve.Response, error) {
	var out retrieve.Response
	if err := h.roundTrip(http.MethodPost, "/v1/ask", req, &out); err != nil {
		return retrieve.Response{}, err
	}
	return out, nil
}

func (h HTTP) Remember(rec claim.Record) (write.CatchUpResult, error) {
	var out write.CatchUpResult
	body := map[string]any{
		"type": rec.Type, "text": rec.Text, "project": rec.ProjectKey,
		"project_key": rec.ProjectKey, "workspace_root": rec.WorkspaceRoot,
		"paths": rec.Paths, "why": rec.Why,
		// Without these two the daemon books the record to "manual"/"other",
		// so a remember from any stdio MCP client (the install shape for
		// Claude, Pi, omp, Codex, and OpenCode) lost the session the harness
		// stamped on the call.
		"session_id": rec.SessionID, "harness": rec.Harness,
	}
	if err := h.roundTrip(http.MethodPost, "/v1/remember", body, &out); err != nil {
		return write.CatchUpResult{}, err
	}
	return out, nil
}

func (h HTTP) Get(id, project, session string) (store.RecordView, bool, error) {
	var rec store.RecordView
	q := url.Values{}
	if project != "" {
		q.Set("project", project)
	}
	if session != "" {
		q.Set("session", session)
	}
	path := "/v1/records/" + url.PathEscape(id)
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	err := h.roundTrip(http.MethodGet, path, nil, &rec)
	if err != nil {
		if strings.Contains(err.Error(), "404") || strings.Contains(err.Error(), "not found") {
			return store.RecordView{}, false, nil
		}
		return store.RecordView{}, false, err
	}
	if rec.ID == "" {
		return store.RecordView{}, false, nil
	}
	return rec, true, nil
}

func (h HTTP) roundTrip(method, path string, body any, dest any) error {
	base := env.CanonicalURL(h.BaseURL)
	if base == "" {
		base = "http://127.0.0.1:7432"
	}
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, base+path, rdr)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if h.Token != "" {
		req.Header.Set("Authorization", "Bearer "+h.Token)
	}
	res, err := h.client().Do(req)
	// A timeout after the connection was made: the daemon is there.
	var ne net.Error
	var op *net.OpError
	dialing := errors.As(err, &op) && op.Op == "dial"
	if errors.As(err, &ne) && ne.Timeout() && !dialing {
		msg := fmt.Sprintf("lossless daemon at %s is running but did not answer in time", base)
		if method == http.MethodPost && path == "/v1/remember" {
			return fmt.Errorf("%s; the record may already be stored, and sending it once more is safe", msg)
		}
		return fmt.Errorf("%s; try once more", msg)
	}
	if err != nil {
		return fmt.Errorf("lossless daemon not reachable at %s (%v). Start it with: lossless serve", base, err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxRPCBytes))
	if err != nil {
		return err
	}
	if res.StatusCode >= 400 {
		var e struct {
			Error string `json:"error"`
		}
		_ = json.Unmarshal(raw, &e)
		msg := e.Error
		if msg == "" {
			msg = strings.TrimSpace(string(raw))
		}
		if msg == "" {
			msg = res.Status
		}
		return fmt.Errorf("HTTP %d: %s", res.StatusCode, msg)
	}
	if dest == nil || len(raw) == 0 {
		return nil
	}
	return json.Unmarshal(raw, dest)
}
