package hvacsystemfunction

import (
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/stretchr/testify/mock"
)

// the remote entity is only set up once its device announces the use case
func (s *SystemFunctionSuite) Test_Connected() {
	s.sut.HandleEvent(spineapi.EventPayload{
		Ski:        remoteSki,
		Device:     s.remoteDevice,
		Entity:     s.remoteEntity,
		EventType:  spineapi.EventTypeEntityChange,
		ChangeType: spineapi.ElementChangeAdd,
	})
	s.writeHandler.AssertNotCalled(s.T(), "WriteShipMessageWithPayload", mock.Anything)

	actor := model.UseCaseActorTypeHVACRoom
	if s.ext != nil {
		actor = s.ext.ActorType
	}

	data := &model.NodeManagementUseCaseDataType{}
	data.AddUseCaseSupport(
		model.FeatureAddressType{Device: s.remoteDevice.Address(), Entity: s.remoteEntity.Address().Entity},
		actor,
		s.sut.UseCaseName,
		"1.0.0",
		"release",
		true,
		nil)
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
	s.writeHandler.AssertCalled(s.T(), "WriteShipMessageWithPayload", mock.Anything)
}
