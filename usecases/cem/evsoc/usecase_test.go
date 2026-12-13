package evsoc

import (
	"github.com/evcc-io/spine-go/model"
	"github.com/stretchr/testify/assert"
)

func (s *CemEVSOCSuite) Test_UpdateUseCaseAvailability() {
	s.sut.UpdateUseCaseAvailability(true)
}

func (s *CemEVSOCSuite) Test_AddFeatures_GenericClient() {
	localEntity := s.service.LocalDevice().EntityForType(model.EntityTypeTypeCEM)
	assert.NotNil(s.T(), localEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeGeneric, model.RoleTypeClient))

	for _, f := range localEntity.Features() {
		if f.Role() == model.RoleTypeClient {
			assert.Equal(s.T(), model.FeatureTypeTypeGeneric, f.Type())
		}
	}
}

func (s *CemEVSOCSuite) Test_UseCaseActor() {
	nm := s.service.LocalDevice().NodeManagement()
	data, ok := nm.DataCopy(model.FunctionTypeNodeManagementUseCaseData).(*model.NodeManagementUseCaseDataType)
	assert.True(s.T(), ok)
	assert.Len(s.T(), data.UseCaseInformation, 1)
	assert.Equal(s.T(), model.UseCaseActorTypeMonitoringAppliance, *data.UseCaseInformation[0].Actor)
}
