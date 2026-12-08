// SPDX-FileCopyrightText: 2025 Mercedes-Benz Group AG and Mercedes-Benz AG
//
// SPDX-License-Identifier: Apache-2.0

package startup

import (
	"github.com/eclipse-disuko/disuko/helper/exception"
	"github.com/eclipse-disuko/disuko/logy"
)

func (startUpHandler *StartUpHandler) migrateSbomListProjectKey(requestSession *logy.RequestSession) {
	logy.Infof(requestSession, "migrateSbomListProjectKey - START")

	exception.TryCatchAndLog(requestSession, func() {
		projects := startUpHandler.ProjectRepository.FindAllKeysWithDeleted(requestSession)
		logy.Infof(requestSession, "migrateSbomListProjectKey - Found %d projects to process", len(projects))

		updated := 0
		for _, projectID := range projects {
			exception.TryCatch(func() {
				pr := startUpHandler.ProjectRepository.FindByKeyWithDeleted(requestSession, projectID, false)
				if pr == nil {
					logy.Warnf(requestSession, "migrateSbomListProjectKey - Project not found: %s", projectID)
					return
				}
				for versionKey := range pr.Versions {
					sbomList := startUpHandler.SbomListRepository.FindByKeyWithDeleted(requestSession, versionKey, false)
					if sbomList == nil || sbomList.ProjectKey == pr.Key {
						continue
					}
					sbomList.ProjectKey = pr.Key
					startUpHandler.SbomListRepository.UpdateWithoutTimestamp(requestSession, sbomList)
					updated++
				}
			}, func(e exception.Exception) {
				exception.LogException(requestSession, e)
				logy.Errorf(requestSession, "migrateSbomListProjectKey - Failed to update project: %s", projectID)
			})
		}
		logy.Infof(requestSession, "migrateSbomListProjectKey - Updated %d sbom lists", updated)
	})

	logy.Infof(requestSession, "migrateSbomListProjectKey - END")
}
