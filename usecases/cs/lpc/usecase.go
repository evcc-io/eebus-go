package lpc

import (
	"github.com/evcc-io/eebus-go/api"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/eebus-go/usecases/cs/internal/powerlimit"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

type LPC struct {
	*powerlimit.PowerLimit
}

var _ ucapi.CsLPCInterface = (*LPC)(nil)

// Add support for the Limitation of Power Consumption (LPC) use case
// as a Controllable System actor
//
// Note: if the Monitoring of Power Consumption (MPC) or Monitoring of Grid Connection Point (MGCP) will be supported, add them first
//
// Parameters:
//   - localEntity: The local entity which should support the use case
//   - eventCB: The callback to be called when an event is triggered (optional, can be nil)
func NewLPC(localEntity spineapi.EntityLocalInterface, eventCB api.EntityEventCallback) *LPC {
	return &LPC{
		PowerLimit: powerlimit.New(localEntity, eventCB, powerlimit.Config{
			Name:                               "LPC",
			UseCase:                            model.UseCaseNameTypeLimitationOfPowerConsumption,
			Direction:                          model.EnergyDirectionTypeConsume,
			FailsafeLimitKey:                   model.DeviceConfigurationKeyNameTypeFailsafeConsumptionActivePowerLimit,
			PowerNominalMax:                    model.ElectricalConnectionCharacteristicTypeTypePowerConsumptionNominalMax,
			ContractualNominalMax:              model.ElectricalConnectionCharacteristicTypeTypeContractualConsumptionNominalMax,
			UseCaseSupportUpdate:               UseCaseSupportUpdate,
			DataUpdateLimit:                    DataUpdateLimit,
			LimitWriteApprovalRequired:         LimitWriteApprovalRequired,
			ConfigurationWriteApprovalRequired: ConfigurationWriteApprovalRequired,
			DataUpdateFailsafeLimit:            DataUpdateFailsafeConsumptionActivePowerLimit,
			DataUpdateFailsafeDurationMinimum:  DataUpdateFailsafeDurationMinimum,
			DataUpdateHeartbeat:                DataUpdateHeartbeat,
		}),
	}
}

// Scenario 1

// return the current consumption limit data
func (e *LPC) ConsumptionLimit() (ucapi.LoadLimit, error) {
	return e.Limit()
}

// set the current consumption limit data
func (e *LPC) SetConsumptionLimit(limit ucapi.LoadLimit) error {
	return e.SetLimit(limit)
}

// return the currently pending incoming consumption write limits
func (e *LPC) PendingConsumptionLimits() map[model.MsgCounterType]ucapi.LoadLimit {
	return e.PendingLimits()
}

// accept or deny an incoming consumption write limit
//
// use PendingConsumptionLimits to get the list of currently pending requests
func (e *LPC) ApproveOrDenyConsumptionLimit(msgCounter model.MsgCounterType, approve bool, reason string) {
	e.ApproveOrDenyLimit(msgCounter, approve, reason)
}

// Scenario 2

// return Failsafe limit for the consumed active (real) power of the
// Controllable System. This limit becomes activated in "init" state or "failsafe state".
func (e *LPC) FailsafeConsumptionActivePowerLimit() (float64, bool, error) {
	return e.FailsafeActivePowerLimit()
}

// set Failsafe limit for the consumed active (real) power of the
// Controllable System. This limit becomes activated in "init" state or "failsafe state".
func (e *LPC) SetFailsafeConsumptionActivePowerLimit(value float64, changeable bool) error {
	return e.SetFailsafeActivePowerLimit(value, changeable)
}

// Scenario 4

// return nominal maximum active (real) power the Controllable System is allowed to consume.
func (e *LPC) ConsumptionNominalMax() (float64, error) {
	return e.NominalMax()
}

// set nominal maximum active (real) power the Controllable System is allowed to consume.
func (e *LPC) SetConsumptionNominalMax(value float64) error {
	return e.SetNominalMax(value)
}
