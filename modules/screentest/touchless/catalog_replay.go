// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

// This file holds the static pipeline catalog check that ticks recorded before
// pipeline registration still replay. It is the one file in the package exempt
// from the deprecation check, so a new catalog read elsewhere fails the build;
// delete it with the registration gate's old branch
package touchless

import (
	"fmt"
	"slices"

	"github.com/dsx-ai-factory/remediation-orchestrator/modules/screentest/pipeline"
)

// validatePhasesForScope is the catalog check a tick recorded before
// registration ran: it refused a spec phase the running scope's catalog entry
// does not list, and a rack-level phase judged by another unit
func validatePhasesForScope(spec *pipelineSpec, scope pipeline.ResolvedScope) error {
	registered, err := pipeline.RegisteredPhases(scope.Scope())
	if err != nil {
		return err
	}
	for _, phase := range spec.Phases {
		i := slices.IndexFunc(registered, func(r pipeline.RegisteredPhase) bool { return r.Name == phase.Name })
		if i < 0 {
			return fmt.Errorf("phase %q is not registered for pipeline scope %s/%s",
				phase.Name, scope.Scope().ScriptName, scope.Scope().EntrypointName)
		}
		level := registered[i].ScopeLevel
		if level == pipeline.ScopeLevelRack && phase.GroupingUnit != groupingUnitRack {
			return fmt.Errorf("phase %q is registered at the %s level and must declare grouping.unit %s, got %s", phase.Name, level, groupingUnitRack, phase.GroupingUnit)
		}
	}
	return nil
}
