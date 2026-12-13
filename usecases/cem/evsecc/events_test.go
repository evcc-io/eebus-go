package evsecc

import (
	"bytes"

	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
)

func (s *CemEVSECCSuite) Test_Events() {
	payload := spineapi.EventPayload{
		Entity: s.mockRemoteEntity,
	}
	s.sut.HandleEvent(payload)

	payload.Entity = s.evseEntity
	s.sut.HandleEvent(payload)

	payload.EventType = spineapi.EventTypeDeviceChange
	payload.ChangeType = spineapi.ElementChangeRemove
	s.sut.HandleEvent(payload)

	payload.EventType = spineapi.EventTypeEntityChange
	payload.ChangeType = spineapi.ElementChangeAdd
	s.sut.HandleEvent(payload)

	payload.ChangeType = spineapi.ElementChangeRemove
	s.sut.HandleEvent(payload)

	payload.EventType = spineapi.EventTypeEntityChange
	payload.ChangeType = spineapi.ElementChangeRemove
	s.sut.HandleEvent(payload)

	payload.EventType = spineapi.EventTypeDataChange
	payload.ChangeType = spineapi.ElementChangeAdd
	s.sut.HandleEvent(payload)

	payload.EventType = spineapi.EventTypeDataChange
	payload.ChangeType = spineapi.ElementChangeUpdate
	payload.Data = util.Ptr(model.DeviceClassificationManufacturerDataType{})
	s.sut.HandleEvent(payload)

	payload.Data = util.Ptr(model.DeviceDiagnosisStateDataType{})
	s.sut.HandleEvent(payload)

	payload.Data = util.Ptr(model.NodeManagementUseCaseDataType{})
	s.sut.HandleEvent(payload)
}

// count the subscription requests sent to the remote device
func (s *CemEVSECCSuite) subscriptions() int {
	var subscriptions int
	for _, call := range s.writeHandler.Calls {
		if msg, ok := call.Arguments.Get(0).([]byte); ok && bytes.Contains(msg, []byte("nodeManagementSubscriptionRequestCall")) {
			subscriptions++
		}
	}
	return subscriptions
}

func (s *CemEVSECCSuite) Test_evseConnected_Subscribes() {
	// a compatible entity does not get set up before the use case is announced
	s.sut.HandleEvent(spineapi.EventPayload{
		Ski:        remoteSki,
		Device:     s.remoteDevice,
		Entity:     s.evseEntity,
		EventType:  spineapi.EventTypeEntityChange,
		ChangeType: spineapi.ElementChangeAdd,
	})
	assert.Equal(s.T(), 0, s.subscriptions())
	assert.False(s.T(), s.eventCalled)

	data := &model.NodeManagementUseCaseDataType{}
	data.AddUseCaseSupport(
		model.FeatureAddressType{Device: s.remoteDevice.Address(), Entity: s.evseEntity.Address().Entity},
		model.UseCaseActorTypeEVSE,
		model.UseCaseNameTypeEVSECommissioningAndConfiguration,
		"1.0.0",
		"release",
		true,
		[]model.UseCaseScenarioSupportType{1, 2})
	nodeFeature := s.remoteDevice.FeatureByEntityTypeAndRole(
		s.remoteDevice.Entity([]model.AddressEntityType{0}), model.FeatureTypeTypeNodeManagement, model.RoleTypeSpecial)
	_, _ = nodeFeature.UpdateData(true, model.FunctionTypeNodeManagementUseCaseData, data, nil, nil)

	s.sut.UseCaseBase.HandleEvent(spineapi.EventPayload{
		Ski:        remoteSki,
		Device:     s.remoteDevice,
		EventType:  spineapi.EventTypeDataChange,
		ChangeType: spineapi.ElementChangeUpdate,
		Data:       data,
	})
	assert.Equal(s.T(), 2, s.subscriptions())
	assert.True(s.T(), s.eventCalled)
}

func (s *CemEVSECCSuite) Test_evseManufacturerDataUpdate() {
	payload := spineapi.EventPayload{
		Ski:    remoteSki,
		Device: s.remoteDevice,
		Entity: s.mockRemoteEntity,
	}
	s.sut.evseManufacturerDataUpdate(payload)
	assert.False(s.T(), s.eventCalled)

	payload.Entity = s.evseEntity
	s.sut.evseManufacturerDataUpdate(payload)
	assert.False(s.T(), s.eventCalled)

	data := &model.DeviceClassificationManufacturerDataType{
		BrandName: util.Ptr(model.DeviceClassificationStringType("test")),
	}

	rFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.evseEntity, model.FeatureTypeTypeDeviceClassification, model.RoleTypeServer)
	_, fErr := rFeature.UpdateData(true, model.FunctionTypeDeviceClassificationManufacturerData, data, nil, nil)
	assert.Nil(s.T(), fErr)

	s.sut.evseManufacturerDataUpdate(payload)
	assert.True(s.T(), s.eventCalled)
}

func (s *CemEVSECCSuite) Test_evseStateUpdate() {
	payload := spineapi.EventPayload{
		Ski:    remoteSki,
		Device: s.remoteDevice,
		Entity: s.mockRemoteEntity,
	}
	s.sut.evseStateUpdate(payload)
	assert.False(s.T(), s.eventCalled)

	payload.Entity = s.evseEntity
	s.sut.evseStateUpdate(payload)
	assert.False(s.T(), s.eventCalled)

	data := &model.DeviceDiagnosisStateDataType{
		OperatingState: util.Ptr(model.DeviceDiagnosisOperatingStateTypeNormalOperation),
	}

	rFeature := s.remoteDevice.FeatureByEntityTypeAndRole(s.evseEntity, model.FeatureTypeTypeDeviceDiagnosis, model.RoleTypeServer)
	_, fErr := rFeature.UpdateData(true, model.FunctionTypeDeviceDiagnosisStateData, data, nil, nil)
	assert.Nil(s.T(), fErr)

	s.sut.evseStateUpdate(payload)
	assert.True(s.T(), s.eventCalled)
}
