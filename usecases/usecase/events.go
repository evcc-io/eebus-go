package usecase

import (
	"slices"

	"github.com/evcc-io/eebus-go/usecases/internal"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

// handle SPINE events
func (u *UseCaseBase) HandleEvent(payload spineapi.EventPayload) {
	if u.deviceOrEntityRemoved(payload) {
		return
	}

	switch payload.Data.(type) {
	case *model.NodeManagementUseCaseDataType,
		*model.NodeManagementDetailedDiscoveryDataType:
		u.useCaseDataUpdate(payload)
	default:
		return
	}
}

func (u *UseCaseBase) deviceOrEntityRemoved(payload spineapi.EventPayload) bool {
	if payload.EventType == spineapi.EventTypeDeviceChange &&
		payload.ChangeType == spineapi.ElementChangeRemove &&
		payload.Device != nil &&
		payload.Entity == nil {
		// device was disconnected, remove all usecases related to this device
		u.removeDeviceFromAvailableEntityScenarios(payload.Device)
		return true
	}

	if internal.IsEntityRemoved(payload) {
		// entity was disconnected, remove all usecases related to this entity
		u.removeEntityFromAvailableEntityScenarios(payload.Entity)
		return true
	}

	return false
}

func (u *UseCaseBase) useCaseDataUpdate(
	payload spineapi.EventPayload,
) {
	remoteDevice := payload.Device

	// go over the use cases and check which entity of the remote device supports the usecase
	ucs := remoteDevice.UseCases()
	for _, uc := range ucs {
		if uc.Actor == nil || !slices.Contains(u.validActorTypes, *uc.Actor) {
			continue
		}

		for _, support := range uc.UseCaseSupport {
			// Per SPINE-TS-UCD-01 (TC_SPINE_RTC_003), the client (EG) side must
			// ignore the UseCaseAvailable flag entirely and proceed with setup,
			// even when the remote server reports UseCaseAvailable=false.
			if support.UseCaseName == nil ||
				*support.UseCaseName != u.UseCaseName {
				continue
			}

			// TODO: check the version and compare them for compatibility, it may be required to provide a minimmal compatible version
			// but then also the question is what to do if the version is newer

			var ucEntity spineapi.EntityRemoteInterface

			// if the address is given, use that for further checks
			if uc.Address != nil {
				ucEntity = remoteDevice.Entity(uc.Address.Entity)
				// the PMCP EVSE reports EV use cases with the address of the EVSE
				if *uc.Actor == model.UseCaseActorTypeEV && len(uc.Address.Entity) == 1 {
					// add the EV subentity to the address
					evAddress := append(uc.Address.Entity, 1)
					ucEntity = remoteDevice.Entity(evAddress)
				}
			}

			entitiesToCheck := []spineapi.EntityRemoteInterface{}

			switch {
			case ucEntity == nil:
				// if no entity was defined/found, go over all known entities and search for one or multiple
				entitiesToCheck = remoteDevice.Entities()
			case u.IsCompatibleEntityType(ucEntity):
				entitiesToCheck = append(entitiesToCheck, ucEntity)
			default:
				// the use case may be announced with the address of a parent entity or of the device
				parent := ucEntity.Address().Entity
				if ucEntity.EntityType() == model.EntityTypeTypeDeviceInformation {
					parent = nil
				}
				for _, entity := range remoteDevice.Entities() {
					if address := entity.Address().Entity; len(address) > len(parent) && slices.Equal(address[:len(parent)], parent) {
						entitiesToCheck = append(entitiesToCheck, entity)
					}
				}
			}

			for _, entity := range entitiesToCheck {
				if !u.allEntityTypesValid && !slices.Contains(u.validEntityTypes, entity.EntityType()) {
					continue
				}

				supportedScenarios := []model.UseCaseScenarioSupportType{}

				// go over each scenario this use case supports and check if the required server features are available
				for _, scenario := range u.useCaseScenarios {
					// without announced scenarios, only the server features tell which ones are available
					if support.ScenarioSupport != nil && !slices.Contains(support.ScenarioSupport, scenario.Scenario) {
						continue
					}

					// check if the required server features are available
					requiredServerFeatures := slices.Clone(u.requiredServerFeaturesForScenario(scenario.Scenario))
					foundMatchingServerFeatures := []model.FeatureTypeType{}
					for _, feature := range entity.Features() {
						if feature.Role() != model.RoleTypeServer ||
							!slices.Contains(requiredServerFeatures, feature.Type()) {
							continue
						}

						foundMatchingServerFeatures = append(foundMatchingServerFeatures, feature.Type())
					}

					// check if the minimum required server features are available
					slices.Sort(foundMatchingServerFeatures)
					slices.Sort(requiredServerFeatures)

					if slices.Compare(requiredServerFeatures, foundMatchingServerFeatures) != 0 {
						continue
					}

					supportedScenarios = append(supportedScenarios, scenario.Scenario)
				}

				u.updateRemoteEntityScenarios(entity, supportedScenarios)
			}
		}
	}
}
