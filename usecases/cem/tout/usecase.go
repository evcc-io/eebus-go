package tout

import (
	"errors"
	"reflect"
	"slices"
	"time"

	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/server"
	ucapi "github.com/evcc-io/eebus-go/usecases/api"
	"github.com/evcc-io/eebus-go/usecases/usecase"
	"github.com/evcc-io/ship-go/logging"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
)

const (
	maxTiers      = 5          // [TOUT-003]: SHALL support 3, SHOULD support 5 tiers
	maxBoundaries = 1          // Table 20 maxBoundariesPerTier
	maxIncentives = 1          // Table 20 maxIncentivesPerTier
	maxSlots      = 7 * 24 * 4 // the spec gives no value, allow 7 days of 15 minute slots
)

type tariff struct {
	id         model.TariffIdType
	scope      model.ScopeTypeType
	scenario   uint
	production bool
}

var allTariffs = []tariff{
	{1, model.ScopeTypeTypeIncentiveTableEnConsWithPoETF, 1, false},
	{2, model.ScopeTypeTypeIncentiveTableEnProdWithPoETF, 1, true},
	{3, model.ScopeTypeTypeIncentiveTableEnConsWithPoE, 2, false},
	{4, model.ScopeTypeTypeIncentiveTableEnProdWithPoE, 2, true},
	{5, model.ScopeTypeTypeIncentiveTableEnConsWithTF, 3, false},
	{6, model.ScopeTypeTypeIncentiveTableEnProdWithTF, 3, true},
}

type TOUT struct {
	*usecase.UseCaseBase

	tariffs []tariff
}

var _ ucapi.CemTOUTInterface = (*TOUT)(nil)

// Add support for the Time of Use Tariff (TOUT) use case as a CEM actor; offer the production
// tariffs only if the building has energy producing appliances, eventCB is optional
func NewTOUT(localEntity spineapi.EntityLocalInterface, eventCB api.EntityEventCallback, production bool) *TOUT {
	validActorTypes := []model.UseCaseActorType{
		model.UseCaseActorTypeEnergyBroker,
		actorTypeTransmissionBroker,
	}
	useCaseScenarios := []api.UseCaseScenario{
		{Scenario: model.UseCaseScenarioSupportType(1), Mandatory: true},
		{Scenario: model.UseCaseScenarioSupportType(2), Mandatory: true},
		{Scenario: model.UseCaseScenarioSupportType(3), Mandatory: true},
	}

	usecase := usecase.NewUseCaseBase(
		localEntity,
		model.UseCaseActorTypeCEM,
		useCaseName,
		"1.0.0",
		"release",
		useCaseScenarios,
		eventCB,
		UseCaseSupportUpdate,
		validActorTypes,
		nil,
		true,
	)

	uc := &TOUT{UseCaseBase: usecase}
	for _, t := range allTariffs {
		if production || !t.production {
			uc.tariffs = append(uc.tariffs, t)
		}
	}

	_ = localEntity.Device().Events().Subscribe(uc)

	return uc
}

func (e *TOUT) AddFeatures() error {
	f := e.LocalEntity.GetOrAddFeature(model.FeatureTypeTypeIncentiveTable, model.RoleTypeServer)
	if f == nil {
		return errors.New("could not add feature: " + string(model.FeatureTypeTypeIncentiveTable))
	}

	f.AddFunctionType(model.FunctionTypeIncentiveTableDescriptionData, true, true)
	f.AddFunctionType(model.FunctionTypeIncentiveTableConstraintsData, true, false)
	f.AddFunctionType(model.FunctionTypeIncentiveTableData, true, true)
	if err := f.AddWriteApprovalCallback(e.writeCB); err != nil {
		return err
	}

	it, err := server.NewIncentiveTable(e.LocalEntity)
	if err != nil {
		return err
	}

	var descriptions []model.IncentiveTableDescriptionType
	var constraints []model.IncentiveTableConstraintsType
	for _, t := range e.tariffs {
		descriptions = append(descriptions, model.IncentiveTableDescriptionType{
			TariffDescription: &model.TariffDescriptionDataType{
				TariffId:        util.Ptr(t.id),
				TariffWriteable: util.Ptr(true),
				UpdateRequired:  util.Ptr(false),
				ScopeType:       util.Ptr(t.scope),
				SlotIdSupport:   util.Ptr(true),
			},
		})
		constraints = append(constraints, model.IncentiveTableConstraintsType{
			Tariff: &model.TariffDataType{TariffId: util.Ptr(t.id)},
			TariffConstraints: &model.TariffOverallConstraintsDataType{
				MaxTiersPerTariff:    util.Ptr(model.TierCountType(maxTiers)),
				MaxBoundariesPerTier: util.Ptr(model.TierBoundaryCountType(maxBoundaries)),
				MaxIncentivesPerTier: util.Ptr(model.IncentiveCountType(maxIncentives)),
			},
			IncentiveSlotConstraints: &model.TimeTableConstraintsDataType{
				SlotCountMax: util.Ptr(model.TimeSlotCountType(maxSlots)),
			},
		})
	}
	it.SetDescriptions(descriptions)
	it.SetConstraints(constraints)

	return nil
}

func (e *TOUT) tariffForId(id *model.TariffIdType) (tariff, bool) {
	for _, t := range e.tariffs {
		if id != nil && t.id == *id {
			return t, true
		}
	}
	return tariff{}, false
}

func indexOf(descriptions []model.IncentiveTableDescriptionType, id model.TariffIdType) int {
	return slices.IndexFunc(descriptions, func(d model.IncentiveTableDescriptionType) bool {
		return d.TariffDescription.TariffId != nil && *d.TariffDescription.TariffId == id
	})
}

// set updateRequired on a copy, the tariff description is shared with the feature data
func setUpdateRequired(description *model.IncentiveTableDescriptionType, value bool) {
	td := *description.TariffDescription
	td.UpdateRequired = util.Ptr(value)
	description.TariffDescription = &td
}

// only the first remote entity of each broker actor may write ([TOUT] 2.2.1),
// scenarios 1 and 2 belong to the Energy Broker, scenario 3 to the Transmission Broker
func (e *TOUT) isResponsible(entity spineapi.EntityRemoteInterface, scenario uint) bool {
	actorScenarios := []uint{1, 2}
	if scenario == 3 {
		actorScenarios = []uint{3}
	}

	for _, item := range e.RemoteEntitiesScenarios() {
		if !slices.ContainsFunc(item.Scenarios, func(s uint) bool { return slices.Contains(actorScenarios, s) }) {
			continue
		}
		return entity != nil && reflect.DeepEqual(item.Entity.Address(), entity.Address()) &&
			slices.Contains(item.Scenarios, scenario)
	}

	return false
}

// callback invoked on incoming write messages to the IncentiveTable server feature
func (e *TOUT) writeCB(msg *spineapi.Message) {
	// without a msg counter spine has no pending approval to answer
	if msg.RequestHeader == nil || msg.RequestHeader.MsgCounter == nil {
		return
	}

	result := model.ErrorType{ErrorNumber: model.ErrorNumberType(0)}
	if err := e.mergeWrite(msg, time.Now()); err != nil {
		logging.Log().Debugf("TOUT writeCB: %s", err.Error())
		result.ErrorNumber = model.ErrorNumberType(7)
		result.Description = util.Ptr(model.DescriptionType(err.Error()))
	}

	f := e.LocalEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeIncentiveTable, model.RoleTypeServer)
	f.ApproveOrDenyWrite(msg, result)
}

// validate the write and replace its data with the merged function data: a full write only replaces
// the writer's own tariffs, like the delete-add pattern of spec 3.4.1.4.1.2
func (e *TOUT) mergeWrite(msg *spineapi.Message, now time.Time) error {
	if msg.FilterPartial != nil || msg.FilterDelete != nil {
		return errors.New("partial write not supported")
	}

	it, err := server.NewIncentiveTable(e.LocalEntity)
	if err != nil {
		return err
	}

	descriptions, err := it.GetDescriptionsForFilter(model.TariffDescriptionDataType{})
	if err != nil {
		return err
	}

	writable := func(id *model.TariffIdType) (tariff, int, error) {
		t, ok := e.tariffForId(id)
		if !ok {
			return t, 0, errors.New("unknown tariff")
		}
		if !e.isResponsible(msg.EntityRemote, t.scenario) {
			return t, 0, errors.New("not the responsible broker for this tariff")
		}
		index := indexOf(descriptions, t.id)
		if index < 0 {
			return t, 0, api.ErrDataNotAvailable
		}
		return t, index, nil
	}

	switch {
	case msg.Cmd.IncentiveTableDescriptionData != nil:
		for _, item := range msg.Cmd.IncentiveTableDescriptionData.IncentiveTableDescription {
			if item.TariffDescription == nil {
				return errors.New("missing tariffDescription")
			}
			_, index, err := writable(item.TariffDescription.TariffId)
			if err != nil {
				return err
			}
			if err := validateDescription(item.Tier); err != nil {
				return err
			}
			descriptions[index].Tier = item.Tier
			setUpdateRequired(&descriptions[index], false)
		}
		msg.Cmd.IncentiveTableDescriptionData.IncentiveTableDescription = descriptions

	case msg.Cmd.IncentiveTableData != nil:
		tables, _ := it.GetData()
		tables = slices.Clone(tables)
		for _, item := range msg.Cmd.IncentiveTableData.IncentiveTable {
			if item.Tariff == nil {
				return errors.New("missing tariff")
			}
			t, index, err := writable(item.Tariff.TariffId)
			if err != nil {
				return err
			}
			if err := validateTable(item, descriptions[index].Tier, t.production, now); err != nil {
				return err
			}
			tables = slices.DeleteFunc(tables, func(table model.IncentiveTableType) bool {
				return table.Tariff != nil && table.Tariff.TariffId != nil && *table.Tariff.TariffId == t.id
			})
			tables = append(tables, item)
			setUpdateRequired(&descriptions[index], false)
		}
		msg.Cmd.IncentiveTableData.IncentiveTable = tables
		it.SetDescriptions(descriptions)

	default:
		return errors.New("unsupported function")
	}

	return nil
}
