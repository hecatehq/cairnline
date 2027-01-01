package core

import (
	"context"
	"errors"
	"strings"
	"time"
)

// ReplaceAssignment creates one queued successor per unsuccessful attempt.
// The source ID is the idempotency key. A repeat with another reason conflicts.
func (s *Service) ReplaceAssignment(ctx context.Context, projectID, id, reason string, expected time.Time) (Assignment, error) {
	projectID, id, reason = strings.TrimSpace(projectID), strings.TrimSpace(id), strings.TrimSpace(reason)
	if projectID == "" || id == "" || reason == "" || expected.IsZero() {
		return Assignment{}, errors.Join(ErrInvalid, errors.New("project, assignment, reason and expected_updated_at are required"))
	}
	prev, err := s.GetAssignment(ctx, projectID, id)
	if err != nil {
		return Assignment{}, err
	}
	if prev.Status != AssignmentFailed && prev.Status != AssignmentCancelled || !expected.Equal(prev.UpdatedAt) {
		return Assignment{}, ErrConflict
	}
	now := s.now()
	next := Assignment{
		ProjectID:            projectID,
		ID:                   newID("asgn"),
		WorkItemID:           prev.WorkItemID,
		RoleID:               prev.RoleID,
		RootID:               prev.RootID,
		DesiredAgent:         prev.DesiredAgent,
		ExecutionMode:        prev.ExecutionMode,
		Status:               AssignmentQueued,
		ReplacesAssignmentID: id,
		ReplacementReason:    reason,
		CreatedAt:            now,
		UpdatedAt:            now,
	}
	return s.store.ReplaceAssignment(ctx, next, expected)
}

func ValidReplacement(prev, next Assignment, expected time.Time) bool {
	return (prev.Status == AssignmentFailed || prev.Status == AssignmentCancelled) && prev.UpdatedAt.Equal(expected) && prev.ProjectID == next.ProjectID && prev.WorkItemID == next.WorkItemID && prev.ID == next.ReplacesAssignmentID && prev.ID != next.ID && strings.TrimSpace(next.ReplacementReason) != ""
}

func validateReplacements(all []Assignment) error {
	type key struct{ project, id string }
	index := map[key]Assignment{}
	for _, a := range all {
		if _, dup := index[key{a.ProjectID, a.ID}]; dup {
			return ErrInvalid
		}
		index[key{a.ProjectID, a.ID}] = a
	}
	links := map[key]key{}
	for _, a := range all {
		if a.ReplacesAssignmentID == "" {
			if a.ReplacementReason != "" {
				return ErrInvalid
			}
			continue
		}
		parent := key{a.ProjectID, a.ReplacesAssignmentID}
		prev, ok := index[parent]
		if !ok || !ValidReplacement(prev, a, prev.UpdatedAt) {
			return ErrInvalid
		}
		if _, dup := links[parent]; dup {
			return ErrInvalid
		}
		links[parent] = key{a.ProjectID, a.ID}
	}
	// Each assignment can have at most one parent and one successor.
	seen := map[key]key{}
	for start := range links {
		k := start
		for {
			if from, ok := seen[k]; ok {
				if from == start {
					return ErrInvalid
				}
				break
			}
			seen[k] = start
			next, ok := links[k]
			if !ok {
				break
			}
			k = next
		}
	}
	return nil
}

// CurrentAssignments omits superseded attempts from attention and closeout.
// Assignment history and evidence still refer to the original records.
func CurrentAssignments(items []Assignment) []Assignment {
	replaced := map[string]bool{}
	for _, a := range items {
		if a.ReplacesAssignmentID != "" {
			replaced[a.ReplacesAssignmentID] = true
		}
	}
	if len(replaced) == 0 {
		return items
	}
	var out []Assignment
	for _, a := range items {
		if !replaced[a.ID] {
			out = append(out, a)
		}
	}
	return out
}

func (s *MemoryStore) ReplaceAssignment(ctx context.Context, next Assignment, expected time.Time) (Assignment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	items := s.assignments[next.ProjectID]
	prev, ok := items[next.ReplacesAssignmentID]
	if !ok {
		return Assignment{}, ErrNotFound
	}
	if !ValidReplacement(prev, next, expected) {
		return Assignment{}, ErrConflict
	}
	for _, a := range items {
		if a.ReplacesAssignmentID == prev.ID {
			if a.ReplacementReason != next.ReplacementReason {
				return Assignment{}, ErrConflict
			}
			return cloneAssignment(a), nil
		}
	}
	if workItemClosed(s.workItems[next.ProjectID][prev.WorkItemID].Status) {
		return Assignment{}, ErrConflict
	}
	if _, ok := s.roles[next.ProjectID][prev.RoleID]; !ok {
		return Assignment{}, ErrNotFound
	}
	if _, ok := items[next.ID]; ok {
		return Assignment{}, ErrDuplicate
	}
	items[next.ID] = cloneAssignment(next)
	return cloneAssignment(next), nil
}

func CheckCloseout(current WorkItem, assignments []Assignment, evidence []Evidence, reviews []Review, handoffs []Handoff) error {
	// A metadata-only edit of completed work still requires the store's
	// revision check, but does not repeat the closeout transition.
	if current.Status == WorkStatusDone {
		return nil
	}
	if workItemClosed(current.Status) {
		return ErrConflict
	}
	ready := EvaluateWorkItemCloseoutReadiness(current, assignments, evidence, reviews, handoffs)
	if !ready.Ready {
		return errors.Join(ErrConflict, errors.New(strings.Join(ready.Blockers, ", ")))
	}
	return nil
}

func (s *MemoryStore) CloseWorkItem(ctx context.Context, item WorkItem, expected time.Time) (WorkItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, id := item.ProjectID, item.ID
	current, ok := s.workItems[p][id]
	if !ok {
		return WorkItem{}, ErrNotFound
	}
	if !current.UpdatedAt.Equal(expected) {
		return WorkItem{}, ErrConflict
	}
	var assignments []Assignment
	var evidence []Evidence
	var reviews []Review
	var handoffs []Handoff
	for _, a := range s.assignments[p] {
		if a.WorkItemID == id {
			assignments = append(assignments, a)
		}
	}
	for _, e := range s.evidence[p] {
		if e.WorkItemID == id {
			evidence = append(evidence, e)
		}
	}
	for _, r := range s.reviews[p] {
		if r.WorkItemID == id {
			reviews = append(reviews, r)
		}
	}
	for _, h := range s.handoffs[p] {
		if h.WorkItemID == id {
			handoffs = append(handoffs, h)
		}
	}
	if err := CheckCloseout(current, assignments, evidence, reviews, handoffs); err != nil {
		return WorkItem{}, err
	}
	s.workItems[p][id] = item
	return item, nil
}
