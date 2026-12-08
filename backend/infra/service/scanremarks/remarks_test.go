// SPDX-FileCopyrightText: 2026 Mercedes-Benz Group AG and Mercedes-Benz AG
//
// SPDX-License-Identifier: Apache-2.0

package scanremarks

import (
	"testing"

	"github.com/eclipse-disuko/disuko/domain/label"
	"github.com/eclipse-disuko/disuko/domain/project"
	"github.com/eclipse-disuko/disuko/domain/project/components"
	"github.com/eclipse-disuko/disuko/helper/message"
	"github.com/eclipse-disuko/disuko/infra/repository/labels"
	"github.com/eclipse-disuko/disuko/logy"
)

type policyLabelRepo struct {
	labels.ILabelRepository
	byKey map[string]*label.Label
}

func (r policyLabelRepo) FindByKey(_ *logy.RequestSession, key string, _ bool) *label.Label {
	return r.byKey[key]
}

func (r policyLabelRepo) FindByNameAndType(_ *logy.RequestSession, name string, labelType label.LabelType) *label.Label {
	for _, l := range r.byKey {
		if l.Name == name && l.Type == labelType {
			return l
		}
	}
	return nil
}

func TestMissingCopyrightRemarkSeverity(t *testing.T) {
	tests := []struct {
		name       string
		labels     []string
		copyright  string
		wantStatus string
	}{
		{name: "vehicle onboard", labels: []string{label.VEHICLE_PLATFORM, label.ONBOARD}, wantStatus: project.PROBLEM},
		{name: "vehicle without onboard", labels: []string{label.VEHICLE_PLATFORM}, wantStatus: project.WARNING},
		{name: "customer with NOASSERTION copyright", labels: []string{label.CUSTOMER_USERS}, copyright: "NOASSERTION", wantStatus: project.PROBLEM},
		{name: "other platform", labels: []string{label.OTHER_PLATFORM}, wantStatus: project.PROBLEM},
		{name: "enterprise company", labels: []string{label.ENTERPRISE_PLATFORM, label.COMPANY_USERS}, wantStatus: project.INFORMATION},
		{name: "company without enterprise", labels: []string{label.COMPANY_USERS}, wantStatus: project.WARNING},
		{name: "legacy external", labels: []string{label.EXTERNAL_USERS}, wantStatus: project.WARNING},
		{name: "legacy entity", labels: []string{label.ENTERPRISE_PLATFORM, label.ENTITY_USERS}, wantStatus: project.WARNING},
		{name: "legacy group", labels: []string{label.ENTERPRISE_PLATFORM, label.GROUP_USERS}, wantStatus: project.WARNING},
		{name: "customer overrides information", labels: []string{label.ENTERPRISE_PLATFORM, label.COMPANY_USERS, label.CUSTOMER_USERS}, wantStatus: project.PROBLEM},
		{name: "copyright present", labels: []string{label.CUSTOMER_USERS}, copyright: "Copyright 2026 Example"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := project.CreateNewProject(project.ProjectRequestDto{})
			repo := policyLabelRepo{byKey: make(map[string]*label.Label)}
			for _, name := range tt.labels {
				key := "policy:" + name
				p.PolicyLabels = append(p.PolicyLabels, key)
				repo.byKey[key] = &label.Label{Name: name, Type: label.POLICY}
			}
			s := Service{LabelsRepo: repo}
			eval := &components.EvaluationResult{Results: []components.ComponentResult{
				{Component: &components.ComponentInfo{Name: "example", Version: "1.0", Type: components.PACKAGE, CopyrightText: tt.copyright}},
			}}

			var got []project.ScanRemarkStatus
			for _, remark := range s.GetRemarks(nil, p, &project.MetaInfo{}, eval) {
				if remark.RemarkKey == message.SrMissingCopyrightText {
					got = append(got, remark.Status)
				}
			}
			if tt.wantStatus == "" {
				if len(got) != 0 {
					t.Fatalf("got missing copyright remark statuses %v, want none", got)
				}
			} else if len(got) != 1 || got[0] != project.ScanRemarkStatus(tt.wantStatus) {
				t.Fatalf("got missing copyright remark statuses %v, want [%s]", got, tt.wantStatus)
			}
		})
	}
}
