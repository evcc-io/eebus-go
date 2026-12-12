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

// ProductionLimit forwards to the shared powerlimit implementation
func (e *LPP) ProductionLimit(entity spineapi.EntityRemoteInterface) (ucapi.LoadLimit, error) {
	return e.Limit(entity)
}

// WriteProductionLimit forwards to the shared powerlimit implementation
func (e *LPP) WriteProductionLimit(
	entity spineapi.EntityRemoteInterface,
	limit ucapi.LoadLimit,
	resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
) (*model.MsgCounterType, error) {
	return e.WriteLimit(entity, limit, resultCB)
}

// FailsafeProductionActivePowerLimit forwards to the shared powerlimit implementation
func (e *LPP) FailsafeProductionActivePowerLimit(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.FailsafeActivePowerLimit(entity)
}

// WriteFailsafeProductionActivePowerLimit forwards to the shared powerlimit implementation
func (e *LPP) WriteFailsafeProductionActivePowerLimit(entity spineapi.EntityRemoteInterface, value float64) (*model.MsgCounterType, error) {
	return e.WriteFailsafeActivePowerLimit(entity, value)
}

// ProductionNominalMax forwards to the shared powerlimit implementation
func (e *LPP) ProductionNominalMax(entity spineapi.EntityRemoteInterface) (float64, error) {
	return e.NominalMax(entity)
}
