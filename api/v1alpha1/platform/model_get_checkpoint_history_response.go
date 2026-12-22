// This file is auto-generated. DO NOT EDIT.
// SPDX-License-Identifier: BSD-3-Clause
// Copyright (c) 2025, Unikraft GmbH.
// Licensed under the BSD-3-Clause License (the "License").
// You may not use this file except in compliance with the License.

// +k8s:deepcopy-gen=package
package platform

// The response message for getting the checkpoint history of one or more
// instance(s) given their UUID(s) or name(s).
type GetCheckpointHistoryResponse struct {
	// The status of the response.
	Status ResponseStatus `json:"status"`
	// An optional message providing additional information about the status.
	Message *string `json:"message,omitempty"`
	// The response data for this request.
	Data *GetCheckpointHistoryResponseData `json:"data,omitempty"`
	// A list of errors which may have occurred during the request.
	Errors []ResponseError `json:"errors,omitempty"`
	// A list of warnings about the request, set also on failed requests.
	Warnings []ResponseWarning `json:"warnings,omitempty"`
	// The operation time in microseconds.
	OpTimeUs *uint64 `json:"op_time_us,omitempty"`
}
