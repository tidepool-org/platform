package sort

import (
	"strconv"

	"github.com/tidepool-org/platform/structure"
	structureValidator "github.com/tidepool-org/platform/structure/validator"
)

const (
	DirectionAscending  = "ascending"
	DirectionDescending = "descending"
)

func Directions() []string {
	return []string{DirectionAscending, DirectionDescending}
}

// Sort orders a list by the field in the direction. Which fields a list sorts by is up to the list.
type Sort struct {
	Field     *string `json:"field,omitempty"`
	Direction *string `json:"direction,omitempty"`
}

func NewSort(field string, direction string) *Sort {
	return &Sort{Field: &field, Direction: &direction}
}

func (s *Sort) Validate(validator structure.Validator) {
	validator.String("field", s.Field).Exists().NotEmpty()
	validator.String("direction", s.Direction).Exists().OneOf(Directions()...)
}

func (s *Sort) IsDescending() bool {
	return s.Direction != nil && *s.Direction == DirectionDescending
}

// Sorts orders a list by each sort in turn.
type Sorts []*Sort

func (s *Sorts) Validate(validator structure.Validator) {
	if len(*s) == 0 {
		validator.ReportError(structureValidator.ErrorValueEmpty())
	}
	for index, entry := range *s {
		if entryValidator := validator.WithReference(strconv.Itoa(index)); entry != nil {
			entry.Validate(entryValidator)
		} else {
			entryValidator.ReportError(structureValidator.ErrorValueNotExists())
		}
	}
}
