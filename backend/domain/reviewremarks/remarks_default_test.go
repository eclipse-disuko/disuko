// SPDX-FileCopyrightText: 2025 Mercedes-Benz Group AG and Mercedes-Benz AG
//
// SPDX-License-Identifier: Apache-2.0

package reviewremarks

import (
	"testing"
	"time"
)

func TestFindLatestMatchingRemark(t *testing.T) {
	t1 := mustTime("2026-10-01T10:00:00Z")
	t2 := mustTime("2026-10-02T10:00:00Z")

	previous := &Remark{
		SBOMId:       "sbom1",
		SBOMUploaded: &t1,
		TemplateKey:  "template",
		Status:       Closed,
		Components:   comps("A", "B"),
	}

	previousCancelled := &Remark{
		SBOMId:       "sbom1",
		SBOMUploaded: &t1,
		TemplateKey:  "template",
		Status:       Cancelled,
		Components:   comps("A", "B"),
	}

	previousCancelled.Created = t1.Add(time.Minute)
	previous.Created = t1.Add(2 * time.Minute)

	currentCancelled := &Remark{
		SBOMId:       "sbom2",
		SBOMUploaded: &t2,
		TemplateKey:  "template",
		Status:       Cancelled,
		Components:   comps("A", "B"),
	}

	currentOtherCancelled := &Remark{
		SBOMId:       "sbom2",
		SBOMUploaded: &t2,
		TemplateKey:  "template",
		Status:       Cancelled,
		Components:   comps("C"),
	}

	newRemark := &Remark{
		SBOMId:       "sbom2",
		SBOMUploaded: &t2,
		TemplateKey:  "template",
		Status:       Open,
		Components:   comps("A", "B"),
	}

	tests := []struct {
		name     string
		existing []*Remark
		want     *Remark
	}{
		{
			"no existing remarks",
			nil,
			nil,
		},
		{
			"matching previous remark",
			[]*Remark{previous},
			previous,
		},
		{
			"cancelled previous remark",
			[]*Remark{previousCancelled},
			nil,
		},
		{
			"cancelled current without history",
			[]*Remark{currentCancelled},
			nil,
		},
		{
			"cancelled current prevents historical fallback",
			[]*Remark{previous, currentCancelled},
			nil,
		},
		{
			"cancelled current with different combination",
			[]*Remark{previous, currentOtherCancelled},
			previous,
		},
		{
			"cancelled and active historical remarks",
			[]*Remark{previousCancelled, previous},
			previous,
		},
		{
			"active and cancelled historical remarks",
			[]*Remark{previous, previousCancelled},
			previous,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FindLatestMatchingRemark(
				tt.existing, newRemark,
			)
			if got != tt.want {
				t.Fatalf(
					"FindLatestMatchingRemark() = %p (%+v), want %p (%+v)",
					got, got, tt.want, tt.want,
				)
			}
		})
	}
}
