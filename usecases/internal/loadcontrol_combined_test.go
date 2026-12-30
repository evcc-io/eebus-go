package internal

import (
	"testing"

	"github.com/evcc-io/eebus-go/api"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func phaseFilter(category model.LoadControlCategoryType, scope model.ScopeTypeType) model.LoadControlLimitDescriptionDataType {
	return model.LoadControlLimitDescriptionDataType{
		LimitType:     util.Ptr(model.LoadControlLimitTypeTypeMaxValueLimit),
		LimitCategory: util.Ptr(category),
		Unit:          util.Ptr(model.UnitOfMeasurementTypeA),
		ScopeType:     util.Ptr(scope),
	}
}

var (
	obligation     = phaseFilter(model.LoadControlCategoryTypeObligation, model.ScopeTypeTypeOverloadProtection)
	recommendation = phaseFilter(model.LoadControlCategoryTypeRecommendation, model.ScopeTypeTypeSelfConsumption)
)

func phaseLimits(filter model.LoadControlLimitDescriptionDataType, value float64) PhaseLimits {
	return PhaseLimits{filter, []ucapi.LoadLimitsPhase{{Phase: model.ElectricalConnectionPhaseNameTypeA, IsActive: true, Value: value}}}
}

func limitList(changeable bool, obligation, recommendation float64) *model.LoadControlLimitListDataType {
	item := func(id uint, changeable bool, value float64) model.LoadControlLimitDataType {
		return model.LoadControlLimitDataType{
			LimitId:           util.Ptr(model.LoadControlLimitIdType(id)),
			IsLimitChangeable: util.Ptr(changeable),
			IsLimitActive:     util.Ptr(true),
			Value:             model.NewScaledNumberType(value),
		}
	}
	return &model.LoadControlLimitListDataType{
		LoadControlLimitData: []model.LoadControlLimitDataType{item(1, changeable, obligation), item(2, true, recommendation)},
	}
}

// single phase EV with obligation limit id 1 and recommendation limit id 2
func (s *InternalSuite) setupPhaseLimits(changeable bool) spineapi.FeatureRemoteInterface {
	ec := s.remoteDevice.FeatureByEntityTypeAndRole(s.monitoredEntity, model.FeatureTypeTypeElectricalConnection, model.RoleTypeServer)
	_, err := ec.UpdateData(true, model.FunctionTypeElectricalConnectionParameterDescriptionListData, &model.ElectricalConnectionParameterDescriptionListDataType{
		ElectricalConnectionParameterDescriptionData: []model.ElectricalConnectionParameterDescriptionDataType{{
			ElectricalConnectionId: util.Ptr(model.ElectricalConnectionIdType(0)),
			ParameterId:            util.Ptr(model.ElectricalConnectionParameterIdType(0)),
			MeasurementId:          util.Ptr(model.MeasurementIdType(0)),
			AcMeasuredPhases:       util.Ptr(model.ElectricalConnectionPhaseNameTypeA),
		}},
	}, nil, nil)
	require.Nil(s.T(), err)

	describe := func(id uint, desc model.LoadControlLimitDescriptionDataType) model.LoadControlLimitDescriptionDataType {
		desc.LimitId = util.Ptr(model.LoadControlLimitIdType(id))
		desc.MeasurementId = util.Ptr(model.MeasurementIdType(0))
		return desc
	}
	lc := s.remoteDevice.FeatureByEntityTypeAndRole(s.monitoredEntity, model.FeatureTypeTypeLoadControl, model.RoleTypeServer)
	_, err = lc.UpdateData(true, model.FunctionTypeLoadControlLimitDescriptionListData, &model.LoadControlLimitDescriptionListDataType{
		LoadControlLimitDescriptionData: []model.LoadControlLimitDescriptionDataType{describe(1, obligation), describe(2, recommendation)},
	}, nil, nil)
	require.Nil(s.T(), err)

	_, err = lc.UpdateData(true, model.FunctionTypeLoadControlLimitListData, limitList(changeable, 6, 6), nil, nil)
	require.Nil(s.T(), err)

	s.sentMessages = nil
	return lc
}

// both categories are explicit in every message, so a late notify for an earlier write can not revert them
func (s *InternalSuite) Test_WriteLoadControlCombinedPhaseLimits_LateNotify() {
	lc := s.setupPhaseLimits(true)
	write := func(value float64) {
		_, err := WriteLoadControlCombinedPhaseLimits(s.localEntity, s.monitoredEntity,
			phaseLimits(obligation, value), phaseLimits(recommendation, value), nil)
		require.NoError(s.T(), err)
	}

	write(8)
	write(14)

	// notify for the first write
	s.localEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeLoadControl, model.RoleTypeClient).HandleMessage(&spineapi.Message{
		RequestHeader: &model.HeaderType{MsgCounter: util.Ptr(model.MsgCounterType(100))},
		CmdClassifier: model.CmdClassifierTypeNotify,
		Cmd:           model.CmdType{LoadControlLimitListData: limitList(true, 8, 8)},
		FeatureRemote: lc,
		EntityRemote:  s.monitoredEntity,
		DeviceRemote:  s.remoteDevice,
	})

	write(10)

	require.Len(s.T(), s.sentMessages, 3)
	for i, value := range []string{"8", "14", "10"} {
		assert.Regexp(s.T(), `"limitId":1,[^}]*"value":\{"number":`+value+`,.*"limitId":2,[^}]*"value":\{"number":`+value+`,`, string(s.sentMessages[i]))
	}
}

func (s *InternalSuite) Test_WriteLoadControlCombinedPhaseLimits_Missing() {
	s.T().Run("required", func(t *testing.T) {
		s.setupPhaseLimits(false)

		msgCounter, err := WriteLoadControlCombinedPhaseLimits(s.localEntity, s.monitoredEntity,
			phaseLimits(obligation, 14), phaseLimits(recommendation, 14), nil)
		assert.ErrorIs(t, err, api.ErrMissingData)
		assert.Nil(t, msgCounter)
		assert.Empty(t, s.sentMessages)
	})

	s.T().Run("optional", func(t *testing.T) {
		s.setupPhaseLimits(true)

		_, err := WriteLoadControlCombinedPhaseLimits(s.localEntity, s.monitoredEntity,
			phaseLimits(obligation, 14), PhaseLimits{}, nil)
		assert.NoError(t, err)
		assert.Len(t, s.sentMessages, 1)
	})
}
