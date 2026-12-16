// SPDX-FileCopyrightText: 2025 Mercedes-Benz Group AG and Mercedes-Benz AG
//
// SPDX-License-Identifier: Apache-2.0

package approval

import (
	"testing"

	"github.com/eclipse-disuko/disuko/domain"
	"github.com/stretchr/testify/assert"
)

func newTestList() *ApprovalList {
	return &ApprovalList{
		Approvals: []Approval{
			{ChildEntity: domain.ChildEntity{Key: "internal"}, Type: TypeInternal, IsCurrent: true},
			{ChildEntity: domain.ChildEntity{Key: "external"}, Type: TypeExternal},
		},
	}
}

func TestToggleCurrentAllowsOnlyOneCurrentApproval(t *testing.T) {
	list := newTestList()

	list.ToggleCurrent(&list.Approvals[1])

	assert.True(t, list.Approvals[1].IsCurrent)
	assert.False(t, list.Approvals[0].IsCurrent)
}

func TestToggleCurrentCanClearCurrentApproval(t *testing.T) {
	list := newTestList()

	list.ToggleCurrent(&list.Approvals[0])

	assert.False(t, list.Approvals[0].IsCurrent)
	assert.False(t, list.Approvals[1].IsCurrent)
}

func TestCanBeCurrent(t *testing.T) {
	assert.True(t, (&Approval{Type: TypeInternal}).CanBeCurrent())
	assert.True(t, (&Approval{Type: TypeExternal}).CanBeCurrent())
	assert.False(t, (&Approval{Type: TypePlausibility}).CanBeCurrent())
}
