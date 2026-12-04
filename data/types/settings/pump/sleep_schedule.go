package pump

import (
	"sort"

	"github.com/tidepool-org/platform/data"
	dataTypesCommon "github.com/tidepool-org/platform/data/types/common"
	"github.com/tidepool-org/platform/structure"
	structureValidator "github.com/tidepool-org/platform/structure/validator"
)

const (
	SleepSchedulesMidnightOffsetMaximum = 86400
	SleepSchedulesMidnightOffsetMinimum = 0
)

type SleepScheduleMap map[string]*SleepSchedule

func ParseSleepScheduleMap(parser structure.ObjectParser) *SleepScheduleMap {
	if !parser.Exists() {
		return nil
	}
	datum := NewSleepScheduleMap()
	parser.Parse(datum)
	return datum
}

func NewSleepScheduleMap() *SleepScheduleMap {
	return &SleepScheduleMap{}
}

func (s *SleepScheduleMap) Parse(parser structure.ObjectParser) {
	for _, reference := range parser.References() {
		s.Set(reference, ParseSleepSchedule(parser.WithReferenceObjectParser(reference)))
	}
}

func (s *SleepScheduleMap) Validate(validator structure.Validator) {
	for _, name := range s.sortedNames() {
		datumValidator := validator.WithReference(name)
		if datum := s.Get(name); datum != nil {
			datum.Validate(datumValidator)
		} else {
			datumValidator.ReportError(structureValidator.ErrorValueNotExists())
		}
	}
}

func (s *SleepScheduleMap) Normalize(normalizer data.Normalizer) {
	for _, name := range s.sortedNames() {
		if datum := s.Get(name); datum != nil {
			datum.Normalize(normalizer.WithReference(name))
		}
	}
}

func (s *SleepScheduleMap) Get(name string) *SleepSchedule {
	if datum, exists := (*s)[name]; exists {
		return datum
	}
	return nil
}

func (s *SleepScheduleMap) Set(name string, datum *SleepSchedule) {
	(*s)[name] = datum
}

func (s *SleepScheduleMap) sortedNames() []string {
	names := []string{}
	for name := range *s {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// SleepSchedule is when sleep starts and ends, in seconds from midnight, on the days of the week it starts. It ends
// the next day when it ends before it starts.
type SleepSchedule struct {
	Enabled *bool     `json:"enabled,omitempty" bson:"enabled,omitempty"`
	Days    *[]string `json:"days,omitempty" bson:"days,omitempty"`
	Start   *int      `json:"start,omitempty" bson:"start,omitempty"`
	End     *int      `json:"end,omitempty" bson:"end,omitempty"`
}

func ParseSleepSchedule(parser structure.ObjectParser) *SleepSchedule {
	if !parser.Exists() {
		return nil
	}
	datum := NewSleepSchedule()
	parser.Parse(datum)
	return datum
}

func NewSleepSchedule() *SleepSchedule {
	return &SleepSchedule{}
}

func (s *SleepSchedule) Parse(parser structure.ObjectParser) {
	s.Enabled = parser.Bool("enabled")
	s.Days = parser.StringArray("days")
	s.Start = parser.Int("start")
	s.End = parser.Int("end")
}

// Validate requires the days, start and end of an enabled sleep schedule, and validates them whenever present.
func (s *SleepSchedule) Validate(validator structure.Validator) {
	validator.Bool("enabled", s.Enabled).Exists()
	daysValidator := validator.StringArray("days", s.Days)
	startValidator := validator.Int("start", s.Start)
	endValidator := validator.Int("end", s.End)
	if s.Enabled != nil && *s.Enabled {
		daysValidator.Exists()
		startValidator.Exists()
		endValidator.Exists()
	}
	daysValidator.EachUsing(dataTypesCommon.DayOfWeekValidator).EachUnique()
	startValidator.InRange(SleepSchedulesMidnightOffsetMinimum, SleepSchedulesMidnightOffsetMaximum)
	endValidator.InRange(SleepSchedulesMidnightOffsetMinimum, SleepSchedulesMidnightOffsetMaximum)
}

func (s *SleepSchedule) Normalize(normalizer data.Normalizer) {
	if s.Days != nil {
		sort.Sort(dataTypesCommon.DaysOfWeekByDayIndex(*s.Days))
	}
}
