package request

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/tidepool-org/platform/log"
	"github.com/tidepool-org/platform/structure"
	structureBase "github.com/tidepool-org/platform/structure/base"
	structureParser "github.com/tidepool-org/platform/structure/parser"
)

type Values struct {
	base   *structureBase.Base
	values *map[string][]string
	parsed map[string]int
}

func NewValues(logger log.Logger, values *map[string][]string) *Values {
	return NewValuesParser(structureBase.New(logger).WithSource(structure.NewParameterSource()), values)
}

func NewValuesParser(base *structureBase.Base, values *map[string][]string) *Values {
	var parsed map[string]int
	if values != nil {
		parsed = make(map[string]int, len(*values))
	}

	return &Values{
		base:   base,
		values: values,
		parsed: parsed,
	}
}

func (v *Values) Logger() log.Logger {
	return v.base.Logger()
}

func (v *Values) Origin() structure.Origin {
	return v.base.Origin()
}

func (v *Values) HasSource() bool {
	return v.base.HasSource()
}

func (v *Values) Source() structure.Source {
	return v.base.Source()
}

func (v *Values) HasMeta() bool {
	return v.base.HasMeta()
}

func (v *Values) Meta() any {
	return v.base.Meta()
}

func (v *Values) HasError() bool {
	return v.base.HasError()
}

func (v *Values) Error() error {
	return v.base.Error()
}

func (v *Values) ReportError(err error) {
	v.base.ReportError(err)
}

func (v *Values) Exists() bool {
	return v.values != nil
}

func (v *Values) Parse(objectParsable structure.ObjectParsable) error {
	objectParsable.Parse(v)
	return v.Error()
}

func (v *Values) References() []string {
	if v.values == nil {
		return nil
	}

	references := []string{}
	for reference := range *v.values {
		references = append(references, reference)
	}

	return references
}

func (v *Values) ReferenceExists(reference string) bool {
	if v.values == nil {
		return false
	}

	_, ok := (*v.values)[reference]
	return ok
}

func (v *Values) Bool(reference string) *bool {
	rawValue, ok := v.raw(reference)
	if !ok {
		return nil
	}

	boolValue, err := strconv.ParseBool(rawValue)
	if err != nil {
		v.base.WithReference(reference).ReportError(structureParser.ErrorTypeNotBool(rawValue))
		return nil
	}

	return &boolValue
}

func (v *Values) Float64(reference string) *float64 {
	rawValue, ok := v.raw(reference)
	if !ok {
		return nil
	}

	float64Value, err := strconv.ParseFloat(rawValue, 64)
	if err != nil {
		v.base.WithReference(reference).ReportError(structureParser.ErrorTypeNotFloat64(rawValue))
		return nil
	}

	return &float64Value
}

func (v *Values) Int(reference string) *int {
	rawValue, ok := v.raw(reference)
	if !ok {
		return nil
	}

	int64Value, err := strconv.ParseInt(rawValue, 10, 0)
	if err != nil {
		v.base.WithReference(reference).ReportError(structureParser.ErrorTypeNotInt(rawValue))
		return nil
	}

	intValue := int(int64Value)

	return &intValue
}

func (v *Values) Int64(reference string) *int64 {
	rawValue, ok := v.raw(reference)
	if !ok {
		return nil
	}

	int64Value, err := strconv.ParseInt(rawValue, 10, 64)
	if err != nil {
		v.base.WithReference(reference).ReportError(structureParser.ErrorTypeNotInt64(rawValue))
		return nil
	}

	return &int64Value
}

func (v *Values) String(reference string) *string {
	rawValue, ok := v.raw(reference)
	if !ok {
		return nil
	}

	return &rawValue
}

func (v *Values) StringArray(reference string) *[]string {
	if v.values == nil {
		return nil
	}

	values, ok := (*v.values)[reference]
	if !ok {
		return nil
	}

	index := v.parsed[reference]
	if index >= len(values) {
		return nil
	}

	v.parsed[reference] = len(values)

	stringArrayValue := []string{}
	for _, value := range values[index:] {
		stringArrayValue = append(stringArrayValue, strings.Split(value, ",")...)
	}

	return &stringArrayValue
}

func (v *Values) Time(reference string, layout string) *time.Time {
	rawValue, ok := v.raw(reference)
	if !ok {
		return nil
	}

	timeValue, err := time.ParseInLocation(layout, rawValue, time.UTC)
	if err != nil {
		v.base.WithReference(reference).ReportError(structureParser.ErrorValueTimeNotParsable(rawValue, layout))
		return nil
	}

	return &timeValue
}

func (v *Values) Object(reference string) *map[string]any {
	rawValue, ok := v.raw(reference)
	if !ok {
		return nil
	}

	v.base.WithReference(reference).ReportError(structureParser.ErrorTypeNotObject(rawValue))
	return nil
}

func (v *Values) Array(reference string) *[]any {
	rawValue, ok := v.raw(reference)
	if !ok {
		return nil
	}

	v.base.WithReference(reference).ReportError(structureParser.ErrorTypeNotArray(rawValue))
	return nil
}

func (v *Values) JSON(reference string, target any) {
	rawValue, ok := v.raw(reference)
	if !ok {
		return
	}

	if rawValue == "" {
		return
	}

	err := json.Unmarshal([]byte(rawValue), target)
	if err != nil {
		v.base.WithReference(reference).ReportError(structureParser.ErrorTypeNotJSON(rawValue, err))
	}
}

func (v *Values) Interface(reference string) *any {
	rawValue, ok := v.raw(reference)
	if !ok {
		return nil
	}

	var rawInterface any = rawValue
	return &rawInterface
}

func (v *Values) NotParsed() map[string]any {
	if v.values == nil {
		return nil
	}

	var unparsed map[string]any
	for reference := range *v.values {
		if v.parsed[reference] < len((*v.values)[reference]) {
			if unparsed == nil {
				unparsed = map[string]any{}
			}
			unparsed[reference] = (*v.values)[reference][v.parsed[reference]:]
		}
	}

	return unparsed
}

func (v *Values) IgnoreNotParsed() {
	if v.values == nil {
		return
	}

	for reference := range *v.values {
		v.parsed[reference] = len((*v.values)[reference])
	}
}

func (v *Values) ReportNotParsed() {
	if v.values == nil {
		return
	}

	for reference := range *v.values {
		if v.parsed[reference] < len((*v.values)[reference]) {
			v.base.WithReference(reference).ReportError(structureParser.ErrorNotParsed())
		}
	}
}

func (v *Values) WithOrigin(origin structure.Origin) structure.ObjectParser {
	return &Values{
		base:   v.base.WithOrigin(origin),
		values: v.values,
		parsed: v.parsed,
	}
}

func (v *Values) WithSource(source structure.Source) structure.ObjectParser {
	return &Values{
		base:   v.base.WithSource(source),
		values: v.values,
		parsed: v.parsed,
	}
}

func (v *Values) WithMeta(meta any) structure.ObjectParser {
	return &Values{
		base:   v.base.WithMeta(meta),
		values: v.values,
		parsed: v.parsed,
	}
}

func (v *Values) WithReferenceObjectParser(reference string) structure.ObjectParser {
	return structureParser.NewObjectParser(v.base.WithReference(reference), v.Object(reference))
}

func (v *Values) WithReferenceArrayParser(reference string) structure.ArrayParser {
	return structureParser.NewArrayParser(v.base.WithReference(reference), v.Array(reference))
}

func (v *Values) WithReferenceErrorReporter(reference string) structure.ErrorReporter {
	return v.base.WithReference(reference)
}

func (v *Values) raw(reference string) (string, bool) {
	if v.values == nil {
		return "", false
	}

	values, ok := (*v.values)[reference]
	if !ok {
		return "", false
	}

	index := v.parsed[reference]
	if index >= len(values) {
		return "", false
	}

	v.parsed[reference] = index + 1

	return values[index], true
}
