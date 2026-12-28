// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package screentest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"

	"github.com/dsx-ai-factory/remediation-orchestrator/modules/screentest/pipeline"
	"github.com/dsx-ai-factory/remediation-orchestrator/modules/screentest/touchless"
	"github.com/dsx-ai-factory/remediation-orchestrator/sdk/temporalutil"
	"github.com/dsx-ai-factory/remediation-orchestrator/sdk/worker"
)

func (m *Module) registerTickCheck(w worker.Worker) {
	// the next scheduled run is the retry, and a long one would hold it back
	check := temporalutil.RegisterActivity(w, "touchless", "check_ticks", m.checkTicks,
		temporalutil.Timeout{StartToClose: time.Minute, ScheduleToClose: time.Minute},
		temporalutil.WithActivityRetryPolicy(&temporal.RetryPolicy{MaximumAttempts: 1}))
	w.RegisterWorkflow(touchless.TickCheckWorkflowName, func(ctx workflow.Context) error {
		_, err := check(ctx, struct{}{}).Get(ctx)
		return err
	})
}

func (m *Module) checkTicks(ctx context.Context, _ struct{}) (*struct{}, error) {
	statuses, err := pipeline.ListTickStatuses(ctx, m.pool)
	if err != nil {
		return nil, err
	}
	var errs []error
	for _, stored := range statuses {
		if err := m.checkPipelineTicks(ctx, stored); err != nil {
			errs = append(errs, fmt.Errorf("check ticks of pipeline %s: %w", stored.Name, err))
		}
	}
	return &struct{}{}, errors.Join(errs...)
}

func (m *Module) checkPipelineTicks(ctx context.Context, stored pipeline.TickStatus) error {
	facts, err := readTickFacts(ctx, activity.GetClient(ctx), stored.Scope)
	if err != nil {
		return err
	}
	state, reason := touchless.JudgeTicks(facts)
	if state == "" {
		return pipeline.ClearTickState(ctx, m.pool, stored.Scope)
	}
	turnedFailed := state == pipeline.TickStateFailed && stored.State != pipeline.TickStateFailed
	recovered := state == pipeline.TickStateOK && stored.State == pipeline.TickStateFailed
	if m.slackDirectSender != nil && (turnedFailed || recovered) {
		if err := m.postTickState(ctx, stored, state, reason); err != nil {
			// storing the new state would lose the notice, so the next run must still see the old one
			m.logger.ErrorContext(ctx, "failed to post pipeline tick state", "pipeline", stored.Name, "state", state, "error", err)
			return nil
		}
	}
	return pipeline.RecordTickState(ctx, m.pool, stored.Scope, state, reason)
}

func (m *Module) postTickState(ctx context.Context, stored pipeline.TickStatus, state pipeline.TickState, reason string) error {
	encoded, err := pipeline.ReadRegisteredSpec(ctx, m.pool, stored.Scope)
	if err != nil {
		return err
	}
	var spec struct {
		Bindings struct {
			NotificationChannel string `json:"notification_channel"`
		} `json:"bindings"`
	}
	if err := json.Unmarshal(encoded, &spec); err != nil {
		return fmt.Errorf("decode notification channel: %w", err)
	}
	channel := strings.TrimSpace(spec.Bindings.NotificationChannel)
	if channel == "" {
		return errors.New("registered spec declares no notification channel")
	}
	return m.postPipelineNotification(ctx, sendPipelineNotificationArgs{
		Channel:        channel,
		Status:         string(state),
		ScriptName:     stored.Scope.ScriptName,
		EntrypointName: stored.Scope.EntrypointName,
		Condition:      "scheduled ticks",
		Reason:         reason,
	}, stored.Name)
}
