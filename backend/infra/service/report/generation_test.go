// SPDX-FileCopyrightText: 2025 Mercedes-Benz Group AG and Mercedes-Benz AG
//
// SPDX-License-Identifier: Apache-2.0

package report

import (
	"testing"
	"time"

	"github.com/eclipse-disuko/disuko/domain"
	"github.com/eclipse-disuko/disuko/domain/approval"
	"github.com/stretchr/testify/assert"
)

func testApproval(key string, t approval.ApprovalType, current bool, updated time.Time) approval.Approval {
	return approval.Approval{
		ChildEntity: domain.ChildEntity{Key: key, Updated: updated},
		Type:        t,
		IsCurrent:   current,
	}
}

func TestSelectLatestApprovals(t *testing.T) {
	now := time.Now()

	t.Run("falls back to last entry of each type without current", func(t *testing.T) {
		list := []approval.Approval{
			testApproval("i1", approval.TypeInternal, false, now),
			testApproval("i2", approval.TypeInternal, false, now),
			testApproval("e1", approval.TypeExternal, false, now),
		}
		internal, external := selectLatestApprovals(list)
		assert.Equal(t, "i2", internal.Key)
		assert.Equal(t, "e1", external.Key)
	})

	t.Run("current internal excludes external", func(t *testing.T) {
		list := []approval.Approval{
			testApproval("i1", approval.TypeInternal, true, now),
			testApproval("i2", approval.TypeInternal, false, now),
			testApproval("e1", approval.TypeExternal, false, now),
		}
		internal, external := selectLatestApprovals(list)
		assert.Equal(t, "i1", internal.Key)
		assert.Nil(t, external)
	})

	t.Run("current external excludes internal", func(t *testing.T) {
		list := []approval.Approval{
			testApproval("i1", approval.TypeInternal, false, now),
			testApproval("e1", approval.TypeExternal, true, now),
			testApproval("e2", approval.TypeExternal, false, now),
		}
		internal, external := selectLatestApprovals(list)
		assert.Nil(t, internal)
		assert.Equal(t, "e1", external.Key)
	})

	t.Run("legacy data with two current picks most recently updated", func(t *testing.T) {
		list := []approval.Approval{
			testApproval("i1", approval.TypeInternal, true, now.Add(-time.Hour)),
			testApproval("e1", approval.TypeExternal, true, now),
		}
		internal, external := selectLatestApprovals(list)
		assert.Nil(t, internal)
		assert.Equal(t, "e1", external.Key)
	})
}
