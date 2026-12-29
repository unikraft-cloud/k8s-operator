// This file is auto-generated. DO NOT EDIT.
// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2025, Unikraft GmbH.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

// +k8s:deepcopy-gen=package
package platform

import (
	"k8s.io/apimachinery/pkg/runtime"
)

// A single update operation to be applied to a volume.
type UpdateVolumesRequestItem struct {
	// The UUID of the resource.
	Uuid *string `json:"uuid,omitempty"`
	// The name of the resource.
	Name *string `json:"name,omitempty"`
	// A client-provided identifier for tracking this operation in the response.
	Id *string `json:"id,omitempty"`
	// The property to modify.
	Prop MutableVolumeProperty `json:"prop"`
	// The operation to perform. Defaults to `set`.
	Op *MutableVolumeOperation `json:"op,omitempty"`
	// The value for the update operation. The type depends on the property and operation:
	// - For "size_mb": integer, the new size in MiB (SET only). Only volumes on a
	// filesystem that the host shares as a directory (such as `virtiofs`) can be
	// resized, and not volumes created with `host_path`. For any other volume
	// (such as `ext4`), the update fails with "Resizing volume not supported".
	// The new size cannot be below the space the volume uses.
	// - For "tags": array of strings
	// - For "quota_policy": VolumeQuotaPolicy enum value ("static", "dynamic") (SET only)
	// - For "delete_lock": boolean (SET only)
	Value *runtime.RawExtension `json:"value,omitempty"`
}
