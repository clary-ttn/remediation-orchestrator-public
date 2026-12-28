-- SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
-- SPDX-License-Identifier: Apache-2.0

-- A stuck tick cannot report itself, so a separate check records each pipeline's health here.
-- NULL marks a pipeline the check has not judged or does not watch.
ALTER TABLE screentest_pipelines
    ADD COLUMN tick_state TEXT,
    ADD COLUMN tick_state_reason TEXT,
    ADD COLUMN tick_state_since TIMESTAMPTZ,
    ADD COLUMN tick_checked_at TIMESTAMPTZ;

---- create above / drop below ----

ALTER TABLE screentest_pipelines
    DROP COLUMN tick_checked_at,
    DROP COLUMN tick_state_since,
    DROP COLUMN tick_state_reason,
    DROP COLUMN tick_state;
