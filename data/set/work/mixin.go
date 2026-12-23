package work

import (
	"context"
	"time"

	"github.com/tidepool-org/platform/data"
	dataSet "github.com/tidepool-org/platform/data/set"
	"github.com/tidepool-org/platform/errors"
	"github.com/tidepool-org/platform/log"
	"github.com/tidepool-org/platform/pointer"
	"github.com/tidepool-org/platform/request"
	"github.com/tidepool-org/platform/structure"
	"github.com/tidepool-org/platform/work"
)

//go:generate mockgen -source=mixin.go -destination=test/mixin_mocks.go -package=test -typed

const MetadataKeyDataSetID = "dataSetId"

type Metadata struct {
	DataSetID *string `json:"dataSetId,omitempty" bson:"dataSetId,omitempty"`
}

func (m *Metadata) Parse(parser structure.ObjectParser) {
	m.DataSetID = parser.String(MetadataKeyDataSetID)
}

func (m *Metadata) Validate(validator structure.Validator) {
	validator.String(MetadataKeyDataSetID, m.DataSetID).Using(data.SetIDValidator)
}

type Mixin interface {
	DataSetClient() dataSet.Client

	HasDataSet() bool
	EnsureDataSet() *work.ProcessResult
	DataSet() *data.DataSet
	SetDataSet(dataSet *data.DataSet) *work.ProcessResult
	ClearDataSet()

	FetchDataSet(dataSetID string) *work.ProcessResult
	CreateDataSet(userID string, dataSetCreate *data.DataSetCreate) *work.ProcessResult
	UpdateDataSet(dataSetUpdate *data.DataSetUpdate) *work.ProcessResult

	AddDataSetToContext()
}

type MixinFromWork interface {
	Mixin

	HasWorkMetadata() bool

	FetchDataSetFromWorkMetadata() *work.ProcessResult
	UpdateWorkMetadataFromDataSet() *work.ProcessResult
}

func NewMixin(provider work.Provider, dataSetClient dataSet.Client) (Mixin, error) {
	if provider == nil {
		return nil, errors.New("provider is missing")
	}
	if dataSetClient == nil {
		return nil, errors.New("data set client is missing")
	}
	return &mixin{
		Provider:      provider,
		dataSetClient: dataSetClient,
	}, nil
}

func NewMixinFromWork(provider work.Provider, dataSetClient dataSet.Client, workMetadata *Metadata) (MixinFromWork, error) {
	if provider == nil {
		return nil, errors.New("provider is missing")
	}
	if dataSetClient == nil {
		return nil, errors.New("data set client is missing")
	}
	if workMetadata == nil {
		return nil, errors.New("work metadata is missing")
	}
	return &mixin{
		Provider:      provider,
		dataSetClient: dataSetClient,
		workMetadata:  workMetadata,
	}, nil
}

type mixin struct {
	work.Provider
	dataSetClient dataSet.Client
	dataSet       *data.DataSet
	workMetadata  *Metadata
}

func (m *mixin) DataSetClient() dataSet.Client {
	return m.dataSetClient
}

func (m *mixin) HasDataSet() bool {
	return m.dataSet != nil
}

func (m *mixin) EnsureDataSet() *work.ProcessResult {
	if m.dataSet == nil {
		return m.Failed(errors.New("data set is missing"))
	} else {
		return nil
	}
}

func (m *mixin) DataSet() *data.DataSet {
	return m.dataSet
}

func (m *mixin) SetDataSet(dataSet *data.DataSet) *work.ProcessResult {
	m.dataSet = dataSet
	m.AddDataSetToContext()
	return nil
}

func (m *mixin) ClearDataSet() {
	m.dataSet = nil
	m.AddDataSetToContext()
}

func (m *mixin) FetchDataSet(dataSetID string) *work.ProcessResult {
	if dataSt, err := m.dataSetClient.GetDataSet(m.Context(), dataSetID); err != nil {
		return m.Failing(errors.Wrap(err, "unable to get data set"))
	} else if dataSt == nil {
		return m.Failed(errors.New("data set is missing"))
	} else {
		return m.SetDataSet(dataSt)
	}
}

func (m *mixin) CreateDataSet(userID string, dataSetCreate *data.DataSetCreate) *work.ProcessResult {
	if m.dataSet != nil {
		return m.Failed(errors.New("data set already exists"))
	}

	// Do not interrupt normally, but do enforce a reasonable timeout
	ctx, cancel := context.WithTimeout(context.WithoutCancel(m.Context()), 10*time.Second)
	defer cancel()

	if dataSt, err := m.dataSetClient.CreateUserDataSet(ctx, userID, dataSetCreate); err != nil {
		return m.Failing(errors.Wrap(err, "unable to create data set"))
	} else if dataSt == nil {
		return m.Failed(errors.New("data set is missing"))
	} else if result := m.SetDataSet(dataSt); result != nil {
		return result
	}

	log.LoggerFromContext(ctx).Debug("created data set")
	return nil
}

func (m *mixin) UpdateDataSet(dataSetUpdate *data.DataSetUpdate) *work.ProcessResult {
	if m.dataSet == nil {
		return m.Failed(errors.New("data set is missing"))
	} else if m.dataSet.ID == nil {
		return m.Failed(errors.New("data set id is missing"))
	}

	// Do not interrupt normally, but do enforce a reasonable timeout
	ctx, cancel := context.WithTimeout(context.WithoutCancel(m.Context()), 10*time.Second)
	defer cancel()

	// Conditioned on the revision read, so a concurrent writer cannot be overwritten
	condition := request.NewConditionWithRevision(pointer.From(m.dataSet.Revision))
	if dataSt, err := m.dataSetClient.UpdateDataSet(ctx, *m.dataSet.ID, condition, dataSetUpdate); err != nil {
		return m.Failing(errors.Wrap(err, "unable to update data set"))
	} else if dataSt != nil {
		return m.SetDataSet(dataSt)
	}

	// No match is a conflict with a concurrent writer, unless the data set is gone, which no retry resolves
	if dataSt, err := m.dataSetClient.GetDataSet(ctx, *m.dataSet.ID); err != nil {
		return m.Failing(errors.Wrap(err, "unable to get data set"))
	} else if dataSt == nil {
		return m.Failed(errors.New("data set is missing"))
	}
	return m.Failing(errors.Wrap(data.ErrorDataSetUpdateConflict(), "unable to update data set"))
}

func (m *mixin) HasWorkMetadata() bool {
	return m.workMetadata != nil
}

func (m *mixin) FetchDataSetFromWorkMetadata() *work.ProcessResult {
	if m.workMetadata == nil {
		return m.Failed(errors.New("work metadata is missing"))
	} else if m.workMetadata.DataSetID == nil {
		return m.Failed(errors.New("work metadata data set id is missing"))
	} else {
		return m.FetchDataSet(*m.workMetadata.DataSetID)
	}
}

func (m *mixin) UpdateWorkMetadataFromDataSet() *work.ProcessResult {
	if m.dataSet == nil {
		return m.Failed(errors.New("data set is missing"))
	} else if m.dataSet.ID == nil {
		return m.Failed(errors.New("data set id is missing"))
	} else if m.workMetadata == nil {
		return m.Failed(errors.New("work metadata is missing"))
	}
	m.workMetadata.DataSetID = pointer.Clone(m.dataSet.ID)
	return nil
}

func (m *mixin) AddDataSetToContext() {
	m.AddFieldToContext("dataSet", dataSetToFields(m.dataSet))
}

func dataSetToFields(dataSet *data.DataSet) log.Fields {
	if dataSet == nil {
		return nil
	}
	return log.Fields{
		"id":     dataSet.ID,
		"userId": dataSet.UserID,
	}
}
