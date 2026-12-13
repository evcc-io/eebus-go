package evcc

import (
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// the remote entity is only set up once its device announces the use case
func (s *CemEVCCSuite) Test_Connected() {
	s.sut.HandleEvent(spineapi.EventPayload{
		Ski:        remoteSki,
		Device:     s.remoteDevice,
		Entity:     s.evEntity,
		EventType:  spineapi.EventTypeEntityChange,
		ChangeType: spineapi.ElementChangeAdd,
	})
	s.mockSender.AssertNotCalled(s.T(), "Subscribe", mock.Anything, mock.Anything, mock.Anything)
	assert.NotContains(s.T(), s.events, EvConnected)

	data := &model.NodeManagementUseCaseDataType{}
	data.AddUseCaseSupport(
		model.FeatureAddressType{Device: s.remoteDevice.Address(), Entity: s.evEntity.Address().Entity},
		model.UseCaseActorTypeEV,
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
	s.mockSender.AssertCalled(s.T(), "Subscribe", mock.Anything, mock.Anything, mock.Anything)
	assert.Contains(s.T(), s.events, EvConnected)
}
