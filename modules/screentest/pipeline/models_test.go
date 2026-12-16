// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package pipeline

import (
	"testing"
)

func TestPhaseTypeValidIsTokenWellFormednessOnly(t *testing.T) {
	tests := []struct {
		name  string
		phase PhaseType
		want  bool
	}{
		{"registered non-enum phase", PhaseFastInDomain, true},
		{"empty string", PhaseType(""), false},
		{"lowercase token", PhaseType("fast_in_domain"), false},
		{"token with space", PhaseType("FAST IN DOMAIN"), false},
		{"well-formed unregistered token", PhaseType("SOME_FUTURE_PHASE"), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.phase.Valid(); got != tt.want {
				t.Errorf("PhaseType(%q).Valid() = %v, want %v", tt.phase, got, tt.want)
			}
		})
	}
}
