package core

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
	"strings"
	"time"
)

type Project struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Description    string    `json:"description,omitempty"`
	Roots          []Root    `json:"roots,omitempty"`
	DefaultRootID  string    `json:"default_root_id,omitempty"`
	ContextSources []Source  `json:"context_sources,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type Root struct {
	ID        string `json:"id"`
	Path      string `json:"path"`
	Kind      string `json:"kind,omitempty"`
	GitRemote string `json:"git_remote,omitempty"`
	GitBranch string `json:"git_branch,omitempty"`
	Active    bool   `json:"active"`
}

type Source struct {
	ID             string            `json:"id"`
	Kind           string            `json:"kind"`
	Title          string            `json:"title"`
	Locator        string            `json:"locator,omitempty"`
	Enabled        bool              `json:"enabled"`
	Format         string            `json:"format,omitempty"`
	Scope          string            `json:"scope,omitempty"`
	TrustLabel     string            `json:"trust_label,omitempty"`
	SourceCategory string            `json:"source_category,omitempty"`
	Metadata       map[string]string `json:"metadata,omitempty"`
	CreatedAt      time.Time         `json:"created_at,omitempty"`
	UpdatedAt      time.Time         `json:"updated_at,omitempty"`
}

type ProjectSkill struct {
	ID                  string              `json:"id"`
	ProjectID           string              `json:"project_id"`
	Title               string              `json:"title"`
	Description         string              `json:"description,omitempty"`
	Path                string              `json:"path"`
	RootID              string              `json:"root_id,omitempty"`
	Format              string              `json:"format"`
	SuggestedTools      []string            `json:"suggested_tools,omitempty"`
	RequiredPermissions RequiredPermissions `json:"required_permissions,omitempty"`
	Enabled             bool                `json:"enabled"`
	Status              string              `json:"status"`
	TrustLabel          string              `json:"trust_label"`
	SourceRefs          []string            `json:"source_refs,omitempty"`
	Warnings            []string            `json:"warnings,omitempty"`
	DiscoveredAt        time.Time           `json:"discovered_at,omitempty"`
	CreatedAt           time.Time           `json:"created_at"`
	UpdatedAt           time.Time           `json:"updated_at"`
}

type RequiredPermissions struct {
	Tools   *bool `json:"tools,omitempty"`
	Writes  *bool `json:"writes,omitempty"`
	Network *bool `json:"network,omitempty"`
}

func (permissions RequiredPermissions) Empty() bool {
	return permissions.Tools == nil && permissions.Writes == nil && permissions.Network == nil
}

type Role struct {
	ID                   string   `json:"id"`
	ProjectID            string   `json:"project_id"`
	Name                 string   `json:"name"`
	Description          string   `json:"description,omitempty"`
	Instructions         string   `json:"instructions,omitempty"`
	DefaultSkillIDs      []string `json:"default_skill_ids,omitempty"`
	DefaultExecutionMode string   `json:"default_execution_mode,omitempty"`
}

type WorkItem struct {
	ID              string    `json:"id"`
	ProjectID       string    `json:"project_id"`
	Title           string    `json:"title"`
	Brief           string    `json:"brief,omitempty"`
	Status          string    `json:"status"`
	Priority        string    `json:"priority"`
	OwnerRoleID     string    `json:"owner_role_id,omitempty"`
	ReviewerRoleIDs []string  `json:"reviewer_role_ids,omitempty"`
	RootID          string    `json:"root_id,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type WorkItemCloseoutReadiness struct {
	ProjectID                    string                    `json:"project_id"`
	WorkItemID                   string                    `json:"work_item_id"`
	Ready                        bool                      `json:"ready"`
	Status                       string                    `json:"status"`
	Title                        string                    `json:"title"`
	Detail                       string                    `json:"detail"`
	Blockers                     []string                  `json:"blockers,omitempty"`
	Warnings                     []string                  `json:"warnings,omitempty"`
	AssignmentCount              int                       `json:"assignment_count"`
	CompletedAssignments         int                       `json:"completed_assignments"`
	ReviewFollowUpCount          int                       `json:"review_follow_up_count"`
	ReviewFollowUpArtifactIDs    []string                  `json:"review_follow_up_artifact_ids,omitempty"`
	ReviewFollowUps              []ReviewFollowUpReadiness `json:"review_follow_ups,omitempty"`
	MissingEvidenceAssignmentIDs []string                  `json:"missing_evidence_assignment_ids,omitempty"`
	OpenHandoffIDs               []string                  `json:"open_handoff_ids,omitempty"`
}

type ProjectSetupReadiness struct {
	ProjectID      string                       `json:"project_id"`
	ShowOnboarding bool                         `json:"show_onboarding"`
	SetupStarted   bool                         `json:"setup_started"`
	FirstWorkReady bool                         `json:"first_work_ready"`
	Summary        ProjectSetupReadinessSummary `json:"summary"`
	PrimaryAction  ProjectSetupReadinessAction  `json:"primary_action"`
	Checks         []ProjectSetupReadinessCheck `json:"checks"`
	CreatedAt      time.Time                    `json:"created_at"`
}

type ProjectSetupReadinessSummary struct {
	WorkItemCount               int  `json:"work_item_count"`
	RoleCount                   int  `json:"role_count"`
	SkillCount                  int  `json:"skill_count"`
	EnabledContextSourceCount   int  `json:"enabled_context_source_count"`
	SavedMemoryCount            int  `json:"saved_memory_count"`
	PendingMemoryCandidateCount int  `json:"pending_memory_candidate_count"`
	HasPurpose                  bool `json:"has_purpose"`
	HasActiveRoot               bool `json:"has_active_root"`
}

type ProjectSetupReadinessCheck struct {
	ID       string                       `json:"id"`
	Label    string                       `json:"label"`
	Detail   string                       `json:"detail"`
	Status   string                       `json:"status"`
	Optional bool                         `json:"optional,omitempty"`
	Action   *ProjectSetupReadinessAction `json:"action,omitempty"`
}

type ProjectSetupReadinessAction struct {
	Kind      string `json:"kind"`
	ProjectID string `json:"project_id"`
	Label     string `json:"label"`
}

type ProjectHealth struct {
	ProjectID string                       `json:"project_id"`
	Status    string                       `json:"status"`
	Title     string                       `json:"title"`
	Detail    string                       `json:"detail,omitempty"`
	Summary   ProjectHealthSummary         `json:"summary"`
	Attention []ProjectHealthAttentionItem `json:"attention,omitempty"`
	CreatedAt time.Time                    `json:"created_at"`
}

type ProjectHealthSummary struct {
	AttentionCount               int  `json:"attention_count"`
	AvailableAttentionCount      int  `json:"available_attention_count"`
	OmittedAttentionCount        int  `json:"omitted_attention_count"`
	AttentionLimit               int  `json:"attention_limit"`
	SetupTodoCount               int  `json:"setup_todo_count"`
	MissingProjectRoot           bool `json:"missing_project_root"`
	EnabledMemoryCount           int  `json:"enabled_memory_count"`
	SavedMemoryCount             int  `json:"saved_memory_count"`
	EnabledContextSourceCount    int  `json:"enabled_context_source_count"`
	PendingMemoryCandidateCount  int  `json:"pending_memory_candidate_count"`
	PromotedMemoryCandidateCount int  `json:"promoted_memory_candidate_count"`
	RejectedMemoryCandidateCount int  `json:"rejected_memory_candidate_count"`
	OpenHandoffCount             int  `json:"open_handoff_count"`
	AcceptedHandoffCount         int  `json:"accepted_handoff_count"`
	SupersededHandoffCount       int  `json:"superseded_handoff_count"`
	DismissedHandoffCount        int  `json:"dismissed_handoff_count"`
	ReviewFollowUpCount          int  `json:"review_follow_up_count"`
	BlockedReviewCount           int  `json:"blocked_review_count"`
	ChangesRequestedReviewCount  int  `json:"changes_requested_review_count"`
	ActiveAssignmentCount        int  `json:"active_assignment_count"`
	BlockedAssignmentCount       int  `json:"blocked_assignment_count"`
	ProjectSkillIssueCount       int  `json:"project_skill_issue_count"`
}

type ProjectHealthAttentionItem struct {
	ID                string    `json:"id"`
	ProjectID         string    `json:"project_id"`
	Kind              string    `json:"kind"`
	Severity          string    `json:"severity"`
	Status            string    `json:"status,omitempty"`
	Title             string    `json:"title"`
	Detail            string    `json:"detail,omitempty"`
	ActionKind        string    `json:"action_kind,omitempty"`
	ActionLabel       string    `json:"action_label,omitempty"`
	WorkItemID        string    `json:"work_item_id,omitempty"`
	AssignmentID      string    `json:"assignment_id,omitempty"`
	ArtifactID        string    `json:"artifact_id,omitempty"`
	HandoffID         string    `json:"handoff_id,omitempty"`
	MemoryCandidateID string    `json:"memory_candidate_id,omitempty"`
	UpdatedAt         time.Time `json:"updated_at,omitempty"`
}

type AssistantProposal struct {
	ID                   string            `json:"id"`
	ProjectID            string            `json:"project_id,omitempty"`
	Title                string            `json:"title"`
	Summary              string            `json:"summary,omitempty"`
	Warnings             []string          `json:"warnings,omitempty"`
	Source               string            `json:"source,omitempty"`
	RequiresConfirmation bool              `json:"requires_confirmation"`
	Actions              []AssistantAction `json:"actions"`
	CreatedAt            time.Time         `json:"created_at"`
}

type AssistantProposalRecord struct {
	ID            string                  `json:"id"`
	ProjectID     string                  `json:"project_id,omitempty"`
	Source        string                  `json:"source,omitempty"`
	SourceID      string                  `json:"source_id,omitempty"`
	Proposal      AssistantProposal       `json:"proposal"`
	Status        string                  `json:"status"`
	LatestResult  *AssistantApplyResult   `json:"latest_result,omitempty"`
	ApplyAttempts []AssistantApplyAttempt `json:"apply_attempts,omitempty"`
	CreatedAt     time.Time               `json:"created_at"`
	UpdatedAt     time.Time               `json:"updated_at"`
	AppliedAt     *time.Time              `json:"applied_at,omitempty"`
}

type AssistantApplyAttempt struct {
	ID           string               `json:"id"`
	ProposalID   string               `json:"proposal_id"`
	Status       string               `json:"status"`
	Confirmed    bool                 `json:"confirmed"`
	Result       AssistantApplyResult `json:"result"`
	ErrorMessage string               `json:"error_message,omitempty"`
	CreatedAt    time.Time            `json:"created_at"`
}

type AssistantAction struct {
	Kind            string           `json:"kind"`
	Title           string           `json:"title,omitempty"`
	Summary         string           `json:"summary,omitempty"`
	Target          AssistantTarget  `json:"target,omitempty"`
	Project         *Project         `json:"project,omitempty"`
	Root            *Root            `json:"root,omitempty"`
	Role            *Role            `json:"role,omitempty"`
	WorkItem        *WorkItem        `json:"work_item,omitempty"`
	Assignment      *Assignment      `json:"assignment,omitempty"`
	Evidence        *Evidence        `json:"evidence,omitempty"`
	Review          *Review          `json:"review,omitempty"`
	Handoff         *Handoff         `json:"handoff,omitempty"`
	MemoryCandidate *MemoryCandidate `json:"memory_candidate,omitempty"`
}

type AssistantTarget struct {
	ProjectID    string `json:"project_id,omitempty"`
	RootID       string `json:"root_id,omitempty"`
	RoleID       string `json:"role_id,omitempty"`
	WorkItemID   string `json:"work_item_id,omitempty"`
	AssignmentID string `json:"assignment_id,omitempty"`
	ArtifactID   string `json:"artifact_id,omitempty"`
	HandoffID    string `json:"handoff_id,omitempty"`
}

type AssistantApplyResult struct {
	ProposalID         string                  `json:"proposal_id"`
	Status             string                  `json:"status"`
	Applied            bool                    `json:"applied"`
	Confirmed          bool                    `json:"confirmed"`
	TotalActionCount   int                     `json:"total_action_count"`
	AppliedActionCount int                     `json:"applied_action_count"`
	FailedActionIndex  *int                    `json:"failed_action_index,omitempty"`
	Actions            []AssistantActionResult `json:"actions,omitempty"`
}

type AssistantActionResult struct {
	Kind              string `json:"kind"`
	Status            string `json:"status"`
	ProjectID         string `json:"project_id,omitempty"`
	RootID            string `json:"root_id,omitempty"`
	RoleID            string `json:"role_id,omitempty"`
	WorkItemID        string `json:"work_item_id,omitempty"`
	AssignmentID      string `json:"assignment_id,omitempty"`
	ArtifactID        string `json:"artifact_id,omitempty"`
	HandoffID         string `json:"handoff_id,omitempty"`
	MemoryCandidateID string `json:"memory_candidate_id,omitempty"`
	Error             string `json:"error,omitempty"`
}

type ProjectOperationsBrief struct {
	ProjectID string                  `json:"project_id"`
	Status    string                  `json:"status"`
	Title     string                  `json:"title"`
	Detail    string                  `json:"detail,omitempty"`
	Counts    ProjectOperationsCounts `json:"counts"`
	Next      *ProjectOperationItem   `json:"next,omitempty"`
	Items     []ProjectOperationItem  `json:"items,omitempty"`
	CreatedAt time.Time               `json:"created_at"`
}

type ProjectOperationsCounts struct {
	WorkItems               int `json:"work_items"`
	OpenWorkItems           int `json:"open_work_items"`
	Assignments             int `json:"assignments"`
	ActiveAssignments       int `json:"active_assignments"`
	BlockedAssignments      int `json:"blocked_assignments"`
	PendingMemoryCandidates int `json:"pending_memory_candidates"`
	ReviewFollowUps         int `json:"review_follow_ups"`
	MissingEvidence         int `json:"missing_evidence"`
	OpenHandoffs            int `json:"open_handoffs"`
	CloseoutReady           int `json:"closeout_ready"`
}

type ProjectOperationItem struct {
	Kind              string    `json:"kind"`
	Severity          string    `json:"severity"`
	Status            string    `json:"status,omitempty"`
	Title             string    `json:"title"`
	Detail            string    `json:"detail,omitempty"`
	ActionKind        string    `json:"action_kind,omitempty"`
	ActionLabel       string    `json:"action_label,omitempty"`
	WorkItemID        string    `json:"work_item_id,omitempty"`
	AssignmentID      string    `json:"assignment_id,omitempty"`
	ArtifactID        string    `json:"artifact_id,omitempty"`
	MemoryCandidateID string    `json:"memory_candidate_id,omitempty"`
	UpdatedAt         time.Time `json:"updated_at,omitempty"`
}

type ProjectActivity struct {
	ProjectID string                 `json:"project_id"`
	Counts    ProjectActivityCounts  `json:"counts"`
	Buckets   ProjectActivityBuckets `json:"buckets"`
	Items     []ProjectActivityItem  `json:"items,omitempty"`
	CreatedAt time.Time              `json:"created_at"`
}

type ProjectActivityCounts struct {
	Assignments      int `json:"assignments"`
	Queued           int `json:"queued"`
	Claimed          int `json:"claimed"`
	Running          int `json:"running"`
	AwaitingApproval int `json:"awaiting_approval"`
	AwaitingReview   int `json:"awaiting_review"`
	Completed        int `json:"completed"`
	Failed           int `json:"failed"`
	Cancelled        int `json:"cancelled"`
	Other            int `json:"other"`
	Active           int `json:"active"`
	Blocked          int `json:"blocked"`
}

type ProjectActivityBuckets struct {
	Active    []ProjectActivityItem `json:"active,omitempty"`
	Blocked   []ProjectActivityItem `json:"blocked,omitempty"`
	Completed []ProjectActivityItem `json:"completed,omitempty"`
	Other     []ProjectActivityItem `json:"other,omitempty"`
	Recent    []ProjectActivityItem `json:"recent,omitempty"`
}

type ProjectActivityItem struct {
	Bucket           string       `json:"bucket"`
	AssignmentID     string       `json:"assignment_id"`
	WorkItemID       string       `json:"work_item_id"`
	WorkItemTitle    string       `json:"work_item_title,omitempty"`
	RoleID           string       `json:"role_id,omitempty"`
	RoleName         string       `json:"role_name,omitempty"`
	RootID           string       `json:"root_id,omitempty"`
	Status           string       `json:"status"`
	ExecutionMode    string       `json:"execution_mode,omitempty"`
	DesiredAgentKind string       `json:"desired_agent_kind,omitempty"`
	ExecutionRef     ExecutionRef `json:"execution_ref,omitzero"`
	CreatedAt        time.Time    `json:"created_at"`
	UpdatedAt        time.Time    `json:"updated_at"`
}

type ReviewFollowUpReadiness struct {
	ArtifactID           string `json:"artifact_id"`
	Title                string `json:"title"`
	Status               string `json:"status"`
	Blocker              string `json:"blocker,omitempty"`
	ReviewedAssignmentID string `json:"reviewed_assignment_id,omitempty"`
	ReviewVerdict        string `json:"review_verdict,omitempty"`
	ReviewRisk           string `json:"review_risk,omitempty"`
}

type DesiredAgent struct {
	Kind     string   `json:"kind,omitempty"`
	SkillIDs []string `json:"skill_ids,omitempty"`
}

// ExecutionRef is the host-neutral identity of the execution attached to an
// assignment. Cairnline never dereferences these values; they exist so a
// coordination row survives migration between hosts without losing which
// execution it referred to. Field names are deliberately generic — any agent
// host (an orchestrator, a chat runtime, a bare CLI harness) maps its own
// identifiers onto these slots rather than Cairnline adopting one host's
// vocabulary.
type ExecutionRef struct {
	// Kind names the host execution shape (for example "task_run",
	// "chat_session", "external_adapter"). Opaque to Cairnline.
	Kind string `json:"kind,omitempty"`
	// TaskID is the host-scoped id of the queued/background unit of work.
	TaskID string `json:"task_id,omitempty"`
	// RunID is the host-scoped id of a single execution attempt.
	RunID string `json:"run_id,omitempty"`
	// SessionID is the host-scoped id of an interactive session driving the
	// assignment (a chat session, a terminal session, ...).
	SessionID string `json:"session_id,omitempty"`
	// TraceID links the execution to host observability (for example an
	// OpenTelemetry trace id).
	TraceID string `json:"trace_id,omitempty"`
	// PendingApprovals counts host-side approval gates currently blocking
	// the execution. A value greater than zero usually pairs with the
	// awaiting_approval assignment status.
	PendingApprovals int `json:"pending_approvals,omitempty"`
}

func (ref ExecutionRef) Empty() bool {
	return ref == ExecutionRef{}
}

type Assignment struct {
	ReplacesAssignmentID string                `json:"replaces_assignment_id,omitempty"`
	ReplacementReason    string                `json:"replacement_reason,omitempty"`
	ID                   string                `json:"id"`
	ProjectID            string                `json:"project_id"`
	WorkItemID           string                `json:"work_item_id"`
	RoleID               string                `json:"role_id"`
	RootID               string                `json:"root_id,omitempty"`
	ExecutionMode        string                `json:"execution_mode"`
	Status               string                `json:"status"`
	DesiredAgent         DesiredAgent          `json:"desired_agent,omitempty"`
	ClaimedBy            string                `json:"claimed_by,omitempty"`
	Claim                *AssignmentClaimLease `json:"claim,omitempty"`
	ExecutionRef         ExecutionRef          `json:"execution_ref,omitzero"`
	ContextSnapshotID    string                `json:"context_snapshot_id,omitempty"`
	CreatedAt            time.Time             `json:"created_at"`
	UpdatedAt            time.Time             `json:"updated_at"`
	StartedAt            time.Time             `json:"started_at,omitempty"`
	CompletedAt          time.Time             `json:"completed_at,omitempty"`
}

// AssignmentClaimLease is a server-issued fencing generation for a portable
// worker claim. ID is deliberately not an authentication credential: agent
// hosts still own access control and tool policy. ExpiresAt only bounds the
// pre-start claimed reservation. Once work advances beyond claimed, Cairnline
// clears ExpiresAt but retains ID so stale workers remain fenced from later
// lifecycle writes.
type AssignmentClaimLease struct {
	ID         string    `json:"id"`
	AcquiredAt time.Time `json:"acquired_at"`
	ExpiresAt  time.Time `json:"expires_at,omitzero"`
}

type AssignmentCoordination struct {
	WorkItemID    string       `json:"work_item_id"`
	RoleID        string       `json:"role_id"`
	RootID        string       `json:"root_id,omitempty"`
	ExecutionMode string       `json:"execution_mode"`
	DesiredAgent  DesiredAgent `json:"desired_agent,omitempty"`
}

type QueuedAssignmentUpdate struct {
	Expected          AssignmentCoordination `json:"expected"`
	ExpectedUpdatedAt time.Time              `json:"expected_updated_at"`
	Replacement       AssignmentCoordination `json:"replacement"`
}

type AssignmentPreparation struct {
	ClaimID           string       `json:"claim_id,omitempty"`
	ClaimedBy         string       `json:"claimed_by"`
	ExecutionRef      ExecutionRef `json:"execution_ref,omitzero"`
	ContextSnapshotID string       `json:"context_snapshot_id,omitempty"`
}

func (assignment Assignment) Coordination() AssignmentCoordination {
	return AssignmentCoordination{
		WorkItemID:    assignment.WorkItemID,
		RoleID:        assignment.RoleID,
		RootID:        assignment.RootID,
		ExecutionMode: assignment.ExecutionMode,
		DesiredAgent: DesiredAgent{
			Kind:     assignment.DesiredAgent.Kind,
			SkillIDs: append([]string(nil), assignment.DesiredAgent.SkillIDs...),
		},
	}
}

type AssignmentCompatibilityFilter struct {
	Status         string
	ExecutionModes []string
	AgentKind      string
	SkillIDs       []string
	FilterSkills   bool
	Limit          int
}

type AssignmentContext struct {
	ID         string     `json:"id"`
	Project    Project    `json:"project"`
	WorkItem   WorkItem   `json:"work_item"`
	Role       *Role      `json:"role,omitempty"`
	Assignment Assignment `json:"assignment"`
	// Memory carries the project's enabled durable memory entries so the
	// portable context read is launch-usable on its own; hosts must not need
	// a side channel to recover promoted project memory.
	Memory    []MemoryEntry `json:"memory,omitempty"`
	Warnings  []string      `json:"warnings,omitempty"`
	CreatedAt time.Time     `json:"created_at"`
}

type AssignmentLaunchPacket struct {
	ID               string            `json:"id"`
	Kind             string            `json:"kind"`
	Project          Project           `json:"project"`
	WorkItem         WorkItem          `json:"work_item"`
	Role             *Role             `json:"role,omitempty"`
	Skills           []ProjectSkill    `json:"skills,omitempty"`
	Assignment       Assignment        `json:"assignment"`
	Artifacts        []Artifact        `json:"artifacts,omitempty"`
	Evidence         []Evidence        `json:"evidence,omitempty"`
	Reviews          []Review          `json:"reviews,omitempty"`
	Handoffs         []Handoff         `json:"handoffs,omitempty"`
	Memory           []MemoryEntry     `json:"memory,omitempty"`
	MemoryCandidates []MemoryCandidate `json:"memory_candidates,omitempty"`
	Warnings         []string          `json:"warnings,omitempty"`
	CreatedAt        time.Time         `json:"created_at"`
}

type Artifact struct {
	ID             string    `json:"id"`
	ProjectID      string    `json:"project_id"`
	WorkItemID     string    `json:"work_item_id"`
	AssignmentID   string    `json:"assignment_id,omitempty"`
	Kind           string    `json:"kind"`
	Title          string    `json:"title,omitempty"`
	Body           string    `json:"body"`
	AuthorRoleID   string    `json:"author_role_id,omitempty"`
	ProvenanceKind string    `json:"provenance_kind,omitempty"`
	TrustLabel     string    `json:"trust_label,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type Evidence struct {
	ID           string    `json:"id"`
	ProjectID    string    `json:"project_id"`
	WorkItemID   string    `json:"work_item_id"`
	AssignmentID string    `json:"assignment_id,omitempty"`
	Title        string    `json:"title"`
	Body         string    `json:"body,omitempty"`
	Locator      string    `json:"locator,omitempty"`
	SourceKind   string    `json:"source_kind,omitempty"`
	ExternalID   string    `json:"external_id,omitempty"`
	Provider     string    `json:"provider,omitempty"`
	TrustLabel   string    `json:"trust_label,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Review struct {
	ID             string    `json:"id"`
	ProjectID      string    `json:"project_id"`
	WorkItemID     string    `json:"work_item_id"`
	AssignmentID   string    `json:"assignment_id,omitempty"`
	ReviewerRoleID string    `json:"reviewer_role_id,omitempty"`
	Title          string    `json:"title"`
	Body           string    `json:"body"`
	Verdict        string    `json:"verdict"`
	Risk           string    `json:"risk,omitempty"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type Handoff struct {
	ID                    string    `json:"id"`
	ProjectID             string    `json:"project_id"`
	WorkItemID            string    `json:"work_item_id"`
	SourceAssignmentID    string    `json:"source_assignment_id,omitempty"`
	SourceRunID           string    `json:"source_run_id,omitempty"`
	SourceChatSessionID   string    `json:"source_chat_session_id,omitempty"`
	SourceMessageID       string    `json:"source_message_id,omitempty"`
	FromRoleID            string    `json:"from_role_id,omitempty"`
	ToRoleID              string    `json:"to_role_id,omitempty"`
	TargetAssignmentID    string    `json:"target_assignment_id,omitempty"`
	TargetWorkItemID      string    `json:"target_work_item_id,omitempty"`
	Title                 string    `json:"title"`
	Body                  string    `json:"body"`
	RecommendedNextAction string    `json:"recommended_next_action,omitempty"`
	LinkedArtifactIDs     []string  `json:"linked_artifact_ids,omitempty"`
	LinkedMemoryIDs       []string  `json:"linked_memory_ids,omitempty"`
	ContextRefs           []string  `json:"context_refs,omitempty"`
	Status                string    `json:"status"`
	ProvenanceKind        string    `json:"provenance_kind,omitempty"`
	TrustLabel            string    `json:"trust_label,omitempty"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`
	StatusChangedAt       time.Time `json:"status_changed_at,omitempty"`
}

// HandoffPatch describes the fields a live editor intends to change. A nil
// pointer preserves the authoritative value; a pointer to an empty value
// clears it where the field permits that.
type HandoffPatch struct {
	SourceAssignmentID    *string   `json:"source_assignment_id,omitempty"`
	SourceRunID           *string   `json:"source_run_id,omitempty"`
	SourceChatSessionID   *string   `json:"source_chat_session_id,omitempty"`
	SourceMessageID       *string   `json:"source_message_id,omitempty"`
	FromRoleID            *string   `json:"from_role_id,omitempty"`
	ToRoleID              *string   `json:"to_role_id,omitempty"`
	TargetAssignmentID    *string   `json:"target_assignment_id,omitempty"`
	TargetWorkItemID      *string   `json:"target_work_item_id,omitempty"`
	Title                 *string   `json:"title,omitempty"`
	Body                  *string   `json:"body,omitempty"`
	RecommendedNextAction *string   `json:"recommended_next_action,omitempty"`
	LinkedArtifactIDs     *[]string `json:"linked_artifact_ids,omitempty"`
	LinkedMemoryIDs       *[]string `json:"linked_memory_ids,omitempty"`
	ContextRefs           *[]string `json:"context_refs,omitempty"`
	Status                *string   `json:"status,omitempty"`
	ProvenanceKind        *string   `json:"provenance_kind,omitempty"`
	TrustLabel            *string   `json:"trust_label,omitempty"`
}

type HandoffUpdate struct {
	ExpectedUpdatedAt time.Time    `json:"expected_updated_at"`
	Patch             HandoffPatch `json:"patch"`
}

func (patch HandoffPatch) Apply(current Handoff) Handoff {
	if patch.SourceAssignmentID != nil {
		current.SourceAssignmentID = *patch.SourceAssignmentID
	}
	if patch.SourceRunID != nil {
		current.SourceRunID = *patch.SourceRunID
	}
	if patch.SourceChatSessionID != nil {
		current.SourceChatSessionID = *patch.SourceChatSessionID
	}
	if patch.SourceMessageID != nil {
		current.SourceMessageID = *patch.SourceMessageID
	}
	if patch.FromRoleID != nil {
		current.FromRoleID = *patch.FromRoleID
	}
	if patch.ToRoleID != nil {
		current.ToRoleID = *patch.ToRoleID
	}
	if patch.TargetAssignmentID != nil {
		current.TargetAssignmentID = *patch.TargetAssignmentID
	}
	if patch.TargetWorkItemID != nil {
		current.TargetWorkItemID = *patch.TargetWorkItemID
	}
	if patch.Title != nil {
		current.Title = *patch.Title
	}
	if patch.Body != nil {
		current.Body = *patch.Body
	}
	if patch.RecommendedNextAction != nil {
		current.RecommendedNextAction = *patch.RecommendedNextAction
	}
	if patch.LinkedArtifactIDs != nil {
		current.LinkedArtifactIDs = append([]string(nil), (*patch.LinkedArtifactIDs)...)
	}
	if patch.LinkedMemoryIDs != nil {
		current.LinkedMemoryIDs = append([]string(nil), (*patch.LinkedMemoryIDs)...)
	}
	if patch.ContextRefs != nil {
		current.ContextRefs = append([]string(nil), (*patch.ContextRefs)...)
	}
	if patch.Status != nil {
		current.Status = *patch.Status
	}
	if patch.ProvenanceKind != nil {
		current.ProvenanceKind = *patch.ProvenanceKind
	}
	if patch.TrustLabel != nil {
		current.TrustLabel = *patch.TrustLabel
	}
	return current
}

func (handoff Handoff) SameContent(other Handoff) bool {
	return handoff.ID == other.ID &&
		handoff.ProjectID == other.ProjectID &&
		handoff.WorkItemID == other.WorkItemID &&
		handoff.SourceAssignmentID == other.SourceAssignmentID &&
		handoff.SourceRunID == other.SourceRunID &&
		handoff.SourceChatSessionID == other.SourceChatSessionID &&
		handoff.SourceMessageID == other.SourceMessageID &&
		handoff.FromRoleID == other.FromRoleID &&
		handoff.ToRoleID == other.ToRoleID &&
		handoff.TargetAssignmentID == other.TargetAssignmentID &&
		handoff.TargetWorkItemID == other.TargetWorkItemID &&
		handoff.Title == other.Title &&
		handoff.Body == other.Body &&
		handoff.RecommendedNextAction == other.RecommendedNextAction &&
		slices.Equal(handoff.LinkedArtifactIDs, other.LinkedArtifactIDs) &&
		slices.Equal(handoff.LinkedMemoryIDs, other.LinkedMemoryIDs) &&
		slices.Equal(handoff.ContextRefs, other.ContextRefs) &&
		handoff.Status == other.Status &&
		handoff.ProvenanceKind == other.ProvenanceKind &&
		handoff.TrustLabel == other.TrustLabel
}

type HandoffStatusUpdate struct {
	ExpectedUpdatedAt time.Time `json:"expected_updated_at"`
	Status            string    `json:"status"`
}

type HandoffDelete struct {
	ExpectedUpdatedAt time.Time `json:"expected_updated_at"`
}

type AcceptHandoffWithFollowUpCommand struct {
	ProjectID         string    `json:"project_id"`
	WorkItemID        string    `json:"work_item_id"`
	HandoffID         string    `json:"handoff_id"`
	ExpectedUpdatedAt time.Time `json:"expected_updated_at"`
	IdempotencyKey    string    `json:"idempotency_key"`
	Intent            string    `json:"intent"`
}

// RequestHash fingerprints the normalized semantic request while deliberately
// excluding the retry key itself.
func (command AcceptHandoffWithFollowUpCommand) RequestHash() string {
	payload, _ := json.Marshal(struct {
		Operation         string `json:"operation"`
		ProjectID         string `json:"project_id"`
		WorkItemID        string `json:"work_item_id"`
		HandoffID         string `json:"handoff_id"`
		ExpectedUpdatedAt string `json:"expected_updated_at"`
		Intent            string `json:"intent"`
	}{
		Operation:         "accept_handoff_with_follow_up",
		ProjectID:         strings.TrimSpace(command.ProjectID),
		WorkItemID:        strings.TrimSpace(command.WorkItemID),
		HandoffID:         strings.TrimSpace(command.HandoffID),
		ExpectedUpdatedAt: command.ExpectedUpdatedAt.UTC().Format(time.RFC3339Nano),
		Intent:            strings.TrimSpace(command.Intent),
	})
	sum := sha256.Sum256([]byte(payload))
	return hex.EncodeToString(sum[:])
}

type HandoffFollowUpResult struct {
	Handoff    Handoff    `json:"handoff"`
	Assignment Assignment `json:"assignment"`
	Outcome    string     `json:"outcome"`
	Replayed   bool       `json:"replayed"`
}

type MemoryEntry struct {
	ID         string    `json:"id"`
	ProjectID  string    `json:"project_id"`
	Title      string    `json:"title"`
	Body       string    `json:"body"`
	TrustLabel string    `json:"trust_label,omitempty"`
	SourceKind string    `json:"source_kind,omitempty"`
	SourceID   string    `json:"source_id,omitempty"`
	Enabled    bool      `json:"enabled"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type MemoryCandidate struct {
	ID                  string                     `json:"id"`
	ProjectID           string                     `json:"project_id"`
	Title               string                     `json:"title"`
	Body                string                     `json:"body"`
	SuggestedKind       string                     `json:"suggested_kind,omitempty"`
	SuggestedTrustLabel string                     `json:"suggested_trust_label,omitempty"`
	SuggestedSourceKind string                     `json:"suggested_source_kind,omitempty"`
	SuggestedSourceID   string                     `json:"suggested_source_id,omitempty"`
	SourceRefs          []MemoryCandidateSourceRef `json:"source_refs,omitempty"`
	Status              string                     `json:"status"`
	StatusReason        string                     `json:"status_reason,omitempty"`
	PromotedMemoryID    string                     `json:"promoted_memory_id,omitempty"`
	CreatedAt           time.Time                  `json:"created_at"`
	UpdatedAt           time.Time                  `json:"updated_at"`
}

type MemoryCandidateSourceRef struct {
	Kind  string `json:"kind"`
	ID    string `json:"id"`
	Title string `json:"title,omitempty"`
	URL   string `json:"url,omitempty"`
}

type MemoryCandidateFilter struct {
	ProjectID       string
	Status          string
	IncludeResolved bool
}

type MemoryCandidatePromotion struct {
	ProjectID   string
	CandidateID string
	Title       *string
	Body        *string
	TrustLabel  *string
	SourceKind  *string
	SourceID    *string
	Enabled     *bool
}

const (
	WorkStatusReady = "ready"
	WorkStatusDone  = "done"
	PriorityNormal  = "normal"

	ExecutionManual          = "manual"
	ExecutionMCPPull         = "mcp_pull"
	ExecutionExternalAdapter = "external_adapter"
	ExecutionOrchestrated    = "orchestrated"

	AssignmentQueued  = "queued"
	AssignmentClaimed = "claimed"
	AssignmentRunning = "running"
	// AssignmentAwaitingApproval is a first-class status rather than a
	// sidecar boolean on the assignment: the vocabulary already models
	// human-gated pauses as statuses (awaiting_review), every portable
	// reader buckets and filters on status alone, and a "running" row with a
	// hidden blocked flag would read as actively executing to any host that
	// only understands the status column. The approval itself stays
	// host-owned; ExecutionRef.PendingApprovals carries the count.
	AssignmentAwaitingApproval = "awaiting_approval"
	AssignmentReview           = "awaiting_review"
	AssignmentCompleted        = "completed"
	AssignmentFailed           = "failed"
	AssignmentCancelled        = "cancelled"

	DesiredAgentAny = "any"

	SkillFormatMarkdown  = "skill_md"
	SkillStatusAvailable = "available"
	SkillStatusMissing   = "missing"
	SkillStatusInvalid   = "invalid"
	SkillStatusConflict  = "conflict"
	SkillTrustWorkspace  = "workspace_skill"
	SkillPathAgents      = ".agents/skills"
	SkillPathHecate      = ".hecate/skills"
	SkillPathCairnline   = ".cairnline/skills"
	SkillPathClaude      = ".claude/skills"
	SkillPathGemini      = ".gemini/skills"

	EvidenceTrustOperator = "operator_provided"

	ReviewVerdictApproved         = "approved"
	ReviewVerdictChangesRequested = "changes_requested"
	ReviewVerdictBlocked          = "blocked"
	ReviewVerdictRisk             = "risk"
	ReviewRiskLow                 = "low"
	ReviewRiskMedium              = "medium"
	ReviewRiskHigh                = "high"
	ReviewRiskUnknown             = "unknown"
	ReviewStatusRecorded          = "recorded"

	ReviewVerdictPass     = ReviewVerdictApproved
	ReviewVerdictConcerns = ReviewVerdictChangesRequested

	MemoryTrustOperator   = "operator_memory"
	MemoryTrustGenerated  = "generated_summary"
	MemorySourceOperator  = "operator"
	MemorySourceGenerated = "generated"

	HandoffStatusOpen       = "open"
	HandoffStatusAccepted   = "accepted"
	HandoffStatusSuperseded = "superseded"
	HandoffStatusDismissed  = "dismissed"

	HandoffFollowUpIntentAcceptAndEnsure = "accept_and_ensure_follow_up"
	HandoffFollowUpCreated               = "created"
	HandoffFollowUpLinkedExisting        = "linked_existing"
	HandoffFollowUpAlreadySatisfied      = "already_satisfied"

	MemoryCandidatePending  = "pending"
	MemoryCandidatePromoted = "promoted"
	MemoryCandidateRejected = "rejected"

	MemoryCandidateProposed = MemoryCandidatePending

	ProjectOperationsStatusClear     = "clear"
	ProjectOperationsStatusAttention = "attention"

	ProjectSetupStatusReady    = "ready"
	ProjectSetupStatusTodo     = "todo"
	ProjectSetupStatusOptional = "optional"

	ProjectSetupActionSetupProject   = "setup_project"
	ProjectSetupActionCreateWorkItem = "create_work_item"
	ProjectSetupActionUpdateProject  = "update_project"
	ProjectSetupActionManageContext  = "manage_context"
	ProjectSetupActionManageRoles    = "manage_roles"

	ProjectHealthStatusClear     = "clear"
	ProjectHealthStatusAttention = "attention"

	AssistantProposalSourceAPI       = "api"
	AssistantProposalSourceAssistant = "assistant"

	AssistantProposalStatusProposed     = "proposed"
	AssistantProposalStatusNeedsConfirm = "needs_confirmation"
	AssistantProposalStatusApplied      = "applied"
	AssistantProposalStatusPartial      = "partial"
	AssistantProposalStatusRejected     = "rejected"

	AssistantActionCreateProject         = "create_project"
	AssistantActionUpdateProject         = "update_project"
	AssistantActionAttachProjectRoot     = "attach_project_root"
	AssistantActionRemoveProjectRoot     = "remove_project_root"
	AssistantActionSetProjectDefaults    = "set_project_defaults"
	AssistantActionCreateRole            = "create_role"
	AssistantActionUpdateRole            = "update_role"
	AssistantActionCreateWorkItem        = "create_work_item"
	AssistantActionUpdateWorkItem        = "update_work_item"
	AssistantActionCreateAssignment      = "create_assignment"
	AssistantActionCreateEvidence        = "create_evidence"
	AssistantActionCreateReview          = "create_review"
	AssistantActionCreateHandoff         = "create_handoff"
	AssistantActionUpdateHandoff         = "update_handoff"
	AssistantActionCreateMemoryCandidate = "create_memory_candidate"

	AssistantApplyStatusApplied      = "applied"
	AssistantApplyStatusNeedsConfirm = "needs_confirmation"
	AssistantApplyStatusPartial      = "partial"
	AssistantApplyStatusRejected     = "rejected"

	ProjectOperationKindAssignment      = "assignment"
	ProjectOperationKindCloseoutReady   = "closeout_ready"
	ProjectOperationKindHandoff         = "handoff"
	ProjectOperationKindMemoryCandidate = "memory_candidate"
	ProjectOperationKindMissingEvidence = "missing_evidence"
	ProjectOperationKindReviewFollowUp  = "review_follow_up"
	ProjectOperationKindProjectSetup    = "project_setup"
	ProjectOperationKindSkill           = "skill"
	ProjectOperationKindWorkItem        = "work_item"
	ProjectOperationActionRecoverClaim  = "recover_assignment_claim"

	ProjectOperationSeverityBlocked = "blocked"
	ProjectOperationSeverityAction  = "action"
	ProjectOperationSeverityActive  = "active"
	ProjectOperationSeverityReady   = "ready"
	ProjectOperationSeverityInfo    = "info"

	ProjectActivityBucketActive    = "active"
	ProjectActivityBucketBlocked   = "blocked"
	ProjectActivityBucketCompleted = "completed"
	ProjectActivityBucketOther     = "other"

	LaunchPacketKindAssignment = "assignment_launch_packet"
)
