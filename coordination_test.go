package cairnline_test

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	c "github.com/hecatehq/cairnline"
)

type rpcResult struct {
	Result struct {
		IsError    bool            `json:"isError"`
		Structured json.RawMessage `json:"structuredContent"`
	} `json:"result"`
	Error json.RawMessage `json:"error"`
}

func callTool(ctx context.Context, s *c.MCPServer, name string, args map[string]any) []byte {
	raw, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": name, "arguments": args}})
	out, _ := s.HandleMessage(ctx, raw)
	return out
}
func checkTool(t *testing.T, raw []byte, success bool) json.RawMessage {
	t.Helper()
	var reply rpcResult
	if json.Unmarshal(raw, &reply) != nil || success != (reply.Error == nil && !reply.Result.IsError) || success && len(reply.Result.Structured) == 0 {
		t.Fatalf("expected success %t, got %s", success, raw)
	}
	return reply.Result.Structured
}
func TestScopedCoordination(t *testing.T) {
	for _, backend := range []string{"memory", "sqlite"} {
		t.Run(backend, func(t *testing.T) {
			ctx := t.Context()
			s := c.NewMemoryService()
			if backend == "sqlite" {
				service, store, err := c.NewSQLiteService(ctx, filepath.Join(t.TempDir(), "queue.db"))
				if err != nil {
					t.Fatal(err)
				}
				defer store.Close()
				s = service
			}
			must := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			_, err := s.CreateProject(ctx, c.Project{ID: "p", Name: "Project"})
			must(err)
			_, err = s.CreateRole(ctx, c.Role{ID: "r", ProjectID: "p", Name: "Worker"})
			must(err)
			work, err := s.CreateWorkItem(ctx, c.WorkItem{ID: "w", ProjectID: "p", Title: "Check"})
			must(err)
			_, err = s.CreateAssignment(ctx, c.Assignment{ID: "a", ProjectID: "p", RoleID: "r", WorkItemID: "w", ExecutionMode: c.ExecutionMCPPull})
			must(err)
			worker := func(id string) *c.MCPServer {
				v, e := c.NewScopedMCPServer(s, "test", "worker", "p", id)
				must(e)
				return v
			}
			alice, bob := worker("alice"), worker("bob")
			for _, profile := range []string{"worker", "observer", "reviewer"} {
				id := ""
				if profile == "worker" {
					id = "alice"
				}
				srv, e := c.NewScopedMCPServer(s, "test", profile, "p", id)
				must(e)
				list, _ := srv.HandleMessage(ctx, []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
				if strings.Contains(string(list), "projects.delete") || strings.Contains(string(list), "assignments.recover_claim") || strings.Contains(string(list), "reviews.record") != (profile == "reviewer") {
					t.Fatal("unexpected catalog for", profile)
				}
				checkTool(t, callTool(ctx, srv, "projects.delete", map[string]any{"project_id": "p"}), false)
				read, _ := srv.HandleMessage(ctx, []byte(`{"jsonrpc":"2.0","id":1,"method":"resources/read","params":{"uri":"cairnline://projects/p"}}`))
				if !strings.Contains(string(read), `"error"`) {
					t.Fatalf("unexpected resource access %s", read)
				}
				if profile != "worker" {
					checkTool(t, callTool(ctx, srv, "work_items.list", map[string]any{}), true)
					checkTool(t, callTool(ctx, srv, "work_items.list", map[string]any{"project_id": "other"}), false)
					checkTool(t, callTool(ctx, srv, "assignments.claim_next", map[string]any{}), false)
				}
			}
			for _, key := range []string{"project_id", "PROJECT_ID", "claimed_by", "execution_modes", "status"} {
				checkTool(t, callTool(ctx, alice, "assignments.next", map[string]any{key: "other"}), false)
			}
			done := work
			done.Status = c.WorkStatusDone
			if _, e := s.UpdateWorkItem(ctx, done); !errors.Is(e, c.ErrConflict) {
				t.Fatalf("closed queued work: %v", e)
			}
			replies := make(chan []byte, 2)
			for _, server := range []*c.MCPServer{alice, bob} {
				go func() { replies <- callTool(ctx, server, "assignments.claim_next", map[string]any{}) }()
			}
			var claims []c.Assignment
			for range 2 {
				var result struct{ Items []c.Assignment }
				must(json.Unmarshal(checkTool(t, <-replies, true), &result))
				if result.Items == nil {
					t.Fatal("null queue")
				}
				claims = append(claims, result.Items...)
			}
			if len(claims) != 1 || claims[0].Claim == nil {
				t.Fatalf("expected one winner: %+v", claims)
			}
			a := claims[0]
			if err := s.DeleteAssignment(ctx, "p", a.ID); !errors.Is(err, c.ErrConflict) {
				t.Fatalf("deleted active reservation: %v", err)
			}
			winner, other := alice, bob
			if a.ClaimedBy == "bob" {
				winner, other = bob, alice
			}
			args := map[string]any{"assignment_id": "a", "claim_id": a.Claim.ID}
			checkTool(t, callTool(ctx, other, "assignments.context", args), false)
			checkTool(t, callTool(ctx, winner, "assignments.context", args), true)
			checkTool(t, callTool(ctx, winner, "assignments.renew_claim", args), true)
			checkTool(t, callTool(ctx, winner, "assignments.release", args), true)
			var current c.Assignment
			must(json.Unmarshal(checkTool(t, callTool(ctx, other, "assignments.claim", map[string]any{"assignment_id": "a"}), true), &current))
			args["status"] = "running"
			checkTool(t, callTool(ctx, winner, "assignments.update_status", args), false)
			args["claim_id"] = current.Claim.ID
			checkTool(t, callTool(ctx, other, "assignments.update_status", args), true)
			if _, e := s.UpdateWorkItem(ctx, done); !errors.Is(e, c.ErrConflict) {
				t.Fatalf("closed running work: %v", e)
			}
			args["status"] = "failed"
			var failed c.Assignment
			must(json.Unmarshal(checkTool(t, callTool(ctx, other, "assignments.complete", args), true), &failed))
			if _, e := s.ReplaceAssignment(ctx, "p", "a", "retry", failed.UpdatedAt.Add(time.Second)); !errors.Is(e, c.ErrConflict) {
				t.Fatal(e)
			}
			next, e := s.ReplaceAssignment(ctx, "p", "a", "retry", failed.UpdatedAt)
			must(e)
			replay, e := s.ReplaceAssignment(ctx, "p", "a", "retry", failed.UpdatedAt)
			must(e)
			if next.ID != replay.ID || next.ReplacesAssignmentID != "a" || next.Claim != nil || next.Status != c.AssignmentQueued {
				t.Fatal(next, replay)
			}
			if _, e = s.ReplaceAssignment(ctx, "p", "a", "different", failed.UpdatedAt); !errors.Is(e, c.ErrConflict) {
				t.Fatal(e)
			}
			if e = s.DeleteAssignment(ctx, "p", "a"); !errors.Is(e, c.ErrConflict) {
				t.Fatal(e)
			}
			assigned, e := s.ClaimPullAssignment(ctx, next, "alice")
			must(e)
			args = map[string]any{"assignment_id": next.ID, "claim_id": assigned.Claim.ID, "status": "running"}
			checkTool(t, callTool(ctx, alice, "assignments.update_status", args), true)
			report := map[string]any{"assignment_id": next.ID, "work_item_id": "w", "title": "Check", "body": "Passed", "claim_id": current.Claim.ID}
			checkTool(t, callTool(ctx, alice, "evidence.record", report), false)
			report["claim_id"] = assigned.Claim.ID
			report["trust_label"] = "operator_provided"
			checkTool(t, callTool(ctx, alice, "evidence.record", report), false)
			delete(report, "trust_label")
			var evidence c.Evidence
			must(json.Unmarshal(checkTool(t, callTool(ctx, alice, "evidence.record", report), true), &evidence))
			if evidence.TrustLabel != "agent_reported" || evidence.AssignmentID != next.ID {
				t.Fatal(evidence)
			}
			args["status"] = "completed"
			checkTool(t, callTool(ctx, alice, "assignments.complete", args), true)
			checkTool(t, callTool(ctx, alice, "evidence.record", report), false)
			history, e := s.ListAssignments(ctx, "p")
			must(e)
			if len(history) != 2 {
				t.Fatal(history)
			}
			if c.EvaluateWorkItemCloseoutReadiness(work, history, []c.Evidence{{AssignmentID: "a"}, {}}, nil, nil).Ready {
				t.Fatal("evidence from prior assignment or unscoped evidence satisfied replacement")
			}
			closed, e := s.UpdateWorkItem(ctx, done)
			must(e)
			repeated, e := s.UpdateWorkItem(ctx, done)
			must(e)
			if !repeated.UpdatedAt.Equal(closed.UpdatedAt) {
				t.Fatal("repeat close changed revision")
			}
			if _, err := s.CreateAssignment(ctx, c.Assignment{ProjectID: "p", RoleID: "r", WorkItemID: "w"}); !errors.Is(err, c.ErrConflict) {
				t.Fatal("queued work after close", err)
			}
			snapshot, e := s.ExportSnapshot(ctx)
			must(e)
			copy := c.NewMemoryService()
			if backend == "sqlite" {
				restored, db, err := c.NewSQLiteService(ctx, filepath.Join(t.TempDir(), "restored.db"))
				must(err)
				defer db.Close()
				copy = restored
			}
			_, e = copy.ImportSnapshot(ctx, snapshot)
			must(e)
			restored, e := copy.GetAssignment(ctx, "p", next.ID)
			must(e)
			if restored.ReplacesAssignmentID != "a" || restored.ReplacementReason != "retry" {
				t.Fatal(restored)
			}
			// Conflicts with target-only history must fail before any upsert.
			fork := next
			fork.ID = "other-successor"
			stale := c.Assignment{ID: "a", ProjectID: "p", WorkItemID: "w", RoleID: "r", Status: c.AssignmentQueued}
			for _, rows := range [][]c.Assignment{{failed, fork}, {stale}} {
				incoming := c.Snapshot{Version: c.SnapshotVersion, Projects: []c.Project{{ID: "p", Name: "unexpected overwrite"}}, Assignments: rows}
				if _, err := copy.ImportSnapshot(ctx, incoming); !errors.Is(err, c.ErrInvalid) {
					t.Fatalf("accepted divergent history: %v", err)
				}
				p, err := copy.GetProject(ctx, "p")
				must(err)
				if p.Name != "Project" {
					t.Fatal("partial import", p)
				}
			}
			// Older versions permitted a queued assignment on work already marked done.
			legacy := snapshot
			legacy.Version = 1
			legacy.Assignments = []c.Assignment{{ID: "legacy", ProjectID: "p", RoleID: "r", WorkItemID: "w", ExecutionMode: c.ExecutionMCPPull, Status: c.AssignmentQueued, CreatedAt: work.CreatedAt, UpdatedAt: work.UpdatedAt}}
			legacy.Assignments[0].RoleID = ""
			orphan := legacy.Assignments[0]
			orphan.ID, orphan.RoleID = "orphan", "deleted-role"
			legacy.Assignments = append(legacy.Assignments, orphan)
			legacy.Evidence = nil
			_, e = copy.ImportSnapshot(ctx, legacy)
			must(e)
			old, e := copy.GetAssignment(ctx, "p", "legacy")
			must(e)
			if _, err := copy.ClaimPullAssignment(ctx, old, "worker"); !errors.Is(err, c.ErrConflict) {
				t.Fatalf("claimed archived work: %v", err)
			}
			if _, err := copy.ClaimAssignmentWithLease(ctx, "p", "legacy", "operator"); !errors.Is(err, c.ErrConflict) {
				t.Fatalf("leased archived work: %v", err)
			}
			viewer, e := c.NewScopedMCPServer(copy, "test", "worker", "p", "alice")
			must(e)
			for _, server := range []*c.MCPServer{c.NewMCPServer(copy, "test"), viewer} {
				args := map[string]any{}
				if server != viewer {
					args["project_id"] = "p"
				}
				var page struct{ Items []c.Assignment }
				must(json.Unmarshal(checkTool(t, callTool(ctx, server, "assignments.next", args), true), &page))
				if len(page.Items) != 0 {
					t.Fatal("advertised archived work", page.Items)
				}
			}
			invalid := snapshot
			for i := range invalid.Assignments {
				if invalid.Assignments[i].ID == next.ID {
					invalid.Assignments[i].ReplacesAssignmentID = "missing"
				}
			}
			empty := c.NewMemoryService()
			if _, err := empty.ImportSnapshot(ctx, invalid); !errors.Is(err, c.ErrInvalid) {
				t.Fatalf("imported broken chain: %v", err)
			}
			if _, err := empty.GetProject(ctx, "p"); !errors.Is(err, c.ErrNotFound) {
				t.Fatalf("partial import: %v", err)
			}

		})
	}
}

func TestListPaginationAndNotification(t *testing.T) {
	ctx := t.Context()
	s := c.NewMemoryService()
	srv := c.NewMCPServer(s, "test")
	if _, ok := srv.HandleMessage(ctx, []byte(`{"jsonrpc":"2.0","method":"tools/call","params":{"name":"projects.create","arguments":{"name":"No write"}}}`)); ok {
		t.Fatal("notification returned response")
	}
	for _, name := range []string{"First", "Second"} {
		if _, err := s.CreateProject(ctx, c.Project{Name: name}); err != nil {
			t.Fatal(err)
		}
	}
	args := map[string]any{"limit": 1}
	seen := map[string]bool{}
	for i := range 2 {
		var page struct {
			Items []c.Project
			Next  string `json:"next_cursor"`
		}
		if err := json.Unmarshal(checkTool(t, callTool(ctx, srv, "projects.list", args), true), &page); err != nil {
			t.Fatal(err)
		}
		if len(page.Items) != 1 || seen[page.Items[0].ID] || (page.Next == "") != (i == 1) {
			t.Fatal(page)
		}
		seen[page.Items[0].ID] = true
		args["cursor"] = page.Next
	}
	checkTool(t, callTool(ctx, srv, "projects.list", map[string]any{"limit": 201}), false)
	checkTool(t, callTool(ctx, srv, "projects.list", map[string]any{"cursor": "-1"}), false)
}

type afterReadStore struct {
	c.Store
	afterRead func()
}

func (s afterReadStore) GetWorkItem(ctx context.Context, project, id string) (c.WorkItem, error) {
	w, err := s.Store.GetWorkItem(ctx, project, id)
	s.afterRead()
	return w, err
}

func TestCoordinationStoreConsistency(t *testing.T) {
	for _, backend := range []string{"memory", "sqlite"} {
		t.Run(backend, func(t *testing.T) {
			ctx := t.Context()
			var store c.Store = c.NewMemoryStore()
			if backend == "sqlite" {
				db, err := c.OpenSQLiteStore(ctx, filepath.Join(t.TempDir(), "project.db"))
				if err != nil {
					t.Fatal(err)
				}
				defer db.Close()
				store = db
			}
			s := c.NewService(store)
			if _, err := s.CreateProject(ctx, c.Project{ID: "p", Name: "Example"}); err != nil {
				t.Fatal(err)
			}
			for _, id := range []string{"c", "b", "a"} {
				if _, err := s.CreateRole(ctx, c.Role{ProjectID: "p", ID: id, Name: "Same"}); err != nil {
					t.Fatal(err)
				}
			}
			t.Run("stable role pages", func(t *testing.T) {
				server := c.NewMCPServer(s, "test")
				args := map[string]any{"project_id": "p", "limit": 1}
				for _, want := range []string{"a", "b", "c"} {
					var page struct {
						Items []c.Role
						Next  string `json:"next_cursor"`
					}
					if err := json.Unmarshal(checkTool(t, callTool(ctx, server, "roles.list", args), true), &page); err != nil {
						t.Fatal(err)
					}
					if len(page.Items) != 1 || page.Items[0].ID != want {
						t.Fatalf("want %s, got %+v", want, page)
					}
					args["cursor"] = page.Next
				}
			})
			t.Run("done edit after reopen", func(t *testing.T) {
				w, err := s.CreateWorkItem(ctx, c.WorkItem{ProjectID: "p", ID: "w", Title: "Original", Status: c.WorkStatusDone})
				if err != nil {
					t.Fatal(err)
				}
				w.Title = "Edit"
				edited, err := s.UpdateWorkItem(ctx, w)
				if err != nil {
					t.Fatal(err)
				}
				race := c.NewService(afterReadStore{store, func() {
					reopen := edited
					reopen.Status = c.WorkStatusReady
					if _, err := s.UpdateWorkItem(ctx, reopen); err != nil {
						t.Fatal(err)
					}
					if _, err := s.CreateAssignment(ctx, c.Assignment{ProjectID: "p", WorkItemID: "w", RoleID: "a", ExecutionMode: c.ExecutionMCPPull}); err != nil {
						t.Fatal(err)
					}
				}})
				edited.Title = "Stale edit"
				if _, err := race.UpdateWorkItem(ctx, edited); !errors.Is(err, c.ErrConflict) {
					t.Fatalf("stale edit: %v", err)
				}
				if current, err := s.GetWorkItem(ctx, "p", "w"); err != nil || current.Status != c.WorkStatusReady {
					t.Fatal(current, err)
				}
			})
		})
	}
}
