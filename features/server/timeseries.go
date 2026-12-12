package server

import (
	"errors"
	"slices"

	"github.com/evcc-io/eebus-go/api"
	"github.com/evcc-io/eebus-go/features/internal"
	spineapi "github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/util"
)

type TimeSeries struct {
	*Feature

	*internal.TimeSeriesCommon
}

var _ api.TimeSeriesServerInterface = (*TimeSeries)(nil)

func NewTimeSeries(localEntity spineapi.EntityLocalInterface) (*TimeSeries, error) {
	feature, err := NewFeature(model.FeatureTypeTypeTimeSeries, localEntity)
	if err != nil {
		return nil, err
	}

	ts := &TimeSeries{
		Feature:          feature,
		TimeSeriesCommon: internal.NewLocalTimeSeries(feature.featureLocal),
	}

	return ts, nil
}

// Add a new description data set without timeSeriesId and return the assigned timeSeriesId,
// will return nil if the data set could not be added
func (t *TimeSeries) AddDescription(
	description model.TimeSeriesDescriptionDataType,
) *model.TimeSeriesIdType {
	if description.TimeSeriesId != nil {
		return nil
	}

	data, err := t.GetDescriptionsForFilter(model.TimeSeriesDescriptionDataType{})
	if err != nil {
		data = []model.TimeSeriesDescriptionDataType{}
	}

	maxId := model.TimeSeriesIdType(0)

	for _, item := range data {
		if item.TimeSeriesId != nil && *item.TimeSeriesId >= maxId {
			maxId = *item.TimeSeriesId + 1
		}
	}

	timeSeriesId := util.Ptr(maxId)
	description.TimeSeriesId = timeSeriesId

	partial := model.NewFilterTypePartial()
	datalist := &model.TimeSeriesDescriptionListDataType{
		TimeSeriesDescriptionData: []model.TimeSeriesDescriptionDataType{description},
	}

	if err := t.featureLocal.UpdateData(model.FunctionTypeTimeSeriesDescriptionListData, datalist, partial, nil); err != nil {
		return nil
	}

	return timeSeriesId
}

// Set or update the constraints data set of a timeSeriesId
func (t *TimeSeries) UpdateConstraints(data model.TimeSeriesConstraintsDataType) error {
	if data.TimeSeriesId == nil {
		return api.ErrMissingData
	}

	partial := model.NewFilterTypePartial()
	datalist := &model.TimeSeriesConstraintsListDataType{
		TimeSeriesConstraintsData: []model.TimeSeriesConstraintsDataType{data},
	}

	if err := t.featureLocal.UpdateData(model.FunctionTypeTimeSeriesConstraintsListData, datalist, partial, nil); err != nil {
		return errors.New(err.String())
	}

	return nil
}

// Set or replace the data set of a timeSeriesId
func (t *TimeSeries) UpdateData(data model.TimeSeriesDataType) error {
	if data.TimeSeriesId == nil {
		return api.ErrMissingData
	}

	// a partial update drops a data set with an empty slot list as key-only, so the whole list is replaced
	// shortcut: read-modify-write is not atomic with remote writes, use a spine update once it keeps empty slot lists
	list := &model.TimeSeriesListDataType{}
	if current, ok := t.featureLocal.DataCopy(model.FunctionTypeTimeSeriesListData).(*model.TimeSeriesListDataType); ok && current != nil {
		list = current
	}

	if i := slices.IndexFunc(list.TimeSeriesData, func(item model.TimeSeriesDataType) bool {
		return item.TimeSeriesId != nil && *item.TimeSeriesId == *data.TimeSeriesId
	}); i >= 0 {
		list.TimeSeriesData[i] = data
	} else {
		list.TimeSeriesData = append(list.TimeSeriesData, data)
	}

	t.featureLocal.SetData(model.FunctionTypeTimeSeriesListData, list)

	return nil
}
