package systemfunction

import (
	"errors"

	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/client"
	usecase "github.com/evcc-io/eebus-go/usecases/usecase"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

// SystemFunction implements the Configuration Appliance actor shared by the
// CRCSF, CRHSF and CDSF use cases, which differ in the HVAC system function
// and the data CDSF adds through an Extension
type SystemFunction struct {
	*usecase.UseCaseBase

	systemFunction     model.HvacSystemFunctionTypeType
	operationModeEvent api.EventType
	ext                *Extension
}

// Extension adapts the shared actor to a use case with another remote actor
// and additional data; nil hooks are skipped
type Extension struct {
	ActorType  model.UseCaseActorType
	EntityType model.EntityTypeType
	Scenarios  []api.UseCaseScenario

	// called after the shared requests when a remote entity is connected
	Connected func(hvac *client.Hvac)
	// called after the shared requests when the system function descriptions are updated
	DescriptionDataUpdate func(hvac *client.Hvac)
	// called for data updates the shared actor does not handle
	DataUpdate func(payload spineapi.EventPayload)
}

// New creates the shared actor, a nil ext keeps the HVAC room actor of CRCSF and CRHSF
func New(
	localEntity spineapi.EntityLocalInterface,
	eventCB api.EntityEventCallback,
	useCaseName model.UseCaseNameType,
	systemFunction model.HvacSystemFunctionTypeType,
	useCaseSupportEvent, operationModeEvent api.EventType,
	ext *Extension,
) *SystemFunction {
	validActorTypes := []model.UseCaseActorType{model.UseCaseActorTypeHVACRoom}
	validEntityTypes := []model.EntityTypeType{model.EntityTypeTypeHvacRoom}
	useCaseScenarios := []api.UseCaseScenario{
		{
			Scenario:       model.UseCaseScenarioSupportType(1),
			Mandatory:      true,
			ServerFeatures: []model.FeatureTypeType{model.FeatureTypeTypeHvac},
		},
	}
	if ext != nil {
		validActorTypes = []model.UseCaseActorType{ext.ActorType}
		validEntityTypes = []model.EntityTypeType{ext.EntityType}
		useCaseScenarios = ext.Scenarios
	} else {
		ext = &Extension{}
	}

	usecase := usecase.NewUseCaseBase(
		localEntity,
		model.UseCaseActorTypeConfigurationAppliance,
		useCaseName,
		"1.0.0",
		"release",
		useCaseScenarios,
		eventCB,
		useCaseSupportEvent,
		validActorTypes,
		validEntityTypes,
		false)

	uc := &SystemFunction{
		UseCaseBase:        usecase,
		systemFunction:     systemFunction,
		operationModeEvent: operationModeEvent,
		ext:                ext,
	}

	_ = localEntity.Device().Events().Subscribe(uc)

	return uc
}

func (e *SystemFunction) AddFeatures() error {
	// client features
	var clientFeatures = []model.FeatureTypeType{
		model.FeatureTypeTypeGeneric,
	}
	for _, feature := range clientFeatures {
		if f := e.LocalEntity.GetOrAddFeature(feature, model.RoleTypeClient); f == nil {
			return errors.New("could not add feature: " + string(feature))
		}
	}

	return nil
}
