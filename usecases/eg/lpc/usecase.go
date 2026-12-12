package lpc

import (
	"github.com/evcc-io/eebus-go/api"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/eebus-go/usecases/eg/internal/powerlimit"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

type LPC struct {
	*powerlimit.PowerLimit
}

var _ ucapi.EgLPCInterface = (*LPC)(nil)

// Add support for the Limitation of Power Consumption (LPC) use case
// as a Energy Guard actor
//
// Parameters:
//   - localEntity: The local entity which should support the use case
//   - eventCB: The callback to be called when an event is triggered (optional, can be nil)
func NewLPC(localEntity spineapi.EntityLocalInterface, eventCB api.EntityEventCallback) *LPC {
	validEntityTypes := []model.EntityTypeType{
		model.EntityTypeTypeBatterySystem,
		model.EntityTypeTypeCEM,
		model.EntityTypeTypeCompressor,
		model.EntityTypeTypeEVSE,
		model.EntityTypeTypeHeatPumpAppliance,
		model.EntityTypeTypeInverter,
		model.EntityTypeTypeSmartEnergyAppliance,
		model.EntityTypeTypeSubMeterElectricity,
	}

	return &LPC{
		PowerLimit: powerlimit.New(
			localEntity,
			eventCB,
			model.UseCaseNameTypeLimitationOfPowerConsumption,
			model.EnergyDirectionTypeConsume,
			validEntityTypes,
			powerlimit.Events{
				UseCaseSupportUpdate:    UseCaseSupportUpdate,
				Limit:                   DataUpdateLimit,
				FailsafeLimit:           DataUpdateFailsafeConsumptionActivePowerLimit,
				FailsafeDurationMinimum: DataUpdateFailsafeDurationMinimum,
				Heartbeat:               DataUpdateHeartbeat,
				NominalMax:              DataUpdatePowerConsumptionNominalMax,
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
func (e *LPC) ConsumptionLimit(entity spineapi.EntityRemoteInterface) (ucapi.LoadLimit, error) {
	return e.Limit(entity)
}

// send new LoadControlLimits
//
// parameters:
//   - entity: the entity of the e.g. EVSE
//   - limit: load limit data
//   - resultCB: callback function for handling the result response
func (e *LPC) WriteConsumptionLimit(
	entity spineapi.EntityRemoteInterface,
	limit ucapi.LoadLimit,
	resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
) (*model.MsgCounterType, error) {
	return e.WriteLimit(entity, limit, resultCB)
}

// Scenario 2

// return Failsafe limit for the consumed active (real) power of the
// Controllable System. This limit becomes activated in "init" state or "failsafe state".
func (e *LPC) FailsafeConsumptionActivePowerLimit(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.FailsafeActivePowerLimit(entity)
}

// send new Failsafe Consumption Active Power Limit
//
// parameters:
//   - entity: the entity of the e.g. EVSE
//   - value: the new limit in W
func (e *LPC) WriteFailsafeConsumptionActivePowerLimit(entity spineapi.EntityRemoteInterface, value float64) (*model.MsgCounterType, error) {
	return e.WriteFailsafeActivePowerLimit(entity, value)
}

// Scenario 4

// return nominal maximum active (real) power the Controllable System is
// able to consume according to the contract (EMS), device label or data sheet.
func (e *LPC) ConsumptionNominalMax(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.NominalMax(entity)
}
