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

// ConsumptionLimit forwards to the shared powerlimit implementation
func (e *LPC) ConsumptionLimit(entity spineapi.EntityRemoteInterface) (ucapi.LoadLimit, error) {
	return e.Limit(entity)
}

// WriteConsumptionLimit forwards to the shared powerlimit implementation
func (e *LPC) WriteConsumptionLimit(
	entity spineapi.EntityRemoteInterface,
	limit ucapi.LoadLimit,
	resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
) (*model.MsgCounterType, error) {
	return e.WriteLimit(entity, limit, resultCB)
}

// FailsafeConsumptionActivePowerLimit forwards to the shared powerlimit implementation
func (e *LPC) FailsafeConsumptionActivePowerLimit(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.FailsafeActivePowerLimit(entity)
}

// WriteFailsafeConsumptionActivePowerLimit forwards to the shared powerlimit implementation
func (e *LPC) WriteFailsafeConsumptionActivePowerLimit(entity spineapi.EntityRemoteInterface, value float64) (*model.MsgCounterType, error) {
	return e.WriteFailsafeActivePowerLimit(entity, value)
}

// ConsumptionNominalMax forwards to the shared powerlimit implementation
func (e *LPC) ConsumptionNominalMax(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.NominalMax(entity)
}
