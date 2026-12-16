// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

// This file defines the phase vocabulary shared by every pipeline: the levels a
// phase groups nodes by, and the canonical form of a phase name. A pipeline's
// phases themselves come from its registered spec
package pipeline

import (
	"strings"
)

// ScopeLevel is the unit a phase groups nodes by. It determines the scope level a
// threshold override is filed at, and the level a rollup reports.
type ScopeLevel string

const (
	ScopeLevelRack   ScopeLevel = "rack"
	ScopeLevelDomain ScopeLevel = "domain"
)

// NormalizePhaseToken canonicalizes a phase name arriving from outside Go -- a
// Starlark argument, a query parameter, a stored row. It deliberately does not
// consult the registry (normalized at the boundary, validated in the store once
// scope is known).
func NormalizePhaseToken(raw string) PhaseType {
	return PhaseType(strings.ToUpper(strings.TrimSpace(raw)))
}
