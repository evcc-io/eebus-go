package lpp

import (
	"github.com/evcc-io/eebus-go/api"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/eebus-go/usecases/eg/internal/powerlimit"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

type LPP struct {
	*powerlimit.PowerLimit
}

var _ ucapi.EgLPPInterface = (*LPP)(nil)

// Add support for the Limitation of Power Production (LPP) use case
// as a Energy Guard actor
//
// Parameters:
//   - localEntity: The local entity which should support the use case
//   - eventCB: The callback to be called when an event is triggered (optional, can be nil)
func NewLPP(localEntity spineapi.EntityLocalInterface, eventCB api.EntityEventCallback) *LPP {
	validEntityTypes := []model.EntityTypeType{
		model.EntityTypeTypeCEM,
		model.EntityTypeTypeEVSE,
		model.EntityTypeTypeInverter,
		model.EntityTypeTypeSmartEnergyAppliance,
		model.EntityTypeTypeSubMeterElectricity,
	}

	return &LPP{
		PowerLimit: powerlimit.New(
			localEntity,
			eventCB,
			model.UseCaseNameTypeLimitationOfPowerProduction,
			model.EnergyDirectionTypeProduce,
			validEntityTypes,
			powerlimit.Events{
				UseCaseSupportUpdate:    UseCaseSupportUpdate,
				Limit:                   DataUpdateLimit,
				FailsafeLimit:           DataUpdateFailsafeProductionActivePowerLimit,
				FailsafeDurationMinimum: DataUpdateFailsafeDurationMinimum,
				Heartbeat:               DataUpdateHeartbeat,
				NominalMax:              DataUpdatePowerProductionNominalMax,
			},
		),
	}
}

// Scenario 1

// return the current loadcontrol limit data
//
// parameters:
//   - entity: the entity of the e.g. EVSE
//
// possible errors:
//   - ErrDataNotAvailable if no such limit is (yet) available
//   - and others
func (e *LPP) ProductionLimit(entity spineapi.EntityRemoteInterface) (ucapi.LoadLimit, error) {
	return e.Limit(entity)
}

// send new LoadControlLimits
//
// parameters:
//   - entity: the entity of the e.g. EVSE
//   - limit: load limit data, Value in W has to be <= 0 (passive sign convention)
//   - resultCB: callback function for handling the result response
func (e *LPP) WriteProductionLimit(
	entity spineapi.EntityRemoteInterface,
	limit ucapi.LoadLimit,
	resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
) (*model.MsgCounterType, error) {
	return e.WriteLimit(entity, limit, resultCB)
}

// Scenario 2

// return Failsafe limit for the produced active (real) power of the
// Controllable System. This limit becomes activated in "init" state or "failsafe state".
func (e *LPP) FailsafeProductionActivePowerLimit(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.FailsafeActivePowerLimit(entity)
}

// send new Failsafe Production Active Power Limit
//
// parameters:
//   - entity: the entity of the e.g. EVSE
//   - value: the new limit in W
func (e *LPP) WriteFailsafeProductionActivePowerLimit(entity spineapi.EntityRemoteInterface, value float64) (*model.MsgCounterType, error) {
	return e.WriteFailsafeActivePowerLimit(entity, value)
}

// Scenario 4

// return nominal maximum active (real) power the Controllable System is
// able to produce according to the contract (EMS), device label or data sheet.
func (e *LPP) ProductionNominalMax(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.NominalMax(entity)
}
