package pump_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	pumpTest "github.com/tidepool-org/platform/data/types/settings/pump/test"

	dataNormalizer "github.com/tidepool-org/platform/data/normalizer"
	"github.com/tidepool-org/platform/data/types/settings/pump"
	dataTypesTest "github.com/tidepool-org/platform/data/types/test"
	errorsTest "github.com/tidepool-org/platform/errors/test"
	logTest "github.com/tidepool-org/platform/log/test"
	"github.com/tidepool-org/platform/structure"
	structureValidator "github.com/tidepool-org/platform/structure/validator"
)

var _ = Describe("Bolus", func() {
	Context("ParseBolus", func() {
		// TODO
	})

	Context("NewBolus", func() {
		It("is successful", func() {
			Expect(pump.NewBolus()).To(Equal(&pump.Bolus{}))
		})
	})

	Context("Bolus", func() {
		Context("Parse", func() {
			// TODO
		})

		Context("Validate", func() {
			DescribeTable("validates the datum",
				func(mutator func(datum *pump.Bolus), expectedErrors ...error) {
					datum := pumpTest.NewBolus()
					mutator(datum)
					dataTypesTest.ValidateWithExpectedOrigins(datum, structure.Origins(), expectedErrors...)
				},
				Entry("succeeds",
					func(datum *pump.Bolus) {},
				),
				Entry("amount maximum missing",
					func(datum *pump.Bolus) { datum.AmountMaximum = nil },
				),
				Entry("amount maximum invalid",
					func(datum *pump.Bolus) { datum.AmountMaximum.Units = nil },
					errorsTest.WithPointerSource(structureValidator.ErrorValueNotExists(), "/amountMaximum/units"),
				),
				Entry("amount maximum valid",
					func(datum *pump.Bolus) { datum.AmountMaximum = pumpTest.NewBolusAmountMaximum() },
				),
				Entry("extended missing",
					func(datum *pump.Bolus) { datum.Extended = nil },
				),
				Entry("extended invalid",
					func(datum *pump.Bolus) { datum.Extended.Enabled = nil },
					errorsTest.WithPointerSource(structureValidator.ErrorValueNotExists(), "/extended/enabled"),
				),
				Entry("extended valid",
					func(datum *pump.Bolus) { datum.Extended = pumpTest.NewBolusExtended() },
				),
				Entry("multiple errors",
					func(datum *pump.Bolus) {
						datum.AmountMaximum.Units = nil
						datum.Extended.Enabled = nil
					},
					errorsTest.WithPointerSource(structureValidator.ErrorValueNotExists(), "/amountMaximum/units"),
					errorsTest.WithPointerSource(structureValidator.ErrorValueNotExists(), "/extended/enabled"),
				),
			)
		})

		Context("Normalize", func() {
			DescribeTable("normalizes the datum",
				func(mutator func(datum *pump.Bolus)) {
					for _, origin := range structure.Origins() {
						datum := pumpTest.NewBolus()
						mutator(datum)
						expectedDatum := pumpTest.CloneBolus(datum)
						normalizer := dataNormalizer.New(logTest.NewLogger())
						Expect(normalizer).ToNot(BeNil())
						datum.Normalize(normalizer.WithOrigin(origin))
						Expect(normalizer.Error()).To(BeNil())
						Expect(normalizer.Data()).To(BeEmpty())
						Expect(datum).To(Equal(expectedDatum))
					}
				},
				Entry("does not modify the datum",
					func(datum *pump.Bolus) {},
				),
				Entry("does not modify the datum; amount maximum missing",
					func(datum *pump.Bolus) { datum.AmountMaximum = nil },
				),
				Entry("does not modify the datum; extended missing",
					func(datum *pump.Bolus) { datum.Extended = nil },
				),
			)
		})
	})

	Context("BolusMap", func() {
		It("NewBolusMap is successful", func() {
			Expect(pump.NewBolusMap()).To(Equal(&pump.BolusMap{}))
		})

		Context("Validate", func() {
			DescribeTable("validates the datum",
				func(mutator func(datum *pump.BolusMap), expectedErrors ...error) {
					datum := pumpTest.NewBolusMap(3)
					mutator(datum)
					dataTypesTest.ValidateWithExpectedOrigins(datum, structure.Origins(), expectedErrors...)
				},
				Entry("succeeds",
					func(datum *pump.BolusMap) {},
				),
				Entry("empty",
					func(datum *pump.BolusMap) { *datum = *pump.NewBolusMap() },
				),
				Entry("entry missing",
					func(datum *pump.BolusMap) { datum.Set(pumpTest.BolusName(1), nil) },
					errorsTest.WithPointerSource(structureValidator.ErrorValueNotExists(), "/"+pumpTest.BolusName(1)),
				),
				Entry("multiple errors",
					func(datum *pump.BolusMap) {
						datum.Get(pumpTest.BolusName(0)).AmountMaximum.Units = nil
						datum.Get(pumpTest.BolusName(2)).Extended.Enabled = nil
					},
					errorsTest.WithPointerSource(structureValidator.ErrorValueNotExists(), "/"+pumpTest.BolusName(0)+"/amountMaximum/units"),
					errorsTest.WithPointerSource(structureValidator.ErrorValueNotExists(), "/"+pumpTest.BolusName(2)+"/extended/enabled"),
				),
			)
		})

		Context("Normalize", func() {
			It("does not modify the datum", func() {
				for _, origin := range structure.Origins() {
					datum := pumpTest.NewBolusMap(3)
					expectedDatum := pumpTest.CloneBolusMap(datum)
					normalizer := dataNormalizer.New(logTest.NewLogger())
					datum.Normalize(normalizer.WithOrigin(origin))
					Expect(normalizer.Error()).To(BeNil())
					Expect(normalizer.Data()).To(BeEmpty())
					Expect(datum).To(Equal(expectedDatum))
				}
			})
		})
	})
})
