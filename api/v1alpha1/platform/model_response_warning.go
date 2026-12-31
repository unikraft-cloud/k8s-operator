// This file is auto-generated. DO NOT EDIT.
// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2025, Unikraft GmbH.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

// +k8s:deepcopy-gen=package
package platform

// A warning about an API request, such as the use of a deprecated field.
type ResponseWarning struct {
	// The type of the warning. Not set for a generic warning.
	Type *ResponseWarningType `json:"type,omitempty"`
	// The description of the warning.
	Message string `json:"message"`
}
