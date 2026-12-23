package sort_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	errorsTest "github.com/tidepool-org/platform/errors/test"
	logTest "github.com/tidepool-org/platform/log/test"
	"github.com/tidepool-org/platform/pointer"
	"github.com/tidepool-org/platform/sort"
	structureValidator "github.com/tidepool-org/platform/structure/validator"
)

var _ = Describe("Sort", func() {
	It("DirectionAscending is expected", func() {
		Expect(sort.DirectionAscending).To(Equal("ascending"))
	})

	It("DirectionDescending is expected", func() {
		Expect(sort.DirectionDescending).To(Equal("descending"))
	})

	It("Directions returns expected", func() {
		Expect(sort.Directions()).To(Equal([]string{"ascending", "descending"}))
	})

	Context("Sort", func() {
		It("NewSort returns the sort", func() {
			Expect(sort.NewSort("time", "descending")).To(Equal(&sort.Sort{Field: pointer.FromString("time"), Direction: pointer.FromString("descending")}))
		})

		DescribeTable("validates the sort",
			func(mutator func(entry *sort.Sort), expectedErrors ...error) {
				entry := sort.NewSort("time", sort.DirectionAscending)
				mutator(entry)
				errorsTest.ExpectEqual(structureValidator.New(logTest.NewLogger()).Validate(entry), expectedErrors...)
			},
			Entry("succeeds", func(entry *sort.Sort) {}),
			Entry("descending", func(entry *sort.Sort) { entry.Direction = pointer.FromString(sort.DirectionDescending) }),
			Entry("field missing", func(entry *sort.Sort) { entry.Field = nil }, errorsTest.WithPointerSource(structureValidator.ErrorValueNotExists(), "/field")),
			Entry("field empty", func(entry *sort.Sort) { entry.Field = pointer.FromString("") }, errorsTest.WithPointerSource(structureValidator.ErrorValueEmpty(), "/field")),
			Entry("direction missing", func(entry *sort.Sort) { entry.Direction = nil }, errorsTest.WithPointerSource(structureValidator.ErrorValueNotExists(), "/direction")),
			Entry("direction invalid", func(entry *sort.Sort) { entry.Direction = pointer.FromString("sideways") }, errorsTest.WithPointerSource(structureValidator.ErrorValueStringNotOneOf("sideways", []string{"ascending", "descending"}), "/direction")),
		)

		DescribeTable("IsDescending",
			func(direction *string, expected bool) {
				Expect((&sort.Sort{Field: pointer.FromString("time"), Direction: direction}).IsDescending()).To(Equal(expected))
			},
			Entry("descending", pointer.FromString(sort.DirectionDescending), true),
			Entry("ascending", pointer.FromString(sort.DirectionAscending), false),
			Entry("missing", nil, false),
		)
	})

	Context("Sorts", func() {
		DescribeTable("validates the sorts",
			func(sorts *sort.Sorts, expectedErrors ...error) {
				errorsTest.ExpectEqual(structureValidator.New(logTest.NewLogger()).Validate(sorts), expectedErrors...)
			},
			Entry("one", &sort.Sorts{sort.NewSort("time", sort.DirectionAscending)}),
			Entry("several", &sort.Sorts{sort.NewSort("sequence", sort.DirectionAscending), sort.NewSort("time", sort.DirectionDescending)}),
			Entry("empty", &sort.Sorts{}, errorsTest.WithPointerSource(structureValidator.ErrorValueEmpty(), "")),
			Entry("nil sort", &sort.Sorts{sort.NewSort("time", sort.DirectionAscending), nil}, errorsTest.WithPointerSource(structureValidator.ErrorValueNotExists(), "/1")),
			Entry("invalid sort", &sort.Sorts{{Field: pointer.FromString("time")}}, errorsTest.WithPointerSource(structureValidator.ErrorValueNotExists(), "/0/direction")),
		)
	})
})
