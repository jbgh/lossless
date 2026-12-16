package inspect

import (
	"path/filepath"

	"lossless/internal/claim"
	"lossless/internal/harness"
	"lossless/internal/projectkey"
	"lossless/internal/retrieve"
	"lossless/internal/store"
	"lossless/internal/write"
)

type PruneResult struct {
	DroppedProjects         []string `json:"dropped_projects,omitempty"`
	DroppedSessions         int      `json:"dropped_sessions"`
	DroppedRecords          int      `json:"dropped_records"`
	SupersededNoise         int      `json:"superseded_noise"`
	SupersededStatusReports int      `json:"superseded_status_reports"`
	// StaleConstraints are decayed but still active: listed, not retired.
	// Each one is a prompt to run `lossless supersede <id> [reason]`.
	StaleConstraints []retrieve.StaleCandidate `json:"stale_constraints,omitempty"`
}

func testSession(s store.Session) bool {
	return claim.FixtureSession(s.SessionID) || write.GoTestPath(s.Workspace) || write.GoTestPath(s.JSONL)
}

func Prune(st *store.Store, project string) (PruneResult, error) {
	var out PruneResult
	key := projectkey.Normalize(project)
	sess, err := st.ListSessions()
	if err != nil {
		return out, err
	}
	by := map[string][]store.Session{}
	for _, s := range sess {
		if key != "" && s.Project != key {
			continue
		}
		by[s.Project] = append(by[s.Project], s)
	}
	for proj, list := range by {
		var test, live []store.Session
		for _, s := range list {
			if testSession(s) {
				test = append(test, s)
			} else {
				live = append(live, s)
			}
		}
		if len(test) == 0 {
			continue
		}
		if err := dropSessions(st, test, &out); err != nil {
			return out, err
		}
		if len(live) == 0 && proj != "" {
			if err := dropOrphanProject(st, proj, &out); err != nil {
				return out, err
			}
		}
	}
	if err := dropEventStreamSessions(st, key, sess, &out); err != nil {
		return out, err
	}
	if err := retireOmpSubagentSessions(st, key, sess, &out); err != nil {
		return out, err
	}
	if err := dropFixtureClaims(st, key, &out); err != nil {
		return out, err
	}
	if err := supersedeNoise(st, key, &out); err != nil {
		return out, err
	}
	if err := supersedeStatusReports(st, key, &out); err != nil {
		return out, err
	}
	// Listing only: a stale constraint is retired by an explicit
	// `lossless supersede`, never by the sweep.
	if stale, err := staleConstraints(st, key); err != nil {
		return out, err
	} else {
		out.StaleConstraints = stale
	}
	return out, nil
}

func activeFor(st *store.Store, project string) ([]claim.Record, error) {
	if project == "" {
		return st.ListAllActive()
	}
	return st.ListActive(project)
}

func dropSessions(st *store.Store, sess []store.Session, out *PruneResult) error {
	seen := map[string]bool{}
	for _, s := range sess {
		if seen[s.JSONL] {
			continue
		}
		seen[s.JSONL] = true
		recs, err := st.ListActive(s.Project)
		if err != nil {
			return err
		}
		for _, r := range recs {
			if r.SessionID != s.SessionID {
				continue
			}
			if err := st.DeleteRecord(r.ID); err != nil {
				return err
			}
			out.DroppedRecords++
		}
		if err := st.DeleteSession(s.JSONL); err != nil {
			return err
		}
		out.DroppedSessions++
	}
	return nil
}

func dropOrphanProject(st *store.Store, key string, out *PruneResult) error {
	left, err := st.ListActive(key)
	if err != nil {
		return err
	}
	for _, r := range left {
		if err := st.DeleteRecord(r.ID); err != nil {
			return err
		}
		out.DroppedRecords++
	}
	if err := st.DeleteActions(key); err != nil {
		return err
	}
	if err := st.RemoveProjectRaw(key); err != nil {
		return err
	}
	out.DroppedProjects = append(out.DroppedProjects, key)
	return nil
}

func dropFixtureClaims(st *store.Store, project string, out *PruneResult) error {
	recs, err := activeFor(st, project)
	if err != nil {
		return err
	}
	for _, r := range recs {
		if !claim.FixtureSession(r.SessionID) {
			continue
		}
		if err := st.DeleteRecord(r.ID); err != nil {
			return err
		}
		out.DroppedRecords++
	}
	return nil
}

func supersedeNoise(st *store.Store, project string, out *PruneResult) error {
	recs, err := activeFor(st, project)
	if err != nil {
		return err
	}
	for _, r := range recs {
		if !retrieve.ExtractNoise(r) {
			continue
		}
		if err := st.Supersede(r.ID); err != nil {
			return err
		}
		out.SupersededNoise++
	}
	return nil
}

// dropEventStreamSessions removes sessions stored on Grok's updates.jsonl
// (Grok 1.0.13 fed it to Claude-scope hooks) with the claims that harness
// extracted from it. The Grok chat_history session for the same id stays.
func dropEventStreamSessions(st *store.Store, key string, sess []store.Session, out *PruneResult) error {
	for _, s := range sess {
		if key != "" && s.Project != key {
			continue
		}
		if filepath.Base(s.JSONL) != "updates.jsonl" {
			continue
		}
		recs, err := st.ListActive(s.Project)
		if err != nil {
			return err
		}
		for _, r := range recs {
			if r.SessionID != s.SessionID || r.Harness != s.Harness {
				continue
			}
			if err := st.DeleteRecord(r.ID); err != nil {
				return err
			}
			out.DroppedRecords++
		}
		if err := st.DeleteSession(s.JSONL); err != nil {
			return err
		}
		out.DroppedSessions++
	}
	return nil
}

// retireOmpSubagentSessions retires the claims read from omp subagent
// transcripts, which versions before 0.1.49 stored as sessions, and drops
// the session rows (backfill reads only tapes of sessions on record). A
// record the subagent wrote with remember is its own and stays.
func retireOmpSubagentSessions(st *store.Store, key string, sess []store.Session, out *PruneResult) error {
	var subs []store.Session
	ids := map[string]bool{}
	for _, s := range sess {
		if (key != "" && s.Project != key) || s.Harness != "omp" || !harness.OmpArtifactPath(s.JSONL) {
			continue
		}
		subs = append(subs, s)
		ids[s.SessionID] = true
	}
	if len(subs) == 0 {
		return nil
	}
	recs, err := activeFor(st, key)
	if err != nil {
		return err
	}
	for _, r := range recs {
		if !ids[r.SessionID] || r.Harness != "omp" || r.Source == "remember" {
			continue
		}
		if err := st.Supersede(r.ID); err != nil {
			return err
		}
		out.SupersededNoise++
	}
	for _, s := range subs {
		if err := st.DeleteSession(s.JSONL); err != nil {
			return err
		}
		out.DroppedSessions++
	}
	return nil
}
