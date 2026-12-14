// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

// This file holds the static pipeline catalog checks that bindings recorded
// before their registry gates still replay. It is the one file in the package
// exempt from the deprecation check, so a new catalog read elsewhere fails the
// build; delete it with the gates' old branches
package screentest

import (
	"fmt"
	"strings"

	"github.com/dsx-ai-factory/remediation-orchestrator/modules/screentest/pipeline"
)

// catalogE2ETouchlessPipelineScope is the entrypoint check an e2e binding ran
// before e2eTouchlessScopeFromRegistryChangeID
func catalogE2ETouchlessPipelineScope(scope pipeline.PipelineScope) error {
	if pipeline.IsRegisteredPipelineScope(scope) {
		return nil
	}
	names := make([]string, 0, 2)
	for _, registered := range pipeline.RegisteredPipelines() {
		if registered.Scope.ScriptName == pipeline.TouchlessPipelineScriptName {
			names = append(names, registered.Scope.EntrypointName)
		}
	}
	return fmt.Errorf(
		"unknown pipeline entrypoint %q; valid entrypoints: %s",
		scope.EntrypointName,
		strings.Join(names, ", "),
	)
}

// catalogResetScopeIsRegistered is the registered-scope check a reset binding
// ran before resetScopeFromRegistryChangeID
func catalogResetScopeIsRegistered(scope pipeline.PipelineScope) bool {
	return pipeline.IsRegisteredPipelineScope(scope)
}
