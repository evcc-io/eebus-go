package opev

import (
	"github.com/evcc-io/eebus-go/api"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/eebus-go/usecases/cem/internal/evlimit"
	"github.com/evcc-io/eebus-go/usecases/internal"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

type OPEV struct {
	*evlimit.EVLimit
}

var _ ucapi.CemOPEVInterface = (*OPEV)(nil)

// Add support for the Overload Protection by EV Charging Current Curtailment (OPEV) use case
// as a CEM actor
//
// Parameters:
//   - localEntity: The local entity which should support the use case
//   - eventCB: The callback to be called when an event is triggered (optional, can be nil)
func NewOPEV(localEntity spineapi.EntityLocalInterface, eventCB api.EntityEventCallback) *OPEV {
	return &OPEV{
		EVLimit: evlimit.New(
			localEntity,
			eventCB,
			model.UseCaseNameTypeOverloadProtectionByEVChargingCurrentCurtailment,
			model.LoadControlCategoryTypeObligation,
			model.ScopeTypeTypeOverloadProtection,
			true,
			UseCaseSupportUpdate,
			DataUpdateCurrentLimits,
			DataUpdateLimit,
		),
	}
}

// send obligation limits together with OSCEV recommendation limits to the remote EV in a single message
//
// Use this instead of separate OPEV and OSCEV writes. On remotes without partial write
// support, separate writes can revert each other.
//
// parameters:
//   - entity: the entity of the EV
//   - obligations: phase specific OPEV limits, see WriteLoadControlLimits
//   - recommendations: phase specific OSCEV limits, may be empty
//   - resultCB: callback function for handling the result response
//
// The remote accepts or rejects both together.
//
// possible errors:
//   - ErrMissingData if no obligation limit can be written, nothing is sent then
//   - and others
func (e *OPEV) WriteLoadControlLimitsWithRecommendations(
	entity spineapi.EntityRemoteInterface,
	obligations, recommendations []ucapi.LoadLimitsPhase,
	resultCB func(result model.ResultDataType, msgCounter model.MsgCounterType),
) (*model.MsgCounterType, error) {
	if !e.IsCompatibleEntityType(entity) {
		return nil, api.ErrNoCompatibleEntity
	}

	return internal.WriteLoadControlCombinedPhaseLimits(e.LocalEntity, entity,
		internal.PhaseLimits{
			Filter: internal.PhaseLimitFilter(model.LoadControlCategoryTypeObligation, model.ScopeTypeTypeOverloadProtection),
			Limits: obligations,
		},
		internal.PhaseLimits{
			Filter: internal.PhaseLimitFilter(model.LoadControlCategoryTypeRecommendation, model.ScopeTypeTypeSelfConsumption),
			Limits: recommendations,
		}, resultCB)
}
