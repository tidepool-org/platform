package pump_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	dataNormalizer "github.com/tidepool-org/platform/data/normalizer"
	dataTypesCommon "github.com/tidepool-org/platform/data/types/common"
	dataTypesSettingsPump "github.com/tidepool-org/platform/data/types/settings/pump"
	dataTypesSettingsPumpTest "github.com/tidepool-org/platform/data/types/settings/pump/test"
	errorsTest "github.com/tidepool-org/platform/errors/test"
	logTest "github.com/tidepool-org/platform/log/test"
	"github.com/tidepool-org/platform/pointer"
	structureValidator "github.com/tidepool-org/platform/structure/validator"
	"github.com/tidepool-org/platform/test"
)

var _ = Describe("SleepSchedule", func() {
	It("SleepSchedulesMidnightOffsetMaximum is expected", func() {
		Expect(dataTypesSettingsPump.SleepSchedulesMidnightOffsetMaximum).To(Equal(86400))
	})

	It("SleepSchedulesMidnightOffsetMinimum is expected", func() {
		Expect(dataTypesSettingsPump.SleepSchedulesMidnightOffsetMinimum).To(Equal(0))
	})

	Context("NewSleepScheduleMap", func() {
		It("returns successfully with default values", func() {
			datum := dataTypesSettingsPump.NewSleepScheduleMap()
			Expect(datum).ToNot(BeNil())
			Expect(*datum).To(BeEmpty())
		})
	})

	Context("SleepScheduleMap", func() {
		It("serializes the datum as expected", func() {
			datum := dataTypesSettingsPumpTest.RandomSleepScheduleMap(3)
			test.ExpectSerializedObjectBSON(datum, dataTypesSettingsPumpTest.NewObjectFromSleepScheduleMap(datum, test.ObjectFormatBSON))
			test.ExpectSerializedObjectJSON(datum, dataTypesSettingsPumpTest.NewObjectFromSleepScheduleMap(datum, test.ObjectFormatJSON))
		})

		Context("Validate", func() {
			DescribeTable("validates the datum",
				func(mutator func(datum *dataTypesSettingsPump.SleepScheduleMap), expectedErrors ...error) {
					datum := dataTypesSettingsPumpTest.RandomSleepScheduleMap(3)
					mutator(datum)
					errorsTest.ExpectEqual(structureValidator.New(logTest.NewLogger()).Validate(datum), expectedErrors...)
				},
				Entry("succeeds",
					func(datum *dataTypesSettingsPump.SleepScheduleMap) {},
				),
				Entry("empty",
					func(datum *dataTypesSettingsPump.SleepScheduleMap) {
						*datum = *dataTypesSettingsPump.NewSleepScheduleMap()
					},
				),
				Entry("entry missing",
					func(datum *dataTypesSettingsPump.SleepScheduleMap) {
						datum.Set(dataTypesSettingsPumpTest.SleepScheduleName(1), nil)
					},
					errorsTest.WithPointerSource(structureValidator.ErrorValueNotExists(), "/"+dataTypesSettingsPumpTest.SleepScheduleName(1)),
				),
				Entry("entry invalid",
					func(datum *dataTypesSettingsPump.SleepScheduleMap) {
						datum.Get(dataTypesSettingsPumpTest.SleepScheduleName(2)).Start = nil
					},
					errorsTest.WithPointerSource(structureValidator.ErrorValueNotExists(), "/"+dataTypesSettingsPumpTest.SleepScheduleName(2)+"/start"),
				),
			)
		})

		Context("Normalize", func() {
			It("sorts the days of each sleep schedule", func() {
				datum := dataTypesSettingsPumpTest.RandomSleepScheduleMap(2)
				datum.Get(dataTypesSettingsPumpTest.SleepScheduleName(0)).Days = pointer.FromStringArray([]string{"Saturday", "Monday"})
				datum.Get(dataTypesSettingsPumpTest.SleepScheduleName(1)).Days = pointer.FromStringArray([]string{"friday", "sunday"})
				normalizer := dataNormalizer.New(logTest.NewLogger())
				datum.Normalize(normalizer)
				Expect(normalizer.Error()).To(BeNil())
				Expect(*datum.Get(dataTypesSettingsPumpTest.SleepScheduleName(0)).Days).To(Equal([]string{"Monday", "Saturday"}))
				Expect(*datum.Get(dataTypesSettingsPumpTest.SleepScheduleName(1)).Days).To(Equal([]string{"sunday", "friday"}))
			})
		})
	})

	Context("NewSleepSchedule", func() {
		It("returns successfully with default values", func() {
			datum := dataTypesSettingsPump.NewSleepSchedule()
			Expect(datum).ToNot(BeNil())
			Expect(datum.Enabled).To(BeNil())
			Expect(datum.Days).To(BeNil())
			Expect(datum.Start).To(BeNil())
			Expect(datum.End).To(BeNil())
		})
	})

	Context("SleepSchedule", func() {
		DescribeTable("serializes the datum as expected",
			func(mutator func(datum *dataTypesSettingsPump.SleepSchedule)) {
				datum := dataTypesSettingsPumpTest.RandomSleepSchedule()
				mutator(datum)
				test.ExpectSerializedObjectBSON(datum, dataTypesSettingsPumpTest.NewObjectFromSleepSchedule(datum, test.ObjectFormatBSON))
				test.ExpectSerializedObjectJSON(datum, dataTypesSettingsPumpTest.NewObjectFromSleepSchedule(datum, test.ObjectFormatJSON))
			},
			Entry("succeeds",
				func(datum *dataTypesSettingsPump.SleepSchedule) {},
			),
			Entry("empty",
				func(datum *dataTypesSettingsPump.SleepSchedule) { *datum = dataTypesSettingsPump.SleepSchedule{} },
			),
		)

		Context("Validate", func() {
			DescribeTable("validates the datum",
				func(mutator func(datum *dataTypesSettingsPump.SleepSchedule), expectedErrors ...error) {
					datum := dataTypesSettingsPumpTest.RandomSleepSchedule()
					mutator(datum)
					errorsTest.ExpectEqual(structureValidator.New(logTest.NewLogger()).Validate(datum), expectedErrors...)
				},
				Entry("succeeds",
					func(datum *dataTypesSettingsPump.SleepSchedule) {},
				),
				Entry("enabled missing",
					func(datum *dataTypesSettingsPump.SleepSchedule) { datum.Enabled = nil },
					errorsTest.WithPointerSource(structureValidator.ErrorValueNotExists(), "/enabled"),
				),
				Entry("disabled without days, start and end",
					func(datum *dataTypesSettingsPump.SleepSchedule) {
						datum.Enabled = pointer.FromBool(false)
						datum.Days = nil
						datum.Start = nil
						datum.End = nil
					},
				),
				Entry("disabled with invalid days, start and end",
					func(datum *dataTypesSettingsPump.SleepSchedule) {
						datum.Enabled = pointer.FromBool(false)
						datum.Days = pointer.FromStringArray([]string{"invalid"})
						datum.Start = pointer.FromInt(-1)
						datum.End = pointer.FromInt(dataTypesSettingsPump.SleepSchedulesMidnightOffsetMaximum + 1)
					},
					errorsTest.WithPointerSource(structureValidator.ErrorValueStringNotOneOf("invalid", dataTypesCommon.DaysOfWeek()), "/days/0"),
					errorsTest.WithPointerSource(structureValidator.ErrorValueNotInRange(-1, dataTypesSettingsPump.SleepSchedulesMidnightOffsetMinimum, dataTypesSettingsPump.SleepSchedulesMidnightOffsetMaximum), "/start"),
					errorsTest.WithPointerSource(structureValidator.ErrorValueNotInRange(dataTypesSettingsPump.SleepSchedulesMidnightOffsetMaximum+1, dataTypesSettingsPump.SleepSchedulesMidnightOffsetMinimum, dataTypesSettingsPump.SleepSchedulesMidnightOffsetMaximum), "/end"),
				),
				Entry("days missing",
					func(datum *dataTypesSettingsPump.SleepSchedule) { datum.Days = nil },
					errorsTest.WithPointerSource(structureValidator.ErrorValueNotExists(), "/days"),
				),
				Entry("days capitalized",
					func(datum *dataTypesSettingsPump.SleepSchedule) {
						datum.Days = pointer.FromStringArray([]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"})
					},
				),
				Entry("days contains invalid",
					func(datum *dataTypesSettingsPump.SleepSchedule) {
						datum.Days = pointer.FromStringArray([]string{"invalid", dataTypesCommon.DayMonday})
					},
					errorsTest.WithPointerSource(structureValidator.ErrorValueStringNotOneOf("invalid", dataTypesCommon.DaysOfWeek()), "/days/0"),
				),
				Entry("days contains duplicate",
					func(datum *dataTypesSettingsPump.SleepSchedule) {
						datum.Days = pointer.FromStringArray([]string{dataTypesCommon.DayMonday, dataTypesCommon.DayMonday})
					},
					errorsTest.WithPointerSource(structureValidator.ErrorValueDuplicate(), "/days/1"),
				),
				Entry("start missing",
					func(datum *dataTypesSettingsPump.SleepSchedule) { datum.Start = nil },
					errorsTest.WithPointerSource(structureValidator.ErrorValueNotExists(), "/start"),
				),
				Entry("start out of range (lower)",
					func(datum *dataTypesSettingsPump.SleepSchedule) { datum.Start = pointer.FromInt(-1) },
					errorsTest.WithPointerSource(structureValidator.ErrorValueNotInRange(-1, dataTypesSettingsPump.SleepSchedulesMidnightOffsetMinimum, dataTypesSettingsPump.SleepSchedulesMidnightOffsetMaximum), "/start"),
				),
				Entry("start in range (lower)",
					func(datum *dataTypesSettingsPump.SleepSchedule) {
						datum.Start = pointer.FromInt(dataTypesSettingsPump.SleepSchedulesMidnightOffsetMinimum)
					},
				),
				Entry("start in range (upper)",
					func(datum *dataTypesSettingsPump.SleepSchedule) {
						datum.Start = pointer.FromInt(dataTypesSettingsPump.SleepSchedulesMidnightOffsetMaximum)
					},
				),
				Entry("start out of range (upper)",
					func(datum *dataTypesSettingsPump.SleepSchedule) {
						datum.Start = pointer.FromInt(dataTypesSettingsPump.SleepSchedulesMidnightOffsetMaximum + 1)
					},
					errorsTest.WithPointerSource(structureValidator.ErrorValueNotInRange(dataTypesSettingsPump.SleepSchedulesMidnightOffsetMaximum+1, dataTypesSettingsPump.SleepSchedulesMidnightOffsetMinimum, dataTypesSettingsPump.SleepSchedulesMidnightOffsetMaximum), "/start"),
				),
				Entry("end missing",
					func(datum *dataTypesSettingsPump.SleepSchedule) { datum.End = nil },
					errorsTest.WithPointerSource(structureValidator.ErrorValueNotExists(), "/end"),
				),
				Entry("end before start, as it ends the next day",
					func(datum *dataTypesSettingsPump.SleepSchedule) {
						datum.Start = pointer.FromInt(82800)
						datum.End = pointer.FromInt(25200)
					},
				),
				Entry("end out of range (lower)",
					func(datum *dataTypesSettingsPump.SleepSchedule) { datum.End = pointer.FromInt(-1) },
					errorsTest.WithPointerSource(structureValidator.ErrorValueNotInRange(-1, dataTypesSettingsPump.SleepSchedulesMidnightOffsetMinimum, dataTypesSettingsPump.SleepSchedulesMidnightOffsetMaximum), "/end"),
				),
				Entry("end in range (lower)",
					func(datum *dataTypesSettingsPump.SleepSchedule) {
						datum.End = pointer.FromInt(dataTypesSettingsPump.SleepSchedulesMidnightOffsetMinimum)
					},
				),
				Entry("end in range (upper)",
					func(datum *dataTypesSettingsPump.SleepSchedule) {
						datum.End = pointer.FromInt(dataTypesSettingsPump.SleepSchedulesMidnightOffsetMaximum)
					},
				),
				Entry("end out of range (upper)",
					func(datum *dataTypesSettingsPump.SleepSchedule) {
						datum.End = pointer.FromInt(dataTypesSettingsPump.SleepSchedulesMidnightOffsetMaximum + 1)
					},
					errorsTest.WithPointerSource(structureValidator.ErrorValueNotInRange(dataTypesSettingsPump.SleepSchedulesMidnightOffsetMaximum+1, dataTypesSettingsPump.SleepSchedulesMidnightOffsetMinimum, dataTypesSettingsPump.SleepSchedulesMidnightOffsetMaximum), "/end"),
				),
				Entry("multiple errors",
					func(datum *dataTypesSettingsPump.SleepSchedule) {
						datum.Days = nil
						datum.Start = nil
						datum.End = nil
					},
					errorsTest.WithPointerSource(structureValidator.ErrorValueNotExists(), "/days"),
					errorsTest.WithPointerSource(structureValidator.ErrorValueNotExists(), "/start"),
					errorsTest.WithPointerSource(structureValidator.ErrorValueNotExists(), "/end"),
				),
			)
		})

		Context("Normalize", func() {
			It("sorts the days from sunday, keeping their case", func() {
				datum := dataTypesSettingsPumpTest.RandomSleepSchedule()
				datum.Days = pointer.FromStringArray([]string{"Saturday", "Monday", "Sunday", "Wednesday"})
				normalizer := dataNormalizer.New(logTest.NewLogger())
				datum.Normalize(normalizer)
				Expect(normalizer.Error()).To(BeNil())
				Expect(*datum.Days).To(Equal([]string{"Sunday", "Monday", "Wednesday", "Saturday"}))
			})

			It("does not modify the datum without days", func() {
				datum := dataTypesSettingsPumpTest.RandomSleepSchedule()
				datum.Days = nil
				expectedDatum := dataTypesSettingsPumpTest.CloneSleepSchedule(datum)
				normalizer := dataNormalizer.New(logTest.NewLogger())
				datum.Normalize(normalizer)
				Expect(normalizer.Error()).To(BeNil())
				Expect(datum).To(Equal(expectedDatum))
			})
		})
	})
})
