package lpc

import (
	"time"

	"github.com/evcc-io/eebus-go/usecases/internal"
	spineapi "github.com/evcc-io/spine-go/api"
	spinemocks "github.com/evcc-io/spine-go/mocks"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func (s *CsLPCSuite) Test_loadControlServerAndLimitId() {
	lc, _, err := s.sut.loadControlServerAndLimitId()
	assert.NotNil(s.T(), lc)
	assert.Nil(s.T(), err)

	f := s.sut.LocalEntity.FeatureOfTypeAndRole(model.FeatureTypeTypeLoadControl, model.RoleTypeServer)
	f.UpdateData(model.FunctionTypeLoadControlLimitDescriptionListData, &model.LoadControlLimitDescriptionListDataType{}, nil, nil)
	lc, _, err = s.sut.loadControlServerAndLimitId()
	assert.NotNil(s.T(), lc)
	assert.NotNil(s.T(), err)

	s.sut.LocalEntity = nil
	lc, _, err = s.sut.loadControlServerAndLimitId()
	assert.Nil(s.T(), lc)
	assert.NotNil(s.T(), err)
}

func (s *CsLPCSuite) Test_loadControlWriteCB() {
	msg0 := &spineapi.Message{}

	s.sut.loadControlWriteCB(msg0)
	assert.False(s.T(), s.eventCalled)

	msg1 := &spineapi.Message{
		RequestHeader: &model.HeaderType{
			MsgCounter: util.Ptr(model.MsgCounterType(500)),
		},
		Cmd: model.CmdType{
			LoadControlLimitListData: &model.LoadControlLimitListDataType{},
		},
		DeviceRemote: s.remoteDevice,
		EntityRemote: s.monitoredEntity,
	}

	s.sut.loadControlWriteCB(msg1)
	assert.False(s.T(), s.eventCalled)

	msg2 := &spineapi.Message{
		RequestHeader: &model.HeaderType{
			MsgCounter: util.Ptr(model.MsgCounterType(501)),
		},
		Cmd: model.CmdType{
			LoadControlLimitListData: &model.LoadControlLimitListDataType{
				LoadControlLimitData: []model.LoadControlLimitDataType{},
			},
		},
		DeviceRemote: s.remoteDevice,
		EntityRemote: s.monitoredEntity,
	}

	s.sut.loadControlWriteCB(msg2)
	assert.False(s.T(), s.eventCalled)

	msg3 := &spineapi.Message{
		RequestHeader: &model.HeaderType{
			MsgCounter: util.Ptr(model.MsgCounterType(502)),
		},
		Cmd: model.CmdType{
			LoadControlLimitListData: &model.LoadControlLimitListDataType{
				LoadControlLimitData: []model.LoadControlLimitDataType{
					{},
				},
			},
		},
		DeviceRemote: s.remoteDevice,
		EntityRemote: s.monitoredEntity,
	}

	s.sut.loadControlWriteCB(msg3)
	assert.False(s.T(), s.eventCalled)

	msg4 := &spineapi.Message{
		RequestHeader: &model.HeaderType{
			MsgCounter: util.Ptr(model.MsgCounterType(503)),
		},
		Cmd: model.CmdType{
			LoadControlLimitListData: &model.LoadControlLimitListDataType{
				LoadControlLimitData: []model.LoadControlLimitDataType{
					{
						LimitId:       util.Ptr(model.LoadControlLimitIdType(0)),
						IsLimitActive: util.Ptr(true),
						Value:         model.NewScaledNumberType(1000),
						TimePeriod:    model.NewTimePeriodTypeWithRelativeEndTime(time.Minute * 2),
					},
				},
			},
		},
		DeviceRemote: s.remoteDevice,
		EntityRemote: s.monitoredEntity,
	}

	s.sut.loadControlWriteCB(msg4)
	assert.True(s.T(), s.eventCalled)
	s.eventCalled = false

	msg5 := &spineapi.Message{
		RequestHeader: &model.HeaderType{
			MsgCounter: util.Ptr(model.MsgCounterType(504)),
		},
		Cmd: model.CmdType{
			Filter: []model.FilterType{
				{
					CmdControl: &model.CmdControlType{
						Partial: util.Ptr(model.ElementTagType{}),
					},
				},
			},
			LoadControlLimitListData: &model.LoadControlLimitListDataType{
				LoadControlLimitData: []model.LoadControlLimitDataType{
					{
						LimitId:       util.Ptr(model.LoadControlLimitIdType(0)),
						IsLimitActive: util.Ptr(true),
						Value:         model.NewScaledNumberType(5000),
						TimePeriod:    model.NewTimePeriodTypeWithRelativeEndTime(time.Hour * 3),
					},
				},
			},
		},
		DeviceRemote: s.remoteDevice,
		EntityRemote: s.monitoredEntity,
	}

	s.sut.loadControlWriteCB(msg5)
	assert.True(s.T(), s.eventCalled)
	s.eventCalled = false
}

func (s *CsLPCSuite) Test_deviceConfigurationWriteCB() {
	// Header missing
	msg := &spineapi.Message{}
	s.sut.deviceConfigurationWriteCB(msg)
	assert.False(s.T(), s.eventCalled)

	// MsgCounter missing
	msg = &spineapi.Message{RequestHeader: &model.HeaderType{}}
	s.sut.deviceConfigurationWriteCB(msg)
	assert.False(s.T(), s.eventCalled)

	// Message is invalid (DeviceConfigurationKeyValueData missing)
	msg = &spineapi.Message{
		RequestHeader: &model.HeaderType{
			MsgCounter: util.Ptr(model.MsgCounterType(600)),
		},
		Cmd: model.CmdType{
			DeviceConfigurationKeyValueListData: &model.DeviceConfigurationKeyValueListDataType{},
		},
		DeviceRemote: s.remoteDevice,
		EntityRemote: s.monitoredEntity,
	}
	s.sut.deviceConfigurationWriteCB(msg)
	assert.False(s.T(), s.eventCalled)

	// Unrelated KeyId
	msg = &spineapi.Message{
		RequestHeader: &model.HeaderType{
			MsgCounter: util.Ptr(model.MsgCounterType(603)),
		},
		Cmd: model.CmdType{
			DeviceConfigurationKeyValueListData: &model.DeviceConfigurationKeyValueListDataType{
				DeviceConfigurationKeyValueData: []model.DeviceConfigurationKeyValueDataType{
					{
						KeyId: util.Ptr(model.DeviceConfigurationKeyIdType(2)),
					},
				},
			},
		},
		DeviceRemote: s.remoteDevice,
		EntityRemote: s.monitoredEntity,
	}
	s.sut.deviceConfigurationWriteCB(msg)
	assert.False(s.T(), s.eventCalled)

	// Failsafe consumption active power limit write -> approval required.
	msg = &spineapi.Message{
		RequestHeader: &model.HeaderType{
			MsgCounter: util.Ptr(model.MsgCounterType(603)),
		},
		Cmd: model.CmdType{
			DeviceConfigurationKeyValueListData: &model.DeviceConfigurationKeyValueListDataType{
				DeviceConfigurationKeyValueData: []model.DeviceConfigurationKeyValueDataType{
					{
						KeyId: util.Ptr(model.DeviceConfigurationKeyIdType(0)),
					},
				},
			},
		},
		DeviceRemote: s.remoteDevice,
		EntityRemote: s.monitoredEntity,
	}
	s.sut.deviceConfigurationWriteCB(msg)
	assert.True(s.T(), s.eventCalled)
	s.eventCalled = false

	// Failsafe duration minimum write -> approval required.
	msg = &spineapi.Message{
		RequestHeader: &model.HeaderType{
			MsgCounter: util.Ptr(model.MsgCounterType(604)),
		},
		Cmd: model.CmdType{
			DeviceConfigurationKeyValueListData: &model.DeviceConfigurationKeyValueListDataType{
				DeviceConfigurationKeyValueData: []model.DeviceConfigurationKeyValueDataType{
					{
						KeyId: util.Ptr(model.DeviceConfigurationKeyIdType(1)),
					},
				},
			},
		},
		DeviceRemote: s.remoteDevice,
		EntityRemote: s.monitoredEntity,
	}
	s.sut.deviceConfigurationWriteCB(msg)
	assert.True(s.T(), s.eventCalled)
	s.eventCalled = false
}

func (s *CsLPCSuite) Test_UpdateUseCaseAvailability() {
	s.sut.UpdateUseCaseAvailability(true)
}

func (s *CsLPCSuite) Test_PendingWritesRemovedOnDisconnect() {
	limitMsg := &spineapi.Message{
		RequestHeader: &model.HeaderType{
			MsgCounter: util.Ptr(model.MsgCounterType(700)),
		},
		Cmd: model.CmdType{
			LoadControlLimitListData: &model.LoadControlLimitListDataType{
				LoadControlLimitData: []model.LoadControlLimitDataType{
					{
						LimitId:       util.Ptr(model.LoadControlLimitIdType(0)),
						IsLimitActive: util.Ptr(true),
						Value:         model.NewScaledNumberType(1000),
						TimePeriod:    model.NewTimePeriodTypeWithRelativeEndTime(time.Minute * 2),
					},
				},
			},
		},
		DeviceRemote: s.remoteDevice,
		EntityRemote: s.monitoredEntity,
	}
	configMsg := &spineapi.Message{
		RequestHeader: &model.HeaderType{
			MsgCounter: util.Ptr(model.MsgCounterType(701)),
		},
		Cmd: model.CmdType{
			DeviceConfigurationKeyValueListData: &model.DeviceConfigurationKeyValueListDataType{
				DeviceConfigurationKeyValueData: []model.DeviceConfigurationKeyValueDataType{
					{
						KeyId: util.Ptr(model.DeviceConfigurationKeyIdType(0)),
						Value: &model.DeviceConfigurationKeyValueValueType{
							ScaledNumber: model.NewScaledNumberType(1000),
						},
					},
				},
			},
		},
		DeviceRemote: s.remoteDevice,
		EntityRemote: s.monitoredEntity,
	}

	s.sut.loadControlWriteCB(limitMsg)
	s.sut.deviceConfigurationWriteCB(configMsg)
	assert.Equal(s.T(), 1, len(s.sut.PendingConsumptionLimits()))
	assert.Equal(s.T(), 1, len(s.sut.PendingDeviceConfigurations()))

	s.sut.HandleEvent(spineapi.EventPayload{
		Ski:        remoteSki,
		Device:     s.remoteDevice,
		EventType:  spineapi.EventTypeDeviceChange,
		ChangeType: spineapi.ElementChangeRemove,
	})
	assert.Equal(s.T(), 0, len(s.sut.PendingConsumptionLimits()))
	assert.Equal(s.T(), 0, len(s.sut.PendingDeviceConfigurations()))

	// message counters restart after a reconnect, a reused counter must require approval again
	s.eventCalled = false
	s.sut.loadControlWriteCB(limitMsg)
	assert.True(s.T(), s.eventCalled)
	assert.Equal(s.T(), 1, len(s.sut.PendingConsumptionLimits()))

	s.eventCalled = false
	s.sut.deviceConfigurationWriteCB(configMsg)
	assert.True(s.T(), s.eventCalled)
	assert.Equal(s.T(), 1, len(s.sut.PendingDeviceConfigurations()))
}

func (s *CsLPCSuite) Test_writeCB_DenyMalformed() {
	denied := make(chan struct{}, 1)
	sender := spinemocks.NewSenderInterface(s.T())
	sender.EXPECT().ResultError(mock.Anything, mock.Anything, mock.MatchedBy(func(e *model.ErrorType) bool {
		return e.ErrorNumber == model.ErrorNumberType(7)
	})).Run(func(*model.HeaderType, *model.FeatureAddressType, *model.ErrorType) {
		denied <- struct{}{}
	}).Return(nil).Times(2)
	device := spinemocks.NewDeviceRemoteInterface(s.T())
	device.EXPECT().Sender().Return(sender)
	feature := spinemocks.NewFeatureRemoteInterface(s.T())
	feature.EXPECT().Device().Return(device)

	writes := []struct {
		feature spineapi.FeatureLocalInterface
		cmd     model.CmdType
	}{
		{s.loadControlFeature, model.CmdType{
			LoadControlLimitListData: &model.LoadControlLimitListDataType{},
		}},
		{s.deviceConfigurationFeature, model.CmdType{
			DeviceConfigurationKeyValueListData: &model.DeviceConfigurationKeyValueListDataType{
				DeviceConfigurationKeyValueData: []model.DeviceConfigurationKeyValueDataType{{}},
			},
		}},
	}

	for i, w := range writes {
		msg := &spineapi.Message{
			RequestHeader: &model.HeaderType{
				MsgCounter: util.Ptr(model.MsgCounterType(800 + i)),
			},
			CmdClassifier: model.CmdClassifierTypeWrite,
			Cmd:           w.cmd,
			FeatureRemote: feature,
			DeviceRemote:  s.remoteDevice,
			EntityRemote:  s.monitoredEntity,
		}
		assert.Nil(s.T(), w.feature.HandleMessage(msg))

		select {
		case <-denied:
		case <-time.After(time.Second):
			s.T().Fatalf("write %d not denied", i)
		}
	}
	assert.False(s.T(), s.eventCalled)
}

func (s *CsLPCSuite) Test_PendingWritesExpire() {
	timeout := internal.WriteApprovalTimeout
	internal.WriteApprovalTimeout = 10 * time.Millisecond
	defer func() { internal.WriteApprovalTimeout = timeout }()

	limitMsg := &spineapi.Message{
		RequestHeader: &model.HeaderType{
			MsgCounter: util.Ptr(model.MsgCounterType(900)),
		},
		Cmd: model.CmdType{
			LoadControlLimitListData: &model.LoadControlLimitListDataType{
				LoadControlLimitData: []model.LoadControlLimitDataType{
					{
						LimitId:       util.Ptr(model.LoadControlLimitIdType(0)),
						IsLimitActive: util.Ptr(true),
						Value:         model.NewScaledNumberType(1000),
					},
				},
			},
		},
		DeviceRemote: s.remoteDevice,
		EntityRemote: s.monitoredEntity,
	}
	configMsg := &spineapi.Message{
		RequestHeader: &model.HeaderType{
			MsgCounter: util.Ptr(model.MsgCounterType(901)),
		},
		Cmd: model.CmdType{
			DeviceConfigurationKeyValueListData: &model.DeviceConfigurationKeyValueListDataType{
				DeviceConfigurationKeyValueData: []model.DeviceConfigurationKeyValueDataType{
					{
						KeyId: util.Ptr(model.DeviceConfigurationKeyIdType(0)),
						Value: &model.DeviceConfigurationKeyValueValueType{
							ScaledNumber: model.NewScaledNumberType(1000),
						},
					},
				},
			},
		},
		DeviceRemote: s.remoteDevice,
		EntityRemote: s.monitoredEntity,
	}

	s.sut.loadControlWriteCB(limitMsg)
	s.sut.deviceConfigurationWriteCB(configMsg)
	assert.Equal(s.T(), 1, len(s.sut.PendingConsumptionLimits()))
	assert.Equal(s.T(), 1, len(s.sut.PendingDeviceConfigurations()))

	// spine has rejected both writes after the timeout, so they are no longer pending
	sut := s.sut // the condition goroutine may outlive the assertion
	assert.Eventually(s.T(), func() bool {
		return len(sut.PendingConsumptionLimits()) == 0 && len(sut.PendingDeviceConfigurations()) == 0
	}, time.Second, 10*time.Millisecond)
}
