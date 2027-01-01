package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/hecatehq/cairnline/internal/core"
	"github.com/hecatehq/cairnline/internal/mcp"
)

func registerAssignmentCommands(server toolRegistrar, svc *core.Service) {
	server.RegisterTool(mcp.Tool{Name: "assignments.replace", Description: "Replace a failed or cancelled assignment with one queued successor. Retry using the same reason and source revision.", InputSchema: json.RawMessage(`{"type":"object","properties":{"project_id":{"type":"string"},"assignment_id":{"type":"string"},"reason":{"type":"string","minLength":1},"expected_updated_at":{"type":"string","format":"date-time"}},"required":["project_id","assignment_id","reason","expected_updated_at"]}`),
		OutputSchema: json.RawMessage(`{"type":"object","required":["id","replaces_assignment_id","replacement_reason"],"properties":{"id":{"type":"string"},"replaces_assignment_id":{"type":"string"},"replacement_reason":{"type":"string"}}}`),
		Annotations:  &mcp.ToolAnnotations{IdempotentHint: mcp.BoolPtr(true)}}, func(ctx context.Context, raw json.RawMessage) (mcp.CallToolResult, error) {
		var in struct {
			ProjectID string    `json:"project_id"`
			ID        string    `json:"assignment_id"`
			Reason    string    `json:"reason"`
			Expected  time.Time `json:"expected_updated_at"`
		}
		if err := json.Unmarshal(raw, &in); err != nil {
			return mcp.CallToolResult{}, invalidArguments(err)
		}
		item, err := svc.ReplaceAssignment(ctx, in.ProjectID, in.ID, in.Reason, in.Expected)
		if err != nil {
			return mcp.CallToolResult{}, err
		}
		return mcp.CallToolResult{Content: mcp.TextContent(fmt.Sprintf("Assignment %s replaces %s", item.ID, in.ID)), StructuredContent: item}, nil
	})
	server.RegisterTool(mcp.Tool{Name: "assignments.claim_next", Description: "Reserve one compatible queued MCP pull assignment. An empty queue returns an empty items array.", InputSchema: json.RawMessage(`{"type":"object","properties":{"project_id":{"type":"string"},"claimed_by":{"type":"string"},"agent_kind":{"type":"string"},"skill_ids":{"type":"array","items":{"type":"string"}}},"required":["project_id","claimed_by"]}`),
		OutputSchema: json.RawMessage(`{"type":"object","required":["items"],"properties":{"items":{"type":"array","maxItems":1,"items":{"type":"object"}}}}`)}, func(ctx context.Context, raw json.RawMessage) (mcp.CallToolResult, error) {
		var in struct {
			ProjectID string   `json:"project_id"`
			Worker    string   `json:"claimed_by"`
			Agent     string   `json:"agent_kind"`
			Skills    []string `json:"skill_ids"`
		}
		if err := json.Unmarshal(raw, &in); err != nil {
			return mcp.CallToolResult{}, invalidArguments(err)
		}
		if in.Worker == "" {
			return mcp.CallToolResult{}, core.ErrInvalid
		}
		candidates, err := svc.ListCompatibleAssignments(ctx, in.ProjectID, core.AssignmentCompatibilityFilter{AgentKind: in.Agent, SkillIDs: in.Skills, FilterSkills: in.Skills != nil})
		if err != nil {
			return mcp.CallToolResult{}, err
		}
		var items []core.Assignment
		for _, a := range candidates {
			item, err := svc.ClaimPullAssignment(ctx, a, in.Worker)
			if errors.Is(err, core.ErrConflict) || errors.Is(err, core.ErrNotFound) {
				continue
			}
			if err != nil {
				return mcp.CallToolResult{}, err
			}
			items = append(items, item)
			break
		}
		return mcp.CallToolResult{Content: mcp.TextContent(formatAssignments("Claimed assignments", items)), StructuredContent: listContent(items)}, nil
	})
}
