package systemfunction

import (
	"errors"

	"github.com/evcc-io/eebus-go/api"
	usecase "github.com/evcc-io/eebus-go/usecases/usecase"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
)

// SystemFunction implements the Configuration Appliance actor shared by the
// CRCSF and CRHSF use cases, which differ only in the HVAC system function
type SystemFunction struct {
	*usecase.UseCaseBase

	systemFunction     model.HvacSystemFunctionTypeType
	operationModeEvent api.EventType
}

func New(
	localEntity spineapi.EntityLocalInterface,
	eventCB api.EntityEventCallback,
	useCaseName model.UseCaseNameType,
	systemFunction model.HvacSystemFunctionTypeType,
	useCaseSupportEvent, operationModeEvent api.EventType,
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
