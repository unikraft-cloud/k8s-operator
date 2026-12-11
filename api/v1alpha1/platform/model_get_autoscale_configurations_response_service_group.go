// This file is auto-generated. DO NOT EDIT.
// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2025, Unikraft GmbH.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

// +k8s:deepcopy-gen=package
package platform

// Per-item result for a get autoscale configurations operation. The
// configuration fields are present whenever the service group has an autoscale
// configuration, whether it is enabled or not. A service group without one has
// the status `unconfigured` and carries only its `uuid` and `name`.
type GetAutoscaleConfigurationsResponseServiceGroup struct {
	// The UUID of the resource.
	Uuid string `json:"uuid"`
	// The human-readable name of the resource.
	Name string `json:"name"`
	// The name of the node the resource is placed on. Only present on metros
	// that span multiple nodes.
	Node *string `json:"node,omitempty"`
	// If the autoscale configuration is enabled.
	Enabled *bool `json:"enabled,omitempty"`
	// The minimum number of instances to keep running.
	MinSize *int64 `json:"min_size,omitempty"`
	// The maximum number of instances to keep running.
	MaxSize *int64 `json:"max_size,omitempty"`
	// The warmup time in milliseconds for new instances.
	WarmupTimeMs *int64 `json:"warmup_time_ms,omitempty"`
	// The cooldown time in milliseconds for the autoscale configuration.
	CooldownTimeMs *int64 `json:"cooldown_time_ms,omitempty"`
	// The fraction of `max_size` at which the service group counts as near its
	// maximum. A value of 0 means it is disabled.
	HighWatermark *float64 `json:"high_watermark,omitempty"`
	// The instance template used for the autoscale configuration. Omitted if
	// the template no longer exists.
	Template *ServiceGroupTemplate `json:"template,omitempty"`
	// The policies applied to the autoscale configuration.
	Policies []AutoscalePolicy `json:"policies,omitempty"`
	// An optional message providing additional information about the status.
	Message *string `json:"message,omitempty"`
	// An optional error code providing additional information about the status.
	Error *int32 `json:"error,omitempty"`
	// The status of the response: `unconfigured` if the service group has no
	// autoscale configuration.
	Status GetAutoscaleConfigurationsResponseServiceGroupStatus `json:"status"`
}
