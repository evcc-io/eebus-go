package tout

import (
	"time"

	"github.com/evcc-io/eebus-go/features/server"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
)

func (s *CemTOUTSuite) Test_AddFeatures() {
	it, err := server.NewIncentiveTable(s.sut.LocalEntity)
	assert.Nil(s.T(), err)

	descriptions, err := it.GetDescriptionsForFilter(model.TariffDescriptionDataType{})
	assert.Nil(s.T(), err)
	assert.Len(s.T(), descriptions, 6)
	for i, d := range descriptions {
		assert.Equal(s.T(), allTariffs[i].id, *d.TariffDescription.TariffId)
		assert.Equal(s.T(), allTariffs[i].scope, *d.TariffDescription.ScopeType)
		assert.True(s.T(), *d.TariffDescription.TariffWriteable)
		assert.False(s.T(), *d.TariffDescription.UpdateRequired)
		assert.True(s.T(), *d.TariffDescription.SlotIdSupport)
	}

	constraints, err := it.GetConstraints()
	assert.Nil(s.T(), err)
	assert.Len(s.T(), constraints, 6)
	assert.Equal(s.T(), model.TierCountType(5), *constraints[0].TariffConstraints.MaxTiersPerTariff)
	assert.Equal(s.T(), model.TierBoundaryCountType(1), *constraints[0].TariffConstraints.MaxBoundariesPerTier)
	assert.Equal(s.T(), model.IncentiveCountType(1), *constraints[0].TariffConstraints.MaxIncentivesPerTier)
	assert.Equal(s.T(), model.TimeSlotCountType(maxSlots), *constraints[0].IncentiveSlotConstraints.SlotCountMax)

	ops := s.localFeature.Operations()
	assert.True(s.T(), ops[model.FunctionTypeIncentiveTableDescriptionData].Write())
	assert.False(s.T(), ops[model.FunctionTypeIncentiveTableConstraintsData].Write())
	assert.True(s.T(), ops[model.FunctionTypeIncentiveTableData].Write())
}

func (s *CemTOUTSuite) Test_ConsumptionOnly() {
	sut := NewTOUT(s.sut.LocalEntity, nil, false)
	assert.Len(s.T(), sut.tariffs, 3)
	for _, t := range sut.tariffs {
		assert.False(s.T(), t.production)
	}
}

func (s *CemTOUTSuite) Test_isResponsible() {
	assert.False(s.T(), s.sut.isResponsible(s.energyBroker, 1))

	s.announce([]model.UseCaseScenarioSupportType{1, 2}, []model.UseCaseScenarioSupportType{3})
	assert.True(s.T(), s.sut.isResponsible(s.energyBroker, 1))
	assert.True(s.T(), s.sut.isResponsible(s.energyBroker, 2))
	assert.False(s.T(), s.sut.isResponsible(s.energyBroker, 3))
	assert.True(s.T(), s.sut.isResponsible(s.transmissionBroker, 3))
	assert.False(s.T(), s.sut.isResponsible(s.transmissionBroker, 1))
	assert.False(s.T(), s.sut.isResponsible(nil, 1))

	// a second Energy Broker is not accepted, [TOUT] 2.2.1
	s.announce([]model.UseCaseScenarioSupportType{1}, []model.UseCaseScenarioSupportType{2})
	assert.True(s.T(), s.sut.isResponsible(s.energyBroker, 1))
	assert.False(s.T(), s.sut.isResponsible(s.transmissionBroker, 2))
}

// write through the spine write approval of the local feature
func (s *CemTOUTSuite) Test_Write() {
	s.announce([]model.UseCaseScenarioSupportType{1}, []model.UseCaseScenarioSupportType{3})
	now := time.Now().UTC().Truncate(time.Second)

	s.localFeature.HandleMessage(s.writeMsg(s.energyBroker, 1, model.CmdType{
		IncentiveTableDescriptionData: &model.IncentiveTableDescriptionDataType{
			IncentiveTableDescription: []model.IncentiveTableDescriptionType{description(1)},
		},
	}))
	assert.Eventually(s.T(), func() bool {
		_, err := s.sut.IncentiveTableDescription(model.ScopeTypeTypeIncentiveTableEnConsWithPoETF)
		return err == nil
	}, time.Second, 10*time.Millisecond)

	assert.Nil(s.T(), s.sut.RequestIncentiveTableUpdate(model.ScopeTypeTypeIncentiveTableEnConsWithPoETF))
	desc, err := s.sut.IncentiveTableDescription(model.ScopeTypeTypeIncentiveTableEnConsWithPoETF)
	assert.Nil(s.T(), err)
	assert.True(s.T(), *desc.TariffDescription.UpdateRequired)

	s.localFeature.HandleMessage(s.writeMsg(s.energyBroker, 2, model.CmdType{
		IncentiveTableData: &model.IncentiveTableDataType{
			IncentiveTable: []model.IncentiveTableType{table(1, now, false)},
		},
	}))
	assert.Eventually(s.T(), func() bool {
		_, err := s.sut.IncentiveTable(model.ScopeTypeTypeIncentiveTableEnConsWithPoETF)
		return err == nil
	}, time.Second, 10*time.Millisecond)

	// a successful update resets the update request, [TOUT-016]
	desc, err = s.sut.IncentiveTableDescription(model.ScopeTypeTypeIncentiveTableEnConsWithPoETF)
	assert.Nil(s.T(), err)
	assert.False(s.T(), *desc.TariffDescription.UpdateRequired)

	// a full write of the Transmission Broker keeps the tariffs of the Energy Broker
	s.localFeature.HandleMessage(s.writeMsg(s.transmissionBroker, 3, model.CmdType{
		IncentiveTableDescriptionData: &model.IncentiveTableDescriptionDataType{
			IncentiveTableDescription: []model.IncentiveTableDescriptionType{description(5)},
		},
	}))
	assert.Eventually(s.T(), func() bool {
		_, err := s.sut.IncentiveTableDescription(model.ScopeTypeTypeIncentiveTableEnConsWithTF)
		return err == nil
	}, time.Second, 10*time.Millisecond)
	_, err = s.sut.IncentiveTableDescription(model.ScopeTypeTypeIncentiveTableEnConsWithPoETF)
	assert.Nil(s.T(), err)

	s.localFeature.HandleMessage(s.writeMsg(s.transmissionBroker, 4, model.CmdType{
		IncentiveTableData: &model.IncentiveTableDataType{
			IncentiveTable: []model.IncentiveTableType{table(5, now, false)},
		},
	}))
	assert.Eventually(s.T(), func() bool {
		_, err := s.sut.IncentiveTable(model.ScopeTypeTypeIncentiveTableEnConsWithTF)
		return err == nil
	}, time.Second, 10*time.Millisecond)
	_, err = s.sut.IncentiveTable(model.ScopeTypeTypeIncentiveTableEnConsWithPoETF)
	assert.Nil(s.T(), err)

	// the Transmission Broker must not write the tariffs of the Energy Broker
	s.localFeature.HandleMessage(s.writeMsg(s.transmissionBroker, 5, model.CmdType{
		IncentiveTableDescriptionData: &model.IncentiveTableDescriptionDataType{
			IncentiveTableDescription: []model.IncentiveTableDescriptionType{{
				TariffDescription: &model.TariffDescriptionDataType{TariffId: util.Ptr(model.TariffIdType(1))},
				Tier:              []model.IncentiveTableDescriptionTierType{descriptionTier(7)},
			}},
		},
	}))
	time.Sleep(50 * time.Millisecond)
	desc, err = s.sut.IncentiveTableDescription(model.ScopeTypeTypeIncentiveTableEnConsWithPoETF)
	assert.Nil(s.T(), err)
	assert.Len(s.T(), desc.Tier, 2)

	assert.Contains(s.T(), s.receivedEvents(), DataUpdateIncentiveTableDescription)
	assert.Contains(s.T(), s.receivedEvents(), DataUpdateIncentiveTable)

	// no msg counter, no approval to answer
	s.sut.writeCB(&spineapi.Message{})
}

func (s *CemTOUTSuite) Test_mergeWrite() {
	s.announce([]model.UseCaseScenarioSupportType{1, 2}, []model.UseCaseScenarioSupportType{3})
	now := time.Now().UTC().Truncate(time.Second)

	descriptions := func(items ...model.IncentiveTableDescriptionType) model.CmdType {
		return model.CmdType{IncentiveTableDescriptionData: &model.IncentiveTableDescriptionDataType{IncentiveTableDescription: items}}
	}
	tables := func(items ...model.IncentiveTableType) model.CmdType {
		return model.CmdType{IncentiveTableData: &model.IncentiveTableDataType{IncentiveTable: items}}
	}

	invalid := description(3)
	invalid.Tier = nil

	for _, tc := range []struct {
		name   string
		entity spineapi.EntityRemoteInterface
		cmd    model.CmdType
	}{
		{"unknown tariff", s.energyBroker, descriptions(description(9))},
		{"not responsible", s.transmissionBroker, descriptions(description(1))},
		{"missing tariffDescription", s.energyBroker, descriptions(model.IncentiveTableDescriptionType{})},
		{"invalid tiers", s.energyBroker, descriptions(invalid)},
		{"missing tariff", s.energyBroker, tables(model.IncentiveTableType{})},
		{"slots without tiers", s.energyBroker, tables(table(1, now, false))},
		{"unsupported function", s.energyBroker, model.CmdType{IncentiveTableConstraintsData: &model.IncentiveTableConstraintsDataType{}}},
	} {
		assert.NotNil(s.T(), s.sut.mergeWrite(s.writeMsg(tc.entity, 1, tc.cmd), now), tc.name)
	}

	msg := s.writeMsg(s.energyBroker, 1, descriptions(description(1)))
	msg.FilterPartial = &model.FilterType{CmdControl: &model.CmdControlType{Partial: &model.ElementTagType{}}}
	assert.NotNil(s.T(), s.sut.mergeWrite(msg, now))

	// the merged write contains all tariffs with the server owned fields
	msg = s.writeMsg(s.energyBroker, 1, descriptions(description(2)))
	assert.Nil(s.T(), s.sut.mergeWrite(msg, now))
	merged := msg.Cmd.IncentiveTableDescriptionData.IncentiveTableDescription
	assert.Len(s.T(), merged, 6)
	assert.Equal(s.T(), model.ScopeTypeTypeIncentiveTableEnProdWithPoETF, *merged[1].TariffDescription.ScopeType)
	assert.Len(s.T(), merged[1].Tier, 2)

	// the feature data is unchanged until spine applies the approved write
	_, err := s.sut.IncentiveTableDescription(model.ScopeTypeTypeIncentiveTableEnProdWithPoETF)
	assert.NotNil(s.T(), err)
}
