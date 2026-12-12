package cdsf

import (
	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/client"
	"github.com/evcc-io/eebus-go/usecases/ca/internal/systemfunction"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
)

// Scenario 2

// start the one-time DHW loading overrun of the DHW circuit,
// returns ErrNotSupported if the overrun status is not changeable.
//
// The returned message counter and the resultCB let the caller observe the
// device result: a non-zero ResultData.ErrorNumber signals a rejected write.
func (e *CDSF) StartOneTimeDhw(
	entity spineapi.EntityRemoteInterface,
	resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
) (*model.MsgCounterType, error) {
	return e.writeOverrunStatus(entity, model.HvacOverrunStatusTypeActive, resultCB)
}

// Scenario 3

// stop the one-time DHW loading overrun of the DHW circuit,
// returns ErrNotSupported if the overrun status is not changeable.
//
// The returned message counter and the resultCB let the caller observe the
// device result: a non-zero ResultData.ErrorNumber signals a rejected write.
func (e *CDSF) StopOneTimeDhw(
	entity spineapi.EntityRemoteInterface,
	resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
) (*model.MsgCounterType, error) {
	return e.writeOverrunStatus(entity, model.HvacOverrunStatusTypeInactive, resultCB)
}

// write the status of the one-time DHW overrun
func (e *CDSF) writeOverrunStatus(
	entity spineapi.EntityRemoteInterface,
	status model.HvacOverrunStatusType,
	resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
) (*model.MsgCounterType, error) {
	if !e.IsCompatibleEntityType(entity) {
		return nil, api.ErrNoCompatibleEntity
	}

	hvac, err := client.NewHvac(e.LocalEntity, entity)
	if err != nil {
		return nil, err
	}

	overrunId, err := e.overrunId(entity)
	if err != nil {
		return nil, err
	}

	if data, err := hvac.GetHvacOverrunForId(overrunId); err == nil &&
		data.IsOverrunStatusChangeable != nil && !*data.IsOverrunStatusChangeable {
		return nil, api.ErrNotSupported
	}

	writeData := []model.HvacOverrunDataType{
		{
			OverrunId:     &overrunId,
			OverrunStatus: &status,
		},
	}

	msgCounter, err := hvac.WriteHvacOverrunListData(writeData)
	systemfunction.RegisterResultCallback(hvac, msgCounter, resultCB)

	return msgCounter, err
}

// return the id of the one-time DHW overrun affecting the DHW system function,
// returns ErrDataNotAvailable unless exactly one matching overrun exists
func (e *CDSF) overrunId(entity spineapi.EntityRemoteInterface) (model.HvacOverrunIdType, error) {
	hvac, err := client.NewHvac(e.LocalEntity, entity)
	if err != nil {
		return 0, err
	}

	systemFunctionId, err := e.SystemFunctionId(entity)
	if err != nil {
		return 0, err
	}

	descFilter := model.HvacOverrunDescriptionDataType{
		OverrunType: util.Ptr(model.HvacOverrunTypeTypeOneTimeDhw),
	}
	descriptions, err := hvac.GetHvacOverrunDescriptionsForFilter(descFilter)
	if err != nil {
		return 0, api.ErrDataNotAvailable
	}

	var overrunIds []model.HvacOverrunIdType
	for _, description := range descriptions {
		if description.OverrunId == nil {
			continue
		}

		for _, affectedId := range description.AffectedSystemFunctionId {
			if affectedId == systemFunctionId {
				overrunIds = append(overrunIds, *description.OverrunId)
				break
			}
		}
	}

	// fail closed on an ambiguous result so the wrong overrun is never controlled
	if len(overrunIds) != 1 {
		return 0, api.ErrDataNotAvailable
	}

	return overrunIds[0], nil
}
