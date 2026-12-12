package server_test

import (
	"testing"
	"time"

	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/server"
	"github.com/evcc-io/eebus-go/mocks"
	"github.com/evcc-io/eebus-go/service"
	shipapi "github.com/evcc-io/ship-go/api"
	"github.com/evcc-io/ship-go/cert"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestTimeSeries(t *testing.T) {
	cert, _ := cert.CreateCertificate("test", "test", "DE", "test")
	configuration, _ := api.NewConfiguration(
		"test", "test", "test", "test",
		[]shipapi.DeviceCategoryType{shipapi.DeviceCategoryTypeEnergyManagementSystem},
		model.DeviceTypeTypeEnergyManagementSystem,
		[]model.EntityTypeType{model.EntityTypeTypeCEM},
		9999, cert, time.Second*4, nil, nil)

	serviceHandler := mocks.NewServiceReaderInterface(t)
	serviceHandler.EXPECT().ServicePairingDetailUpdate(mock.Anything, mock.Anything).Return().Maybe()

	s := service.NewService(configuration, serviceHandler)
	assert.Nil(t, s.Setup())
	localEntity := s.LocalDevice().EntityForType(model.EntityTypeTypeCEM)

	_, err := server.NewTimeSeries(nil)
	assert.NotNil(t, err)
	_, err = server.NewTimeSeries(localEntity)
	assert.NotNil(t, err)

	f := localEntity.GetOrAddFeature(model.FeatureTypeTypeTimeSeries, model.RoleTypeServer)
	f.AddFunctionType(model.FunctionTypeTimeSeriesDescriptionListData, true, false)
	f.AddFunctionType(model.FunctionTypeTimeSeriesConstraintsListData, true, false)
	f.AddFunctionType(model.FunctionTypeTimeSeriesListData, true, true)

	sut, err := server.NewTimeSeries(localEntity)
	assert.Nil(t, err)

	assert.Nil(t, sut.AddDescription(model.TimeSeriesDescriptionDataType{TimeSeriesId: util.Ptr(model.TimeSeriesIdType(5))}))

	desc := model.TimeSeriesDescriptionDataType{TimeSeriesType: util.Ptr(model.TimeSeriesTypeTypeConsumptionLimitCurve)}
	id := sut.AddDescription(desc)
	assert.Equal(t, model.TimeSeriesIdType(0), *id)
	id2 := sut.AddDescription(model.TimeSeriesDescriptionDataType{TimeSeriesType: util.Ptr(model.TimeSeriesTypeTypeProductionLimitCurve)})
	assert.Equal(t, model.TimeSeriesIdType(1), *id2)

	assert.NotNil(t, sut.UpdateConstraints(model.TimeSeriesConstraintsDataType{}))
	assert.Nil(t, sut.UpdateConstraints(model.TimeSeriesConstraintsDataType{
		TimeSeriesId: id,
		SlotCountMax: util.Ptr(model.TimeSeriesSlotCountType(192)),
	}))
	constraints, err := sut.GetConstraints()
	assert.Nil(t, err)
	assert.Equal(t, model.TimeSeriesSlotCountType(192), *constraints[0].SlotCountMax)

	assert.NotNil(t, sut.UpdateData(model.TimeSeriesDataType{}))

	// an empty slot list is kept as data set
	assert.Nil(t, sut.UpdateData(model.TimeSeriesDataType{TimeSeriesId: id, TimeSeriesSlot: []model.TimeSeriesSlotType{}}))
	assert.Nil(t, sut.UpdateData(model.TimeSeriesDataType{TimeSeriesId: id2, TimeSeriesSlot: []model.TimeSeriesSlotType{}}))
	data, err := sut.GetDataForFilter(desc)
	assert.Nil(t, err)
	assert.Len(t, data, 1)
	assert.Empty(t, data[0].TimeSeriesSlot)

	// slots replace the existing ones, other data sets are kept
	slot := model.TimeSeriesSlotType{TimeSeriesSlotId: util.Ptr(model.TimeSeriesSlotIdType(0)), MaxValue: model.NewScaledNumberType(1000)}
	assert.Nil(t, sut.UpdateData(model.TimeSeriesDataType{TimeSeriesId: id, TimeSeriesSlot: []model.TimeSeriesSlotType{slot, slot}}))
	assert.Nil(t, sut.UpdateData(model.TimeSeriesDataType{TimeSeriesId: id, TimeSeriesSlot: []model.TimeSeriesSlotType{slot}}))
	data, err = sut.GetDataForFilter(desc)
	assert.Nil(t, err)
	assert.Len(t, data[0].TimeSeriesSlot, 1)
	data, err = sut.GetDataForFilter(model.TimeSeriesDescriptionDataType{})
	assert.Nil(t, err)
	assert.Len(t, data, 2)
}
