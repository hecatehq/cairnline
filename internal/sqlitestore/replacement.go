package sqlitestore

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/hecatehq/cairnline/internal/core"
)

type execContext interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}
type queryContext interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func listRows[T any](ctx context.Context, db queryContext, query string, scan func(scanner) (T, error), args ...any) ([]T, error) {
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []T
	for rows.Next() {
		item, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *Store) CloseWorkItem(ctx context.Context, item core.WorkItem, expected time.Time) (core.WorkItem, error) {
	tx, err := s.beginImmediateTransition(ctx)
	if err != nil {
		return core.WorkItem{}, err
	}
	defer tx.Rollback()
	p, id := item.ProjectID, item.ID
	current := core.WorkItem{ProjectID: p, ID: id}
	if err := tx.QueryRowContext(ctx, `SELECT status FROM work_items WHERE project_id=? AND id=? AND updated_at=?`, p, id, encodeTime(expected)).Scan(&current.Status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return core.WorkItem{}, core.ErrConflict
		}
		return core.WorkItem{}, err
	}
	assignments, err := listRows(ctx, tx.conn, assignmentSelectSQL+` WHERE project_id=? AND work_item_id=?`, scanAssignment, p, id)
	if err != nil {
		return core.WorkItem{}, err
	}
	evidence, err := listRows(ctx, tx.conn, evidenceForWorkSQL, scanEvidence, p, id)
	if err != nil {
		return core.WorkItem{}, err
	}
	reviews, err := listRows(ctx, tx.conn, reviewForWorkSQL, scanReview, p, id)
	if err != nil {
		return core.WorkItem{}, err
	}
	handoffs, err := listRows(ctx, tx.conn, handoffForWorkSQL, scanHandoff, p, id)
	if err != nil {
		return core.WorkItem{}, err
	}
	if err := core.CheckCloseout(current, assignments, evidence, reviews, handoffs); err != nil {
		return core.WorkItem{}, err
	}
	if _, err = updateWorkItem(ctx, tx.conn, item); err != nil {
		return core.WorkItem{}, err
	}
	return item, tx.Commit()
}

func (s *Store) ReplaceAssignment(ctx context.Context, next core.Assignment, expected time.Time) (core.Assignment, error) {
	tx, prev, err := s.beginAssignmentTransition(ctx, next.ProjectID, next.ReplacesAssignmentID)
	if err != nil {
		return core.Assignment{}, err
	}
	defer tx.Rollback()
	if !core.ValidReplacement(prev, next, expected) {
		return core.Assignment{}, core.ErrConflict
	}
	existing, err := scanAssignment(tx.QueryRowContext(ctx, assignmentSelectSQL+` WHERE project_id=? AND replaces_assignment_id=?`, prev.ProjectID, prev.ID))
	if err == nil {
		if existing.ReplacementReason != next.ReplacementReason {
			return core.Assignment{}, core.ErrConflict
		}
		return existing, nil
	}
	if !errors.Is(err, core.ErrNotFound) {
		return core.Assignment{}, err
	}
	var status string
	if err := tx.QueryRowContext(ctx, `SELECT status FROM work_items WHERE project_id=? AND id=?`, prev.ProjectID, prev.WorkItemID).Scan(&status); err != nil {
		return core.Assignment{}, mapSQLiteReadError(err)
	}
	if status == core.WorkStatusDone || status == "cancelled" {
		return core.Assignment{}, core.ErrConflict
	}
	var role string
	if err := tx.QueryRowContext(ctx, `SELECT id FROM roles WHERE project_id=? AND id=?`, prev.ProjectID, prev.RoleID).Scan(&role); err != nil {
		return core.Assignment{}, mapSQLiteReadError(err)
	}
	if _, err = createAssignment(ctx, tx.conn, next); err != nil {
		return core.Assignment{}, err
	}
	return next, tx.Commit()
}
