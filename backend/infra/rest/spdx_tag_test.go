// SPDX-FileCopyrightText: 2025 Mercedes-Benz Group AG and Mercedes-Benz AG
//
// SPDX-License-Identifier: Apache-2.0

package rest

import (
	"net/http"
	"testing"

	"github.com/eclipse-disuko/disuko/domain/oauth"
	"github.com/eclipse-disuko/disuko/domain/project"
	sbomlistdomain "github.com/eclipse-disuko/disuko/domain/project/sbomlist"
	"github.com/eclipse-disuko/disuko/helper/exception"
	"github.com/eclipse-disuko/disuko/helper/message"
	"github.com/eclipse-disuko/disuko/infra/repository/sbomlist"
	"github.com/eclipse-disuko/disuko/logy"
)

type tagTestSbomListRepository struct {
	sbomlist.ISbomListRepository
	list    *sbomlistdomain.SbomList
	updates int
}

func (r *tagTestSbomListRepository) FindByKey(_ *logy.RequestSession, key string, optimized bool) *sbomlistdomain.SbomList {
	if key != "version" || optimized {
		return nil
	}
	return r.list
}

func (r *tagTestSbomListRepository) Update(_ *logy.RequestSession, list *sbomlistdomain.SbomList) {
	r.list = list
	r.updates++
}

func TestUpdateSpdxTag(t *testing.T) {
	tests := []struct {
		name                string
		sbomID              string
		immutable           bool
		canEditImmutableTag bool
		wantDenied          bool
	}{
		{name: "public immutable", sbomID: "sbom", immutable: true, wantDenied: true},
		{name: "public immutable latest", sbomID: "latest", immutable: true, wantDenied: true},
		{name: "public mutable", sbomID: "sbom"},
		{name: "portal user immutable", sbomID: "sbom", immutable: true, wantDenied: true},
		{name: "portal user mutable", sbomID: "latest"},
		{name: "portal privileged immutable", sbomID: "sbom", immutable: true, canEditImmutableTag: true},
		{name: "portal privileged mutable", sbomID: "sbom", canEditImmutableTag: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spdx := &project.SpdxFileBase{Tag: "old", TagImmutable: tt.immutable}
			spdx.Key = "sbom"
			repo := &tagTestSbomListRepository{
				list: &sbomlistdomain.SbomList{SpdxFileHistory: sbomlistdomain.Histories{spdx}},
			}
			handler := &SPDXHandler{SbomListRepository: repo}

			var recovered any
			func() {
				defer func() { recovered = recover() }()
				handler.updateSpdxTag(nil, "new", "version", tt.sbomID, tt.canEditImmutableTag)
			}()

			if tt.wantDenied {
				err, ok := recovered.(exception.Exception)
				if !ok || err.ErrorCode != message.SbomTagImmutable || err.HttpErrorCode != http.StatusExpectationFailed {
					t.Fatalf("expected immutable tag exception, got %#v", recovered)
				}
				if spdx.Tag != "old" || repo.updates != 0 {
					t.Fatalf("denied update changed tag or saved list: tag=%q, updates=%d", spdx.Tag, repo.updates)
				}
			} else {
				if recovered != nil {
					t.Fatalf("unexpected panic: %#v", recovered)
				}
				if spdx.Tag != "new" || repo.updates != 1 {
					t.Fatalf("expected saved tag, got tag=%q, updates=%d", spdx.Tag, repo.updates)
				}
			}
			if spdx.TagImmutable != tt.immutable {
				t.Fatalf("immutable flag changed to %t", spdx.TagImmutable)
			}
		})
	}
}

func TestImmutableTagRoleChecks(t *testing.T) {
	for _, tt := range []struct {
		name    string
		groups  []string
		allowed bool
	}{
		{name: "domain admin", groups: []string{oauth.UserDomainAdmin}, allowed: true},
		{name: "foss office", groups: []string{oauth.UserFOSSOffice}, allowed: true},
		{name: "application admin", groups: []string{oauth.UserApplicationAdmin}},
		{name: "project owner", groups: []string{string(project.OWNER)}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			rights := &oauth.AccessAndRolesRights{Groups: tt.groups}
			if got := canEditImmutableSbomTag(rights); got != tt.allowed {
				t.Fatalf("role permission = %t, want %t", got, tt.allowed)
			}
		})
	}
}
