package lpp

import (
	"github.com/evcc-io/eebus-go/api"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/eebus-go/usecases/cs/internal/powerlimit"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

type LPP struct {
	*powerlimit.PowerLimit
}

var _ ucapi.CsLPPInterface = (*LPP)(nil)

// Add support for the Limitation of Power Production (LPP) use case
// as a Controllable System actor
//
// Note: if the Monitoring of Power Consumption (MPC) or Monitoring of Grid Connection Point (MGCP) will be supported, add them first
//
// Parameters:
//   - localEntity: The local entity which should support the use case
//   - eventCB: The callback to be called when an event is triggered (optional, can be nil)
func NewLPP(localEntity spineapi.EntityLocalInterface, eventCB api.EntityEventCallback) *LPP {
	return &LPP{
		PowerLimit: powerlimit.New(localEntity, eventCB, powerlimit.Config{
			Name:                               "LPP",
			UseCase:                            model.UseCaseNameTypeLimitationOfPowerProduction,
			Direction:                          model.EnergyDirectionTypeProduce,
			FailsafeLimitKey:                   model.DeviceConfigurationKeyNameTypeFailsafeProductionActivePowerLimit,
			PowerNominalMax:                    model.ElectricalConnectionCharacteristicTypeTypePowerProductionNominalMax,
			ContractualNominalMax:              model.ElectricalConnectionCharacteristicTypeTypeContractualProductionNominalMax,
			UseCaseSupportUpdate:               UseCaseSupportUpdate,
			DataUpdateLimit:                    DataUpdateLimit,
			LimitWriteApprovalRequired:         LimitWriteApprovalRequired,
			ConfigurationWriteApprovalRequired: ConfigurationWriteApprovalRequired,
			DataUpdateFailsafeLimit:            DataUpdateFailsafeProductionActivePowerLimit,
			DataUpdateFailsafeDurationMinimum:  DataUpdateFailsafeDurationMinimum,
			DataUpdateHeartbeat:                DataUpdateHeartbeat,
		}),
	}
}

// Scenario 1

// return the current production limit data
func (e *LPP) ProductionLimit() (ucapi.LoadLimit, error) {
	return e.Limit()
}

// set the current production limit data
func (e *LPP) SetProductionLimit(limit ucapi.LoadLimit) error {
	return e.SetLimit(limit)
}

// return the currently pending incoming production write limits
func (e *LPP) PendingProductionLimits() map[model.MsgCounterType]ucapi.LoadLimit {
	return e.PendingLimits()
}

// accept or deny an incoming production write limit
//
// use PendingProductionLimits to get the list of currently pending requests
func (e *LPP) ApproveOrDenyProductionLimit(msgCounter model.MsgCounterType, approve bool, reason string) {
	e.ApproveOrDenyLimit(msgCounter, approve, reason)
}

// Scenario 2

// return Failsafe limit for the produced active (real) power of the
// Controllable System. This limit becomes activated in "init" state or "failsafe state".
func (e *LPP) FailsafeProductionActivePowerLimit() (float64, bool, error) {
	return e.FailsafeActivePowerLimit()
}

// set Failsafe limit for the produced active (real) power of the
// Controllable System. This limit becomes activated in "init" state or "failsafe state".
func (e *LPP) SetFailsafeProductionActivePowerLimit(value float64, changeable bool) error {
	return e.SetFailsafeActivePowerLimit(value, changeable)
}

// Scenario 4

// return nominal maximum active (real) power the Controllable System is allowed to produce.
func (e *LPP) ProductionNominalMax() (float64, error) {
	return e.NominalMax()
}

// set nominal maximum active (real) power the Controllable System is allowed to produce.
func (e *LPP) SetProductionNominalMax(value float64) error {
	return e.SetNominalMax(value)
}
