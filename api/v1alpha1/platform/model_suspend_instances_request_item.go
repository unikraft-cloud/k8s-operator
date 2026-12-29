// This file is auto-generated. DO NOT EDIT.
// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2025, Unikraft GmbH.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

// +k8s:deepcopy-gen=package
package platform

// A single request item to suspend an instance.
type SuspendInstancesRequestItem struct {
	// The UUID of the resource.
	Uuid *string `json:"uuid,omitempty"`
	// The name of the resource.
	Name *string `json:"name,omitempty"`
	// Timeout for draining connections in milliseconds. No draining
	// will occur if set to 0. Use -1 for the largest possible value;
	// values below -1 are rejected.
	DrainTimeoutMs *int64 `json:"drain_timeout_ms,omitempty"`
}
