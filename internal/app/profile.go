package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/hecatehq/cairnline/internal/core"
	"github.com/hecatehq/cairnline/internal/mcp"
)

// Restricted registries have no general resource reader. URI reads would
// otherwise provide a second unscoped path to launch packets and memory.
type scopedRegistry struct {
	server                   *mcp.Server
	service                  *core.Service
	profile, project, worker string
}

func NewScopedServer(service *core.Service, version, profile, project, worker string) (*mcp.Server, error) {
	if profile == "operator" && project == "" && worker == "" {
		return NewServer(service, version), nil
	}
	if !slices.Contains([]string{"observer", "reviewer", "worker"}, profile) || strings.TrimSpace(project) == "" || project != strings.TrimSpace(project) || (profile == "worker") != (worker != "") || worker != strings.TrimSpace(worker) {
		return nil, errors.New("use operator without scope, observer/reviewer with -project, or worker with -project and -worker")
	}
	server := mcp.NewServer("cairnline", version, "Project-scoped Cairnline "+profile)
	reg := &scopedRegistry{server, service, profile, project, worker}
	RegisterTools(reg, service, version)
	if profile != "worker" {
		if view := ProjectStatusApp(); view.HTML != "" {
			RegisterApps(server, view)
		}
	}
	return server, nil
}

func (r *scopedRegistry) allowed(name string) bool {
	if r.profile == "worker" {
		switch name {
		case "assignments.next", "assignments.claim_next", "assignments.claim", "assignments.renew_claim", "assignments.release", "assignments.context", "assignments.prepare", "assignments.update_status", "assignments.complete", "evidence.record":
			return true
		}
		return false
	}
	switch name {
	case "projects.health", "projects.operations_brief", "projects.activity", "work_items.list", "work_items.get", "work_items.closeout_readiness", "reviews.list", "reviews.get", "evidence.list", "evidence.get", "handoffs.list", "handoffs.get":
		return true
	case "reviews.record":
		return r.profile == "reviewer"
	}
	return false
}

// Bind project and identity outside tool arguments. Only accept advertised
// keys, including exact casing, before Go's case-insensitive struct decoder.
func (r *scopedRegistry) RegisterTool(t mcp.Tool, call mcp.ToolHandler) {
	if !r.allowed(t.Name) {
		return
	}
	var schema struct {
		Type       string                     `json:"type"`
		Properties map[string]json.RawMessage `json:"properties"`
		Required   []string                   `json:"required,omitempty"`
		Additional bool                       `json:"additionalProperties"`
		AnyOf      json.RawMessage            `json:"anyOf,omitempty"`
	}
	if err := json.Unmarshal(t.InputSchema, &schema); err != nil {
		panic(err)
	}
	delete(schema.Properties, "project_id")
	delete(schema.Properties, "claimed_by")
	if t.Name == "assignments.next" {
		delete(schema.Properties, "execution_modes")
		delete(schema.Properties, "status")
	}
	if t.Name == "evidence.record" {
		delete(schema.Properties, "trust_label")
		schema.Required = append(schema.Required, "assignment_id")
	}
	if t.Name == "assignments.context" || t.Name == "evidence.record" {
		schema.Properties["claim_id"] = json.RawMessage(`{"type":"string","minLength":1}`)
		schema.Required = append(schema.Required, "claim_id")
	}
	schema.Required = slices.DeleteFunc(schema.Required, func(k string) bool { return k == "project_id" || k == "claimed_by" })
	t.InputSchema, _ = json.Marshal(schema)
	r.server.RegisterTool(t, func(ctx context.Context, raw json.RawMessage) (mcp.CallToolResult, error) {
		args := map[string]json.RawMessage{}
		if len(raw) > 0 && (json.Unmarshal(raw, &args) != nil || args == nil) {
			return mcp.CallToolResult{}, core.ErrInvalid
		}
		for k := range args {
			if _, ok := schema.Properties[k]; !ok {
				return mcp.CallToolResult{}, fmt.Errorf("%w: unsupported argument", core.ErrInvalid)
			}
		}
		for _, k := range schema.Required {
			if _, ok := args[k]; !ok {
				return mcp.CallToolResult{}, fmt.Errorf("%w: %s required", core.ErrInvalid, k)
			}
		}
		args["project_id"], _ = json.Marshal(r.project)
		if r.worker != "" {
			args["claimed_by"], _ = json.Marshal(r.worker)
		}
		bound, err := json.Marshal(args)
		if err != nil {
			return mcp.CallToolResult{}, err
		}
		if r.profile == "worker" {
			return r.workerCall(ctx, t.Name, bound, call)
		}
		return call(ctx, bound)
	})
}

func (r *scopedRegistry) workerCall(ctx context.Context, name string, raw json.RawMessage, call mcp.ToolHandler) (mcp.CallToolResult, error) {
	if name == "assignments.next" || name == "assignments.claim_next" {
		return call(ctx, raw)
	}
	var args struct {
		ID    string `json:"assignment_id"`
		Claim string `json:"claim_id"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return mcp.CallToolResult{}, invalidArguments(err)
	}
	a, err := r.service.GetAssignment(ctx, r.project, args.ID)
	if err != nil {
		return mcp.CallToolResult{}, err
	}
	if a.ExecutionMode != core.ExecutionMCPPull {
		return mcp.CallToolResult{}, core.ErrConflict
	}
	if name == "assignments.claim" {
		item, err := r.service.ClaimPullAssignment(ctx, a, r.worker)
		if err != nil {
			return mcp.CallToolResult{}, err
		}
		return mcp.CallToolResult{Content: mcp.TextContent(formatAssignments("Claimed assignments", []core.Assignment{item})), StructuredContent: item}, nil
	}
	if a.Claim == nil || a.Claim.ID != args.Claim || a.ClaimedBy != r.worker {
		return mcp.CallToolResult{}, core.ErrConflict
	}
	switch name {
	case "assignments.context":
		packet, err := r.service.AssignmentContext(ctx, r.project, a.ID)
		if err != nil {
			return mcp.CallToolResult{}, err
		}
		if packet.Assignment.Claim == nil || packet.Assignment.Claim.ID != args.Claim || !r.service.CurrentWorkerClaim(packet.Assignment, args.Claim) {
			return mcp.CallToolResult{}, core.ErrConflict
		}
		return mcp.CallToolResult{Content: mcp.TextContent(formatAssignmentContext(packet)), StructuredContent: packet}, nil
	case "evidence.record":
		var input core.Evidence
		if err := json.Unmarshal(raw, &input); err != nil {
			return mcp.CallToolResult{}, invalidArguments(err)
		}
		item, err := r.service.ReportEvidence(ctx, input, args.Claim)
		if err != nil {
			return mcp.CallToolResult{}, err
		}
		return mcp.CallToolResult{Content: mcp.TextContent("Recorded evidence " + item.ID), StructuredContent: item}, nil
	}
	return call(ctx, raw)
}
