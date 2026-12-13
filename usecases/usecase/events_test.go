package usecase

import (
	"slices"

	"github.com/evcc-io/eebus-go/api"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
)

func (s *UseCaseSuite) Test_HandleEvent() {
	payload := spineapi.EventPayload{}
	s.uc.HandleEvent(payload)

	payload.Ski = "test"
	payload.Device = s.remoteDevice
	payload.EventType = spineapi.EventTypeDeviceChange
	payload.ChangeType = spineapi.ElementChangeRemove
	s.uc.HandleEvent(payload)

	payload.EventType = spineapi.EventTypeEntityChange
	payload.Entity = s.remoteDevice.Entities()[0]
	s.uc.HandleEvent(payload)

	payload.EventType = spineapi.EventTypeDataChange
	payload.ChangeType = spineapi.ElementChangeUpdate
	payload.Data = &model.NodeManagementUseCaseDataType{}
	s.uc.HandleEvent(payload)

	payload.Data = &model.NodeManagementDetailedDiscoveryDataType{}
	s.uc.HandleEvent(payload)
}

// TC_SPINE_RTC_003: ignore the useCaseAvailable flag of a remote use case
func (s *UseCaseSuite) Test_useCaseDataUpdate() {
	payload := spineapi.EventPayload{
		Device:     s.remoteDevice,
		Entity:     s.remoteDevice.Entities()[0],
		EventType:  spineapi.EventTypeDataChange,
		ChangeType: spineapi.ElementChangeUpdate,
		Data:       &model.NodeManagementUseCaseDataType{},
	}
	s.uc.useCaseDataUpdate(payload)

	result := s.uc.IsScenarioAvailableAtEntity(s.monitoredEntity, 1)
	assert.False(s.T(), result)

	feature := s.monitoredEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeLoadControl, model.RoleTypeServer)
	address := &model.FeatureAddressType{
		Device:  s.monitoredEntity.Device().Address(),
		Entity:  []model.AddressEntityType{0},
		Feature: util.Ptr(model.AddressFeatureType(0)),
	}
	nodeFeature := s.remoteDevice.FeatureByAddress(address)
	data := &model.NodeManagementUseCaseDataType{}
	data.AddUseCaseSupport(
		*feature.Address(),
		model.UseCaseActorTypeHeatPump,
		useCaseName,
		"1.0.0",
		"release",
		false,
		[]model.UseCaseScenarioSupportType{1, 2, 3})
	_, _ = nodeFeature.UpdateData(true, model.FunctionTypeNodeManagementUseCaseData, data, nil, nil)

	s.uc.useCaseDataUpdate(payload)

	result = s.uc.IsScenarioAvailableAtEntity(s.monitoredEntity, 1)
	assert.False(s.T(), result)

	// TC_SPINE_RTC_003: even with useCaseAvailable=false the client (EG) must
	// ignore the flag and register the use case support.
	data = &model.NodeManagementUseCaseDataType{}
	data.AddUseCaseSupport(
		*feature.Address(),
		model.UseCaseActorTypeEV,
		useCaseName,
		"1.0.0",
		"release",
		false,
		[]model.UseCaseScenarioSupportType{1, 2, 3})
	_, _ = nodeFeature.UpdateData(true, model.FunctionTypeNodeManagementUseCaseData, data, nil, nil)

	s.uc.useCaseDataUpdate(payload)

	result = s.uc.IsScenarioAvailableAtEntity(s.monitoredEntity, 1)
	assert.True(s.T(), result)

	data = &model.NodeManagementUseCaseDataType{}
	data.AddUseCaseSupport(
		model.FeatureAddressType{},
		model.UseCaseActorTypeEV,
		useCaseName,
		"1.0.0",
		"release",
		true,
		[]model.UseCaseScenarioSupportType{1, 2, 3})
	_, _ = nodeFeature.UpdateData(true, model.FunctionTypeNodeManagementUseCaseData, data, nil, nil)

	s.uc.useCaseDataUpdate(payload)

	result = s.uc.IsScenarioAvailableAtEntity(s.monitoredEntity, 1)
	assert.True(s.T(), result)

	data = &model.NodeManagementUseCaseDataType{}
	data.AddUseCaseSupport(
		*feature.Address(),
		model.UseCaseActorTypeEV,
		useCaseName,
		"1.0.0",
		"release",
		true,
		[]model.UseCaseScenarioSupportType{1, 2, 3})
	_, _ = nodeFeature.UpdateData(true, model.FunctionTypeNodeManagementUseCaseData, data, nil, nil)

	s.uc.useCaseDataUpdate(payload)

	result = s.uc.IsScenarioAvailableAtEntity(s.monitoredEntity, 1)
	assert.True(s.T(), result)

	data = &model.NodeManagementUseCaseDataType{}
	data.AddUseCaseSupport(
		*feature.Address(),
		model.UseCaseActorTypeEV,
		useCaseName,
		"1.0.0",
		"release",
		true,
		[]model.UseCaseScenarioSupportType{2, 3})
	_, _ = nodeFeature.UpdateData(true, model.FunctionTypeNodeManagementUseCaseData, data, nil, nil)

	s.uc.useCaseDataUpdate(payload)

	result = s.uc.IsScenarioAvailableAtEntity(s.monitoredEntity, 1)
	assert.False(s.T(), result)

	data = &model.NodeManagementUseCaseDataType{}
	data.AddUseCaseSupport(
		*feature.Address(),
		model.UseCaseActorTypeEV,
		useCaseName,
		"1.0.0",
		"release",
		true,
		[]model.UseCaseScenarioSupportType{1, 2, 3})
	_, _ = nodeFeature.UpdateData(true, model.FunctionTypeNodeManagementUseCaseData, data, nil, nil)

	s.uc.useCaseScenarios[0].ServerFeatures = []model.FeatureTypeType{model.FeatureTypeTypeSmartEnergyManagementPs}

	s.uc.useCaseDataUpdate(payload)

	result = s.uc.IsScenarioAvailableAtEntity(s.monitoredEntity, 1)
	assert.False(s.T(), result)
}

func (s *UseCaseSuite) Test_useCaseDataUpdate_PMCP() {
	payload := spineapi.EventPayload{
		Device:     s.remoteDevice,
		Entity:     s.remoteDevice.Entities()[0],
		EventType:  spineapi.EventTypeDataChange,
		ChangeType: spineapi.ElementChangeUpdate,
		Data:       &model.NodeManagementUseCaseDataType{},
	}
	s.uc.useCaseDataUpdate(payload)

	result := s.uc.IsScenarioAvailableAtEntity(s.monitoredEntity, 1)
	assert.False(s.T(), result)

	address := &model.FeatureAddressType{
		Device:  s.monitoredEntity.Device().Address(),
		Entity:  []model.AddressEntityType{0},
		Feature: util.Ptr(model.AddressFeatureType(0)),
	}
	nodeFeature := s.remoteDevice.FeatureByAddress(address)

	// the PMCP device reports the wrong entity address for the EV use cases :(
	data := &model.NodeManagementUseCaseDataType{
		UseCaseInformation: []model.UseCaseInformationDataType{
			{
				Address: &model.FeatureAddressType{
					Device: util.Ptr(model.AddressDeviceType("d:_i:19667_PorscheEVSE_0012345")),
					Entity: []model.AddressEntityType{1},
				},
				Actor: util.Ptr(model.UseCaseActorTypeEVSE),
				UseCaseSupport: []model.UseCaseSupportType{
					{
						UseCaseName:     util.Ptr(model.UseCaseNameType("evseCommissioningAndConfiguration")),
						UseCaseVersion:  util.Ptr(model.SpecificationVersionType("1.0.0")),
						ScenarioSupport: []model.UseCaseScenarioSupportType{1, 2},
					},
				},
			},
			{
				Address: &model.FeatureAddressType{
					Device: util.Ptr(model.AddressDeviceType("d:_i:19667_PorscheEVSE_0012345")),
					Entity: []model.AddressEntityType{1}, // this should include the subentity 1 to point to the EV entity
				},
				Actor: util.Ptr(model.UseCaseActorTypeEV),
				UseCaseSupport: []model.UseCaseSupportType{
					{
						UseCaseName:     util.Ptr(model.UseCaseNameType("evCommissioningAndConfiguration")),
						UseCaseVersion:  util.Ptr(model.SpecificationVersionType("1.0.0")),
						ScenarioSupport: []model.UseCaseScenarioSupportType{1, 2, 3, 6, 7, 8},
					},
					{
						UseCaseName:     util.Ptr(model.UseCaseNameType("overloadProtectionByEvChargingCurrentCurtailment")),
						UseCaseVersion:  util.Ptr(model.SpecificationVersionType("1.0.0")),
						ScenarioSupport: []model.UseCaseScenarioSupportType{1, 2, 3},
					},
					{
						UseCaseName:     util.Ptr(model.UseCaseNameType("measurementOfElectricityDuringEvCharging")),
						UseCaseVersion:  util.Ptr(model.SpecificationVersionType("1.0.0")),
						ScenarioSupport: []model.UseCaseScenarioSupportType{1},
					},
				},
			},
		},
	}
	_, _ = nodeFeature.UpdateData(true, model.FunctionTypeNodeManagementUseCaseData, data, nil, nil)

	s.uc.useCaseDataUpdate(payload)

	result = s.uc.IsScenarioAvailableAtEntity(s.monitoredEntity, 1)
	assert.True(s.T(), result)
}

func (s *UseCaseSuite) Test_useCaseDataUpdate_KeepsServerFeatures() {
	// unsorted on purpose: events run concurrently and must not sort the shared slice in place
	serverFeatures := []model.FeatureTypeType{
		model.FeatureTypeTypeLoadControl,
		model.FeatureTypeTypeElectricalConnection,
	}
	s.uc.useCaseScenarios[0].ServerFeatures = slices.Clone(serverFeatures)

	feature := s.monitoredEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeLoadControl, model.RoleTypeServer)
	address := &model.FeatureAddressType{
		Device:  s.monitoredEntity.Device().Address(),
		Entity:  []model.AddressEntityType{0},
		Feature: util.Ptr(model.AddressFeatureType(0)),
	}
	nodeFeature := s.remoteDevice.FeatureByAddress(address)
	data := &model.NodeManagementUseCaseDataType{}
	data.AddUseCaseSupport(
		*feature.Address(),
		model.UseCaseActorTypeEV,
		useCaseName,
		"1.0.0",
		"release",
		true,
		[]model.UseCaseScenarioSupportType{1, 2, 3})
	_, _ = nodeFeature.UpdateData(true, model.FunctionTypeNodeManagementUseCaseData, data, nil, nil)

	s.uc.useCaseDataUpdate(spineapi.EventPayload{
		Device:     s.remoteDevice,
		Entity:     s.remoteDevice.Entities()[0],
		EventType:  spineapi.EventTypeDataChange,
		ChangeType: spineapi.ElementChangeUpdate,
		Data:       &model.NodeManagementUseCaseDataType{},
	})

	assert.Equal(s.T(), serverFeatures, s.uc.useCaseScenarios[0].ServerFeatures)
	assert.True(s.T(), s.uc.IsScenarioAvailableAtEntity(s.monitoredEntity, 1))
}

// set the use case data of the remote device and process it
func (s *UseCaseSuite) announce(uc *UseCaseBase, entityAddress []model.AddressEntityType, actor model.UseCaseActorType, scenarios []model.UseCaseScenarioSupportType) {
	nodeFeature := s.remoteDevice.FeatureByAddress(&model.FeatureAddressType{
		Device:  s.remoteDevice.Address(),
		Entity:  []model.AddressEntityType{0},
		Feature: util.Ptr(model.AddressFeatureType(0)),
	})
	data := &model.NodeManagementUseCaseDataType{}
	data.AddUseCaseSupport(
		model.FeatureAddressType{Device: s.remoteDevice.Address(), Entity: entityAddress},
		actor,
		useCaseName,
		"1.0.0",
		"release",
		true,
		scenarios)
	_, _ = nodeFeature.UpdateData(true, model.FunctionTypeNodeManagementUseCaseData, data, nil, nil)

	uc.HandleEvent(spineapi.EventPayload{
		Device:     s.remoteDevice,
		EventType:  spineapi.EventTypeDataChange,
		ChangeType: spineapi.ElementChangeUpdate,
		Data:       data,
	})
}

func (s *UseCaseSuite) Test_ConnectedHandler() {
	var connected []spineapi.EntityRemoteInterface
	s.uc.SetConnectedHandler(func(entity spineapi.EntityRemoteInterface) {
		connected = append(connected, entity)
	})
	evAddress := []model.AddressEntityType{1, 1}

	// the entity is compatible, but the use case is not announced
	s.uc.HandleEvent(spineapi.EventPayload{
		Device:     s.remoteDevice,
		Entity:     s.monitoredEntity,
		EventType:  spineapi.EventTypeEntityChange,
		ChangeType: spineapi.ElementChangeAdd,
		Data:       &model.NodeManagementDetailedDiscoveryDataType{},
	})
	assert.Empty(s.T(), connected)

	// announced for an actor this use case does not work with
	s.announce(s.uc, evAddress, model.UseCaseActorTypeCEM, []model.UseCaseScenarioSupportType{1, 2, 3})
	assert.Empty(s.T(), connected)

	// announced without any scenario
	s.announce(s.uc, evAddress, model.UseCaseActorTypeEV, []model.UseCaseScenarioSupportType{})
	assert.Empty(s.T(), connected)

	s.announce(s.uc, evAddress, model.UseCaseActorTypeEV, []model.UseCaseScenarioSupportType{2})
	assert.Equal(s.T(), []spineapi.EntityRemoteInterface{s.monitoredEntity}, connected)

	// further scenarios and repeated announcements do not connect again
	s.announce(s.uc, evAddress, model.UseCaseActorTypeEV, []model.UseCaseScenarioSupportType{1, 2, 3})
	s.announce(s.uc, evAddress, model.UseCaseActorTypeEV, []model.UseCaseScenarioSupportType{1, 2, 3})
	assert.Len(s.T(), connected, 1)

	// a removed entity is connected again when it comes back
	s.uc.HandleEvent(spineapi.EventPayload{
		Device:     s.remoteDevice,
		Entity:     s.monitoredEntity,
		EventType:  spineapi.EventTypeEntityChange,
		ChangeType: spineapi.ElementChangeRemove,
	})
	s.announce(s.uc, evAddress, model.UseCaseActorTypeEV, []model.UseCaseScenarioSupportType{1, 2, 3})
	assert.Len(s.T(), connected, 2)

	// an entity that lost all its scenarios is connected again when one comes back
	s.announce(s.uc, evAddress, model.UseCaseActorTypeEV, []model.UseCaseScenarioSupportType{})
	assert.Len(s.T(), connected, 2)
	s.announce(s.uc, evAddress, model.UseCaseActorTypeEV, []model.UseCaseScenarioSupportType{2})
	assert.Len(s.T(), connected, 3)
}

// the use case may be announced with the address of the parent of the compatible entity or of the device
func (s *UseCaseSuite) Test_useCaseDataUpdate_ParentEntity() {
	for _, address := range [][]model.AddressEntityType{{1}, {0}} {
		s.announcedAt(address)
	}
}

func (s *UseCaseSuite) announcedAt(address []model.AddressEntityType) {
	uc := NewUseCaseBase(
		s.localEntity,
		useCaseActor,
		useCaseName,
		"1.0.0",
		"release",
		[]api.UseCaseScenario{{Scenario: 1, ServerFeatures: []model.FeatureTypeType{model.FeatureTypeTypeLoadControl}}},
		nil,
		useCaseUpdateEvent,
		[]model.UseCaseActorType{model.UseCaseActorTypeControllableSystem},
		[]model.EntityTypeType{model.EntityTypeTypeEV},
		false,
	)
	connected := 0
	uc.SetConnectedHandler(func(entity spineapi.EntityRemoteInterface) {
		assert.Equal(s.T(), s.monitoredEntity, entity)
		connected++
	})

	s.announce(uc, address, model.UseCaseActorTypeControllableSystem, []model.UseCaseScenarioSupportType{1})

	assert.True(s.T(), uc.IsScenarioAvailableAtEntity(s.monitoredEntity, 1))
	assert.Nil(s.T(), uc.AvailableScenariosForEntity(s.evseEntity))
	assert.Equal(s.T(), 1, connected)
}

// without announced scenarios, the server features of the entity decide
func (s *UseCaseSuite) Test_useCaseDataUpdate_NoScenarioSupport() {
	connected := 0
	s.uc.SetConnectedHandler(func(entity spineapi.EntityRemoteInterface) {
		connected++
	})
	s.uc.useCaseScenarios[1].ServerFeatures = []model.FeatureTypeType{model.FeatureTypeTypeSmartEnergyManagementPs}

	s.announce(s.uc, []model.AddressEntityType{1, 1}, model.UseCaseActorTypeEV, nil)

	assert.Equal(s.T(), []uint{1, 3}, s.uc.AvailableScenariosForEntity(s.monitoredEntity))
	assert.Equal(s.T(), 1, connected)
}
