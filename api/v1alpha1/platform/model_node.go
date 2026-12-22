// This file is auto-generated. DO NOT EDIT.
// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2025, Unikraft GmbH.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

// +k8s:deepcopy-gen=package
package platform

// A node of a metro that spans multiple nodes.
type Node struct {
	// The name of the node.
	Name string `json:"name"`
	// The state of the node.
	State NodeState `json:"state"`
}
