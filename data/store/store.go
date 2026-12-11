package store

import (
	"context"
	"time"

	"github.com/tidepool-org/platform/sort"

	"go.mongodb.org/mongo-driver/mongo"

	"github.com/tidepool-org/platform/alerts"
	"github.com/tidepool-org/platform/data/types/blood/glucose"
	"github.com/tidepool-org/platform/data/types/dosingdecision"

	"github.com/tidepool-org/platform/data"
	"github.com/tidepool-org/platform/errors"
	"github.com/tidepool-org/platform/page"
	storeStructured "github.com/tidepool-org/platform/store/structured"
	storeStructuredMongo "github.com/tidepool-org/platform/store/structured/mongo"
	"github.com/tidepool-org/platform/structure"
)

type Store interface {
	Status(ctx context.Context) *storeStructuredMongo.Status

	GetClient() *mongo.Client

	NewDataRepository() DataRepository
	NewSummaryRepository() SummaryRepository
	NewBucketsRepository() BucketsRepository
	NewAlertsRepository() alerts.Repository
}

// DataSetRepository is the interface for interacting and modifying
// the "parent" datum document, formerly the documents where type
// = "upload".
type DataSetRepository interface {
	EnsureIndexes() error

	GetDataSetsForUserByID(ctx context.Context, userID string, filter *Filter, pagination *page.Pagination) ([]*data.DataSet, error)
	CreateDataSet(ctx context.Context, dataSet *data.DataSet) error
	UpdateDataSet(ctx context.Context, id string, condition *storeStructured.Condition, update *data.DataSetUpdate) (*data.DataSet, error)
	DeleteDataSet(ctx context.Context, dataSet *data.DataSet) error
	DestroyDataForUserByID(ctx context.Context, userID string) error

	ListUserDataSets(ctx context.Context, userID string, filter *data.DataSetFilter, pagination *page.Pagination) (data.DataSets, error)
	CreateUserDataSet(ctx context.Context, userID string, create *data.DataSetCreate) (*data.DataSet, error)
	GetDataSet(ctx context.Context, dataSetID string) (*data.DataSet, error)
}

// DatumRepository is the interface for interacting and modifying
// the "children" data documents, documents where type != "upload" and
// whose "parent" is the datum whose type = "upload". It can be thought of as
// the DataSet's data.
type DatumRepository interface {
	EnsureIndexes() error

	CreateDataSetData(ctx context.Context, dataSet *data.DataSet, dataSetData []data.Datum) error
	ExistingDataSetData(ctx context.Context, dataSet *data.DataSet, selectors *data.Selectors) (*data.Selectors, error)
	ActivateDataSetData(ctx context.Context, dataSet *data.DataSet, selectors *data.Selectors) error
	ArchiveDataSetData(ctx context.Context, dataSet *data.DataSet, selectors *data.Selectors) error
	DeleteDataSetData(ctx context.Context, dataSet *data.DataSet, selectors *data.Selectors) error
	DestroyDeletedDataSetData(ctx context.Context, dataSet *data.DataSet, selectors *data.Selectors) error
	DestroyDataSetData(ctx context.Context, dataSet *data.DataSet, selectors *data.Selectors) error

	// GetFirstDataSetDatum returns the first active datum of the data set the filter selects, in the order of the
	// sorts, or nil if there is none.
	GetFirstDataSetDatum(ctx context.Context, dataSet *data.DataSet, filter *data.DataFilter, sorts *sort.Sorts) (data.Datum, error)

	// GetDataSetDataDocuments returns the stored documents of the data of the data set the selectors match, not
	// deleted, as decoded maps. A provenance selector matches everything the raw data record created or changed.
	GetDataSetDataDocuments(ctx context.Context, dataSet *data.DataSet, selectors *data.Selectors) ([]map[string]any, error)
	// UpdateDataSetDatum sets and unsets the fields of the one datum of the data set, not deleted, the origin selector
	// matches, at the selector revision if any, bumping its revision and modified time, or returns
	// ErrorDatumUpdateConflict when none matches.
	UpdateDataSetDatum(ctx context.Context, dataSet *data.DataSet, selector *data.Selector, update *data.DatumUpdate) error

	ArchiveDeviceDataUsingHashesFromDataSet(ctx context.Context, dataSet *data.DataSet) error
	UnarchiveDeviceDataUsingHashesFromDataSet(ctx context.Context, dataSet *data.DataSet) error
	DeleteOtherDataSetData(ctx context.Context, dataSet *data.DataSet) error
	DestroyDataForUserByID(ctx context.Context, userID string) error
	ListUserDataSets(ctx context.Context, userID string, filter *data.DataSetFilter, pagination *page.Pagination) (data.DataSets, error)

	GetDataRange(ctx context.Context, userId string, typ []string, status *data.UserDataStatus) (*mongo.Cursor, error)
	GetLastUpdatedForUser(ctx context.Context, userId string, typ []string, lastUpdated time.Time) (*data.UserDataStatus, error)

	// GetAlertableData queries for the data used to evaluate alerts configurations.
	GetAlertableData(ctx context.Context, params AlertableParams) (*AlertableResponse, error)
}

// DataRepository is the combined interface of DataSetRepository and
// DatumRepository.
type DataRepository interface {
	DataSetRepository
	DatumRepository
}

const ErrorCodeDatumUpdateConflict = "datum-update-conflict"

// ErrorDatumUpdateConflict is returned when the datum an update was built from is no longer stored at that revision.
func ErrorDatumUpdateConflict() error {
	return errors.Prepared(ErrorCodeDatumUpdateConflict, "datum update conflict", "datum update conflict")
}

func IsErrorDatumUpdateConflict(err error) bool {
	return errors.Code(err) == ErrorCodeDatumUpdateConflict
}

type Filter struct {
	Deleted bool
}

func NewFilter() *Filter {
	return &Filter{}
}

func (f *Filter) Parse(parser structure.ObjectParser) {
	if deleted := parser.Bool("deleted"); deleted != nil {
		f.Deleted = *deleted
	}
}

func (f *Filter) Validate(validator structure.Validator) {}

type SummaryRepository interface {
	EnsureIndexes() error

	GetStore() *storeStructuredMongo.Repository
}

type BucketsRepository interface {
	EnsureIndexes() error

	GetStore() *storeStructuredMongo.Repository
}

type AlertableParams struct {
	// UserID of the user that owns the data.
	UserID string
	// UploadID of the device data set to query.
	UploadID string
	// Start limits the data to those recorded after this time.
	Start time.Time
	// End limits the data to those recorded before this time.
	End time.Time
}

type AlertableResponse struct {
	Glucose         []*glucose.Glucose
	DosingDecisions []*dosingdecision.DosingDecision
}
