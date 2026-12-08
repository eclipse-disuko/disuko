// SPDX-FileCopyrightText: 2025 Mercedes-Benz Group AG and Mercedes-Benz AG
//
// SPDX-License-Identifier: Apache-2.0

package rest

import (
	"net/http"
	"net/url"
	"slices"

	"github.com/eclipse-disuko/disuko/domain/approval"
	"github.com/eclipse-disuko/disuko/domain/overallreview"
	"github.com/eclipse-disuko/disuko/domain/project"
	"github.com/eclipse-disuko/disuko/helper/exception"
	"github.com/eclipse-disuko/disuko/helper/message"
	"github.com/eclipse-disuko/disuko/helper/roles"
	"github.com/eclipse-disuko/disuko/helper/validation"
	"github.com/eclipse-disuko/disuko/logy"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
)

func (projectHandler *ProjectHandler) GetSbomStatusInternal(w http.ResponseWriter, r *http.Request) {
	requestSession := logy.GetRequestSession(r)

	user := extractPATUser(r.Context())
	if user == nil || !slices.Contains(user.Roles, roles.ProjectAnalyst) {
		exception.ThrowExceptionSendDeniedResponse()
	}

	sbomUuid := extractSbomUuidFromRequest(r)

	sbomList, spdxFile := projectHandler.SbomListRepository.FindBySbomUuid(requestSession, sbomUuid)
	if sbomList == nil || spdxFile == nil {
		exception.ThrowExceptionClient404Message(message.GetI18N(message.SbomNotFound, sbomUuid), "SBOM not found: "+sbomUuid)
	}

	if sbomList.ProjectKey == "" {
		exception.ThrowExceptionClient404Message(message.GetI18N(message.SbomNotFound, sbomUuid), "SBOM not found: "+sbomUuid)
	}

	pr := projectHandler.ProjectRepository.FindByKey(requestSession, sbomList.ProjectKey, false)
	if pr == nil {
		exception.ThrowExceptionClient404Message(message.GetI18N(message.SbomNotFound, sbomUuid), "SBOM not found: "+sbomUuid)
	}

	version := pr.Versions[sbomList.Key]
	if version == nil || version.Deleted {
		exception.ThrowExceptionClient404Message(message.GetI18N(message.SbomNotFound, sbomUuid), "SBOM not found: "+sbomUuid)
	}

	response := project.SbomStatusInternalResponseDto{
		OverallReviewAudited: spdxFile.OverallReview != nil && spdxFile.OverallReview.State == overallreview.Audited,
		FossDdStatus:         approval.StateInfo(spdxFile.ApprovalInfo.Status),
	}

	render.JSON(w, r, response)
}

func extractSbomUuidFromRequest(r *http.Request) string {
	sbomUuidEscaped := chi.URLParam(r, "uuid")
	sbomUuid, err := url.QueryUnescape(sbomUuidEscaped)
	if err != nil {
		exception.ThrowExceptionClient400Message(message.GetI18N(message.ParamUuidWrong), err.Error())
	}
	if err = validation.CheckUuid(sbomUuid); err != nil {
		exception.ThrowExceptionClient400Message(message.GetI18N(message.ParamUuidWrong), err.Error())
	}
	return sbomUuid
}
