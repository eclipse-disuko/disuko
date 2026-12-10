// SPDX-FileCopyrightText: 2025 Mercedes-Benz Group AG and Mercedes-Benz AG
//
// SPDX-License-Identifier: Apache-2.0

package project

import "github.com/eclipse-disuko/disuko/domain/approval"

type SbomStatusInternalResponseDto struct {
	OverallReviewAudited bool               `json:"overallReviewAudited"`
	FossDdStatus         approval.StateInfo `json:"fossDdStatus"`
}
