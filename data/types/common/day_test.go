package common_test

import (
	"sort"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/tidepool-org/platform/data/types/common"
	"github.com/tidepool-org/platform/errors"
	"github.com/tidepool-org/platform/structure/validator"
)

var _ = Describe("Day", func() {
	It("DaysOfWeek returns expected", func() {
		Expect(common.DaysOfWeek()).To(Equal([]string{"sunday", "monday", "tuesday", "wednesday", "thursday", "friday", "saturday"}))
		Expect(common.DaysOfWeek()).To(Equal([]string{
			common.DaySunday,
			common.DayMonday,
			common.DayTuesday,
			common.DayWednesday,
			common.DayThursday,
			common.DayFriday,
			common.DaySaturday,
		}))
	})

	Context("DayIndex", func() {
		DescribeTable("return the expected index when the day",
			func(day string, expectedIndex int, expectedErr error) {
				actualIndex, actualError := common.DayIndex(day)
				Expect(actualIndex).To(Equal(expectedIndex))
				if expectedErr == nil {
					Expect(actualError).To(BeNil())
				} else {
					Expect(actualError.Error()).To(Equal(expectedErr.Error()))
				}
			},
			Entry("is an empty string", "", 0, errors.New("invalid day of the week")),
			Entry("is sunday", common.DaySunday, 1, nil),
			Entry("is monday", common.DayMonday, 2, nil),
			Entry("is tuesday", common.DayTuesday, 3, nil),
			Entry("is wednesday", common.DayWednesday, 4, nil),
			Entry("is thursday", common.DayThursday, 5, nil),
			Entry("is friday", common.DayFriday, 6, nil),
			Entry("is saturday", common.DaySaturday, 7, nil),
			Entry("is capitalized", "Saturday", 7, nil),
			Entry("is uppercase", "MONDAY", 2, nil),
			Entry("is an invalid string", "invalid", 0, errors.New("invalid day of the week")),
		)
	})

	Context("DaysOfWeekByDayIndex", func() {
		It("sorts days of the week from sunday, in any case, before anything else", func() {
			days := []string{"invalid", "Saturday", "monday", "another", "SUNDAY", "Wednesday"}
			sort.Sort(common.DaysOfWeekByDayIndex(days))
			Expect(days).To(Equal([]string{"SUNDAY", "monday", "Wednesday", "Saturday", "another", "invalid"}))
		})
	})

	Context("ValidateDayOfWeek", func() {
		DescribeTable("return error when invalid",
			func(day string, expectedErr error) {
				actualError := common.ValidateDayOfWeek(day)
				if expectedErr == nil {
					Expect(actualError).To(BeNil())
				} else {
					Expect(actualError.Error()).To(Equal(expectedErr.Error()))
				}
			},
			Entry("ok when same case", "tuesday", nil),
			Entry("ok when capitalized", "Thursday", nil),
			Entry("ok when mixed case", "FriDAY", nil),
			Entry("ok when uppercase", "SUNDAY", nil),
			Entry("invalid when empty", "", validator.ErrorValueEmpty()),
			Entry("invalid when not a day of the week", "monday2", validator.ErrorValueStringNotOneOf("monday2", common.DaysOfWeek())),
		)
	})
})
