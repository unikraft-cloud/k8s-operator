// This file is auto-generated. DO NOT EDIT.
// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2025, Unikraft GmbH.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

// +k8s:deepcopy-gen=package
package platform

// The type of an autoscale policy.
// +kubebuilder:validation:Enum="step";"on_demand";"idle";"create"
type AutoscalePolicyType string

const (
	AutoscalePolicyTypeStep     AutoscalePolicyType = "step"
	AutoscalePolicyTypeOnDemand AutoscalePolicyType = "on_demand"
	AutoscalePolicyTypeIdle     AutoscalePolicyType = "idle"
	AutoscalePolicyTypeCreate   AutoscalePolicyType = "create"
)
