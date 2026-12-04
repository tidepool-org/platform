package test

import (
	"fmt"

	"github.com/tidepool-org/platform/data/types/settings/pump"
)

func NewBolus() *pump.Bolus {
	datum := pump.NewBolus()
	datum.AmountMaximum = NewBolusAmountMaximum()
	datum.Extended = NewBolusExtended()
	return datum
}

func CloneBolus(datum *pump.Bolus) *pump.Bolus {
	if datum == nil {
		return nil
	}
	clone := pump.NewBolus()
	clone.AmountMaximum = CloneBolusAmountMaximum(datum.AmountMaximum)
	clone.Extended = CloneBolusExtended(datum.Extended)
	return clone
}

func BolusName(index int) string {
	return fmt.Sprintf("bolus-%d", index)
}

func NewBolusMap(count int) *pump.BolusMap {
	datum := pump.NewBolusMap()
	for index := 0; index < count; index++ {
		datum.Set(BolusName(index), NewBolus())
	}
	return datum
}

func CloneBolusMap(datum *pump.BolusMap) *pump.BolusMap {
	if datum == nil {
		return nil
	}
	clone := pump.NewBolusMap()
	for name, bolus := range *datum {
		clone.Set(name, CloneBolus(bolus))
	}
	return clone
}
