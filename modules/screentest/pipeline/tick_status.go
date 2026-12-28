// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package pipeline

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// TickState is empty for a pipeline nothing schedules
type TickState string

const (
	TickStateOK     TickState = "OK"
	TickStateFailed TickState = "FAILED"
	TickStatePaused TickState = "PAUSED"
)

// TickStatus has no state or times until the check has judged the pipeline
type TickStatus struct {
	Scope     PipelineScope
	Name      string
	State     TickState
	Reason    string
	Since     *time.Time
	CheckedAt *time.Time
}

func ListTickStatuses(ctx context.Context, db pgConn) ([]TickStatus, error) {
	tenantUUID, err := resolveTenantFromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("list pipeline tick statuses: %w", err)
	}
	rows, err := db.Query(ctx, `
		SELECT script_name, entrypoint_name, name, COALESCE(tick_state, ''), COALESCE(tick_state_reason, ''),
		       tick_state_since, tick_checked_at
		FROM screentest_pipelines
		WHERE tenant_uuid = @tenant_uuid
		ORDER BY name`,
		pgx.NamedArgs{"tenant_uuid": tenantUUID})
	if err != nil {
		return nil, fmt.Errorf("list pipeline tick statuses: %w", err)
	}
	statuses, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (TickStatus, error) {
		var s TickStatus
		return s, row.Scan(&s.Scope.ScriptName, &s.Scope.EntrypointName, &s.Name, &s.State, &s.Reason, &s.Since, &s.CheckedAt)
	})
	if err != nil {
		return nil, fmt.Errorf("list pipeline tick statuses: %w", err)
	}
	return statuses, nil
}

// RecordTickState leaves updated_at alone, since that column dates the registration
func RecordTickState(ctx context.Context, db pgConn, scope PipelineScope, state TickState, reason string) error {
	tenantUUID, err := resolveTenantFromContext(ctx)
	if err != nil {
		return fmt.Errorf("record pipeline %s/%s tick state: %w", scope.ScriptName, scope.EntrypointName, err)
	}
	if _, err = db.Exec(ctx, `
		UPDATE screentest_pipelines
		SET tick_state = @state,
		    tick_state_reason = @reason,
		    tick_state_since = CASE WHEN tick_state IS DISTINCT FROM @state THEN NOW() ELSE tick_state_since END,
		    tick_checked_at = NOW()
		WHERE tenant_uuid = @tenant_uuid AND script_name = @script_name AND entrypoint_name = @entrypoint_name`,
		pgx.NamedArgs{
			"tenant_uuid": tenantUUID, "script_name": scope.ScriptName, "entrypoint_name": scope.EntrypointName,
			"state": string(state), "reason": reason,
		}); err != nil {
		return fmt.Errorf("record pipeline %s/%s tick state: %w", scope.ScriptName, scope.EntrypointName, err)
	}
	return nil
}

func ClearTickState(ctx context.Context, db pgConn, scope PipelineScope) error {
	tenantUUID, err := resolveTenantFromContext(ctx)
	if err != nil {
		return fmt.Errorf("clear pipeline %s/%s tick state: %w", scope.ScriptName, scope.EntrypointName, err)
	}
	if _, err = db.Exec(ctx, `
		UPDATE screentest_pipelines
		SET tick_state = NULL, tick_state_reason = NULL, tick_state_since = NULL, tick_checked_at = NULL
		WHERE tenant_uuid = @tenant_uuid AND script_name = @script_name AND entrypoint_name = @entrypoint_name
		  AND tick_state IS NOT NULL`,
		pgx.NamedArgs{"tenant_uuid": tenantUUID, "script_name": scope.ScriptName, "entrypoint_name": scope.EntrypointName}); err != nil {
		return fmt.Errorf("clear pipeline %s/%s tick state: %w", scope.ScriptName, scope.EntrypointName, err)
	}
	return nil
}
