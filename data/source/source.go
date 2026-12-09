package source

import (
	"context"
	"net/http"
	"regexp"
	"slices"
	"time"

	"github.com/tidepool-org/platform/auth"
	"github.com/tidepool-org/platform/data"
	"github.com/tidepool-org/platform/errors"
	"github.com/tidepool-org/platform/id"
	"github.com/tidepool-org/platform/page"
	"github.com/tidepool-org/platform/pointer"
	"github.com/tidepool-org/platform/request"
	"github.com/tidepool-org/platform/structure"
	structureValidator "github.com/tidepool-org/platform/structure/validator"
	"github.com/tidepool-org/platform/user"
)

//go:generate mockgen -source=source.go -destination=test/source_mocks.go -package=test -typed

const (
	MetadataSizeMaximum = 4 * 1024

	StateConnected    = "connected"
	StateDisconnected = "disconnected"
	StateError        = "error"
)

func States() []string {
	return []string{
		StateConnected,
		StateDisconnected,
		StateError,
	}
}

type Client interface {
	List(ctx context.Context, userID string, filter *Filter, pagination *page.Pagination) (SourceArray, error)
	Create(ctx context.Context, userID string, create *Create) (*Source, error)
	DeleteAll(ctx context.Context, userID string) error

	Get(ctx context.Context, id string) (*Source, error)
	Update(ctx context.Context, id string, condition *request.Condition, update *Update) (*Source, error)
	Delete(ctx context.Context, id string, condition *request.Condition) (bool, error)

	GetFromProviderSession(ctx context.Context, providerSessionID string) (*Source, error)
}

type Filter struct {
	ProviderType       *string `json:"providerType,omitempty" bson:"providerType,omitempty"`
	ProviderName       *string `json:"providerName,omitempty" bson:"providerName,omitempty"`
	ProviderExternalID *string `json:"providerExternalId,omitempty" bson:"providerExternalId,omitempty"`
	State              *string `json:"state,omitempty" bson:"state,omitempty"`
}

func NewFilter() *Filter {
	return &Filter{}
}

func (f *Filter) Parse(parser structure.ObjectParser) {
	f.ProviderType = parser.String("providerType")
	f.ProviderName = parser.String("providerName")
	f.ProviderExternalID = parser.String("providerExternalId")
	f.State = parser.String("state")
}

func (f *Filter) Validate(validator structure.Validator) {
	validator.String("providerType", f.ProviderType).OneOf(auth.ProviderTypes()...)
	validator.String("providerName", f.ProviderName).Using(auth.ProviderNameValidator)
	validator.String("providerExternalId", f.ProviderExternalID).Using(auth.ProviderExternalIDValidator)
	validator.String("state", f.State).OneOf(States()...)
}

func (f *Filter) MutateRequest(req *http.Request) error {
	parameters := map[string]string{}
	if f.ProviderType != nil {
		parameters["providerType"] = *f.ProviderType
	}
	if f.ProviderName != nil {
		parameters["providerName"] = *f.ProviderName
	}
	if f.ProviderExternalID != nil {
		parameters["providerExternalId"] = *f.ProviderExternalID
	}
	if f.State != nil {
		parameters["state"] = *f.State
	}
	return request.NewParametersMutator(parameters).MutateRequest(req)
}

type Create struct {
	ProviderType       string         `json:"providerType" bson:"providerType"`
	ProviderName       string         `json:"providerName" bson:"providerName"`
	ProviderExternalID *string        `json:"providerExternalId,omitempty" bson:"providerExternalId,omitempty"`
	Metadata           map[string]any `json:"metadata,omitempty" bson:"metadata,omitempty"`
}

func NewCreate() *Create {
	return &Create{}
}

func (c *Create) Parse(parser structure.ObjectParser) {
	if ptr := parser.String("providerType"); ptr != nil {
		c.ProviderType = *ptr
	}
	if ptr := parser.String("providerName"); ptr != nil {
		c.ProviderName = *ptr
	}
	c.ProviderExternalID = parser.String("providerExternalId")
	if ptr := parser.Object("metadata"); ptr != nil {
		c.Metadata = *ptr
	}
}

func (c *Create) Validate(validator structure.Validator) {
	validator.String("providerType", &c.ProviderType).OneOf(auth.ProviderTypes()...)
	validator.String("providerName", &c.ProviderName).Using(auth.ProviderNameValidator)
	validator.String("providerExternalId", c.ProviderExternalID).Using(auth.ProviderExternalIDValidator)
	validator.Object("metadata", &c.Metadata).SizeLessThanOrEqualTo(MetadataSizeMaximum)
}

type Update struct {
	ProviderSessionID  *string              `json:"providerSessionId,omitempty" bson:"providerSessionId,omitempty"`
	ProviderExternalID *string              `json:"providerExternalId,omitempty" bson:"providerExternalId,omitempty"`
	State              *string              `json:"state,omitempty" bson:"state,omitempty"`
	Metadata           *map[string]any      `json:"metadata,omitempty" bson:"metadata,omitempty"`
	Error              *errors.Serializable `json:"error,omitempty" bson:"error,omitempty"`
	DataSetIDs         *[]string            `json:"dataSetIds,omitempty" bson:"dataSetIds,omitempty"`
	EarliestDataTime   *time.Time           `json:"earliestDataTime,omitempty" bson:"earliestDataTime,omitempty"`
	LatestDataTime     *time.Time           `json:"latestDataTime,omitempty" bson:"latestDataTime,omitempty"`
	LastImportTime     *time.Time           `json:"lastImportTime,omitempty" bson:"lastImportTime,omitempty"`
}

func NewUpdate() *Update {
	return &Update{}
}

func (u *Update) Parse(parser structure.ObjectParser) {
	u.ProviderSessionID = parser.String("providerSessionId")
	u.ProviderExternalID = parser.String("providerExternalId")
	u.State = parser.String("state")
	u.Metadata = parser.Object("metadata")
	if parser.ReferenceExists("error") {
		serializable := &errors.Serializable{}
		serializable.Parse("error", parser)
		u.Error = serializable
	}
	u.DataSetIDs = parser.StringArray("dataSetIds")
	u.EarliestDataTime = parser.Time("earliestDataTime", time.RFC3339Nano)
	u.LatestDataTime = parser.Time("latestDataTime", time.RFC3339Nano)
	u.LastImportTime = parser.Time("lastImportTime", time.RFC3339Nano)
}

func (u *Update) Validate(validator structure.Validator) {
	if providerSessionIDValidator := validator.String("providerSessionId", u.ProviderSessionID); u.State == nil || *u.State != StateConnected {
		providerSessionIDValidator.NotExists()
	} else {
		providerSessionIDValidator.Exists().Using(auth.ProviderSessionIDValidator)
	}
	validator.String("providerExternalId", u.ProviderExternalID).Using(auth.ProviderExternalIDValidator)
	validator.String("state", u.State).OneOf(States()...)
	validator.Object("metadata", u.Metadata).SizeLessThanOrEqualTo(MetadataSizeMaximum)
	if u.Error != nil {
		u.Error.Validate(validator.WithReference("error"))
	}
	validator.StringArray("dataSetIds", u.DataSetIDs).NotEmpty().EachUsing(data.SetIDValidator).EachUnique()
	validator.Time("earliestDataTime", u.EarliestDataTime).NotZero().BeforeNow(time.Second)
	validator.Time("latestDataTime", u.LatestDataTime).NotZero().After(pointer.ToTime(u.EarliestDataTime)).BeforeNow(time.Second)
	validator.Time("lastImportTime", u.LastImportTime).NotZero().BeforeNow(time.Second)
}

func (u *Update) Normalize(normalizer structure.Normalizer) {
	if u.Error != nil {
		u.Error.Normalize(normalizer.WithReference("error"))
	}
}

func (u *Update) SetMetadata(metadata map[string]any) {
	u.Metadata = &metadata
}

func (u *Update) IsEmpty() bool {
	return u.ProviderSessionID == nil && u.ProviderExternalID == nil && u.State == nil && u.Metadata == nil && u.Error == nil && u.DataSetIDs == nil && u.EarliestDataTime == nil && u.LatestDataTime == nil && u.LastImportTime == nil
}

// Source references the data sets of the data source in DataSetIDs, in the order they were added. A data source
// that writes to one data set at a time adds its new data set at the end and writes to the last (LastDataSetID);
// one that writes to several at once finds the one it needs (HasDataSetID).
type Source struct {
	ID                 string               `json:"id" bson:"id"`
	UserID             string               `json:"userId" bson:"userId"`
	ProviderType       string               `json:"providerType" bson:"providerType"`
	ProviderName       string               `json:"providerName" bson:"providerName"`
	ProviderSessionID  *string              `json:"providerSessionId,omitempty" bson:"providerSessionId,omitempty"`
	ProviderExternalID *string              `json:"providerExternalId,omitempty" bson:"providerExternalId,omitempty"`
	State              string               `json:"state" bson:"state"`
	Metadata           map[string]any       `json:"metadata,omitempty" bson:"metadata,omitempty"`
	Error              *errors.Serializable `json:"error,omitempty" bson:"error,omitempty"`
	DataSetIDs         *[]string            `json:"dataSetIds,omitempty" bson:"dataSetIds,omitempty"`
	EarliestDataTime   *time.Time           `json:"earliestDataTime,omitempty" bson:"earliestDataTime,omitempty"`
	LatestDataTime     *time.Time           `json:"latestDataTime,omitempty" bson:"latestDataTime,omitempty"`
	LastImportTime     *time.Time           `json:"lastImportTime,omitempty" bson:"lastImportTime,omitempty"`
	CreatedTime        time.Time            `json:"createdTime" bson:"createdTime"`
	ModifiedTime       *time.Time           `json:"modifiedTime,omitempty" bson:"modifiedTime,omitempty"`
	Revision           int                  `json:"revision" bson:"revision"`
}

func (s *Source) Parse(parser structure.ObjectParser) {
	if ptr := parser.String("id"); ptr != nil {
		s.ID = *ptr
	}
	if ptr := parser.String("userId"); ptr != nil {
		s.UserID = *ptr
	}
	if ptr := parser.String("providerType"); ptr != nil {
		s.ProviderType = *ptr
	}
	if ptr := parser.String("providerName"); ptr != nil {
		s.ProviderName = *ptr
	}
	s.ProviderSessionID = parser.String("providerSessionId")
	s.ProviderExternalID = parser.String("providerExternalId")
	if ptr := parser.String("state"); ptr != nil {
		s.State = *ptr
	}
	if ptr := parser.Object("metadata"); ptr != nil {
		s.Metadata = *ptr
	}
	if parser.ReferenceExists("error") {
		serializable := &errors.Serializable{}
		serializable.Parse("error", parser)
		s.Error = serializable
	}
	s.DataSetIDs = parser.StringArray("dataSetIds")
	s.EarliestDataTime = parser.Time("earliestDataTime", time.RFC3339Nano)
	s.LatestDataTime = parser.Time("latestDataTime", time.RFC3339Nano)
	s.LastImportTime = parser.Time("lastImportTime", time.RFC3339Nano)
	if ptr := parser.Time("createdTime", time.RFC3339Nano); ptr != nil {
		s.CreatedTime = *ptr
	}
	s.ModifiedTime = parser.Time("modifiedTime", time.RFC3339Nano)
	if ptr := parser.Int("revision"); ptr != nil {
		s.Revision = *ptr
	}
}

func (s *Source) Validate(validator structure.Validator) {
	validator.String("id", &s.ID).Using(IDValidator)
	validator.String("userId", &s.UserID).Using(user.IDValidator)
	validator.String("providerType", &s.ProviderType).OneOf(auth.ProviderTypes()...)
	validator.String("providerName", &s.ProviderName).Using(auth.ProviderNameValidator)
	if providerSessionIDValidator := validator.String("providerSessionId", s.ProviderSessionID); s.State == StateConnected || s.State == StateError {
		providerSessionIDValidator.Exists().Using(auth.ProviderSessionIDValidator)
	} else {
		providerSessionIDValidator.NotExists()
	}
	validator.String("providerExternalId", s.ProviderExternalID).Using(auth.ProviderExternalIDValidator)
	validator.String("state", &s.State).OneOf(States()...)
	validator.Object("metadata", &s.Metadata).SizeLessThanOrEqualTo(MetadataSizeMaximum)
	if s.Error != nil {
		s.Error.Validate(validator.WithReference("error"))
	}
	validator.StringArray("dataSetIds", s.DataSetIDs).NotEmpty().EachUsing(data.SetIDValidator).EachUnique()
	validator.Time("earliestDataTime", s.EarliestDataTime).NotZero().BeforeNow(time.Second)
	validator.Time("latestDataTime", s.LatestDataTime).NotZero().After(pointer.ToTime(s.EarliestDataTime)).BeforeNow(time.Second)
	validator.Time("lastImportTime", s.LastImportTime).NotZero().BeforeNow(time.Second)
	validator.Time("createdTime", &s.CreatedTime).NotZero().BeforeNow(time.Second)
	validator.Time("modifiedTime", s.ModifiedTime).NotZero().After(s.CreatedTime).BeforeNow(time.Second)
	validator.Int("revision", &s.Revision).GreaterThanOrEqualTo(0)
}

func (s *Source) Normalize(normalizer structure.Normalizer) {
	if s.Error != nil {
		s.Error.Normalize(normalizer.WithReference("error"))
	}
}

func (s *Source) Sanitize(details request.AuthDetails) error {
	if details == nil {
		return errors.New("unable to sanitize")
	}

	if details.IsUser() {
		s.ProviderSessionID = nil
		if s.Error != nil && s.Error.HasError() {
			// TODO: Is there a way to make this a more general use case?
			// TODO: Check all production data source errors for examples.
			if cause := errors.Cause(s.Error.Error); request.IsErrorUnauthenticated(cause) {
				s.Error.Error = cause
			}
			s.Error.Error = errors.Sanitize(s.Error.Error)
		}
	}

	return nil
}

func (s *Source) EnsureMetadata() {
	if s.Metadata == nil {
		s.Metadata = map[string]any{}
	}
}

func (s *Source) HasDataSetID(dataSetID string) bool {
	return s.DataSetIDs != nil && slices.Contains(*s.DataSetIDs, dataSetID)
}

// AddDataSetID appends the data set id and reports whether it was not already present.
func (s *Source) AddDataSetID(dataSetID string) bool {
	if s.HasDataSetID(dataSetID) {
		return false
	}
	s.DataSetIDs = pointer.From(append(pointer.To(s.DataSetIDs), dataSetID))
	return true
}

// LastDataSetID returns the most recently added data set id, the current data set of a data source that writes
// to one data set at a time.
func (s *Source) LastDataSetID() *string {
	if s.DataSetIDs == nil || len(*s.DataSetIDs) == 0 {
		return nil
	}
	return pointer.FromString((*s.DataSetIDs)[len(*s.DataSetIDs)-1])
}

func (s *Source) HasError() bool {
	return s.Error != nil && s.Error.HasError()
}

func (s *Source) GetError() error {
	if s.Error != nil {
		return s.Error.Error
	}
	return nil
}

type SourceArray []*Source

func (s SourceArray) Sanitize(details request.AuthDetails) error {
	for _, datum := range s {
		if err := datum.Sanitize(details); err != nil {
			return err
		}
	}
	return nil
}

func NewID() string {
	return id.Must(id.New(16))
}

func IsValidID(value string) bool {
	return ValidateID(value) == nil
}

func IDValidator(value string, errorReporter structure.ErrorReporter) {
	errorReporter.ReportError(ValidateID(value))
}

func ValidateID(value string) error {
	if value == "" {
		return structureValidator.ErrorValueEmpty()
	} else if !idExpression.MatchString(value) {
		return ErrorValueStringAsIDNotValid(value)
	}
	return nil
}

var idExpression = regexp.MustCompile("^[0-9a-z]{32}$")

func ErrorValueStringAsIDNotValid(value string) error {
	return errors.Preparedf(structureValidator.ErrorCodeValueNotValid, "value is not valid", "value %q is not valid as data source id", value)
}
