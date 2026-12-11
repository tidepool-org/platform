package data_test

import (
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/tidepool-org/platform/data"
	errorsTest "github.com/tidepool-org/platform/errors/test"
	logTest "github.com/tidepool-org/platform/log/test"
	"github.com/tidepool-org/platform/pointer"
	structureParser "github.com/tidepool-org/platform/structure/parser"
	structureTest "github.com/tidepool-org/platform/structure/test"
	structureValidator "github.com/tidepool-org/platform/structure/validator"
	"github.com/tidepool-org/platform/test"
	"github.com/tidepool-org/platform/times"
)

var _ = Describe("Data", func() {
	Context("SelectorDeduplicator", func() {
		Context("Matches", func() {
			hash := pointer.FromString(data.NewID())

			DescribeTable("return the expected results when the selector deduplicator",
				func(deduplicator *data.SelectorDeduplicator, otherDeduplicator *data.SelectorDeduplicator, expectedResult bool) {
					Expect(deduplicator.Matches(otherDeduplicator)).To(Equal(expectedResult))
				},
				Entry("both are nil", nil, nil, false),
				Entry("deduplicator is nil", nil, &data.SelectorDeduplicator{}, false),
				Entry("other deduplicator is nil", &data.SelectorDeduplicator{}, nil, false),
				Entry("both hashes are nil", &data.SelectorDeduplicator{}, &data.SelectorDeduplicator{}, false),
				Entry("deduplicator hash is nil", &data.SelectorDeduplicator{}, &data.SelectorDeduplicator{Hash: hash}, false),
				Entry("other deduplicator hash is nil", &data.SelectorDeduplicator{Hash: hash}, &data.SelectorDeduplicator{}, false),
				Entry("hash mismatch", &data.SelectorDeduplicator{Hash: hash}, &data.SelectorDeduplicator{Hash: pointer.FromString("mismatch")}, false),
				Entry("hash match", &data.SelectorDeduplicator{Hash: hash}, &data.SelectorDeduplicator{Hash: hash}, true),
			)
		})
	})

	Context("SelectorOrigin", func() {
		Context("Matches", func() {
			id := pointer.FromString(data.NewID())

			DescribeTable("return the expected results when the selector origin",
				func(origin *data.SelectorOrigin, otherOrigin *data.SelectorOrigin, expectedResult bool) {
					Expect(origin.Matches(otherOrigin)).To(Equal(expectedResult))
				},
				Entry("both are nil", nil, nil, false),
				Entry("origin is nil", nil, &data.SelectorOrigin{}, false),
				Entry("other origin is nil", &data.SelectorOrigin{}, nil, false),
				Entry("id is nil", &data.SelectorOrigin{}, &data.SelectorOrigin{}, false),
				Entry("origin id is nil", &data.SelectorOrigin{}, &data.SelectorOrigin{ID: id}, false),
				Entry("other origin id is nil", &data.SelectorOrigin{ID: id}, &data.SelectorOrigin{}, false),
				Entry("id mismatch", &data.SelectorOrigin{ID: id}, &data.SelectorOrigin{ID: pointer.FromString("mismatch")}, false),
				Entry("id includes", &data.SelectorOrigin{ID: id}, &data.SelectorOrigin{ID: id}, true),
			)
		})

		Context("NewerThan", func() {
			now := time.Now()
			tm := pointer.FromString(now.Format(time.RFC3339Nano))

			DescribeTable("return the expected results when the selector origin",
				func(origin *data.SelectorOrigin, otherOrigin *data.SelectorOrigin, expectedResult bool) {
					Expect(origin.NewerThan(otherOrigin)).To(Equal(expectedResult))
				},
				Entry("both are nil", nil, nil, false),
				Entry("both times are nil", &data.SelectorOrigin{}, &data.SelectorOrigin{}, false),
				Entry("origin is nil", nil, &data.SelectorOrigin{Time: tm}, false),
				Entry("origin time is nil", &data.SelectorOrigin{}, &data.SelectorOrigin{Time: tm}, false),
				Entry("origin time is unparsable", &data.SelectorOrigin{Time: pointer.FromString("unparsable")}, &data.SelectorOrigin{Time: tm}, false),
				Entry("other origin is nil", &data.SelectorOrigin{Time: tm}, nil, true),
				Entry("other origin time is nil", &data.SelectorOrigin{Time: tm}, &data.SelectorOrigin{}, true),
				Entry("other origin time is unparsable", &data.SelectorOrigin{Time: tm}, &data.SelectorOrigin{Time: pointer.FromString("unparsable")}, true),
				Entry("time earlier", &data.SelectorOrigin{Time: tm}, &data.SelectorOrigin{Time: pointer.FromString(now.Add(time.Hour).Format(time.RFC3339Nano))}, false),
				Entry("time same", &data.SelectorOrigin{Time: tm}, &data.SelectorOrigin{Time: tm}, false),
				Entry("time same in different time zone", &data.SelectorOrigin{Time: tm}, &data.SelectorOrigin{Time: pointer.FromString(now.In(time.FixedZone("Etc/GMT-1", int(-time.Hour.Seconds()))).Format(time.RFC3339Nano))}, false),
				Entry("time later", &data.SelectorOrigin{Time: tm}, &data.SelectorOrigin{Time: pointer.FromString(now.Add(-time.Hour).Format(time.RFC3339Nano))}, true),
			)
		})
	})

	Context("SelectorDataRaw", func() {
		Context("Matches", func() {
			id := pointer.FromString(data.NewID())

			DescribeTable("return the expected results when the selector data raw",
				func(dataRaw *data.SelectorDataRaw, otherDataRaw *data.SelectorDataRaw, expectedResult bool) {
					Expect(dataRaw.Matches(otherDataRaw)).To(Equal(expectedResult))
				},
				Entry("both are nil", nil, nil, false),
				Entry("data raw is nil", nil, &data.SelectorDataRaw{ID: id}, false),
				Entry("other data raw is nil", &data.SelectorDataRaw{ID: id}, nil, false),
				Entry("id is nil", &data.SelectorDataRaw{}, &data.SelectorDataRaw{ID: id}, false),
				Entry("other id is nil", &data.SelectorDataRaw{ID: id}, &data.SelectorDataRaw{}, false),
				Entry("id mismatch", &data.SelectorDataRaw{ID: id}, &data.SelectorDataRaw{ID: pointer.FromString("mismatch")}, false),
				Entry("id match", &data.SelectorDataRaw{ID: id}, &data.SelectorDataRaw{ID: id}, true),
			)
		})

		Context("Validate", func() {
			DescribeTable("validates the selector data raw",
				func(mutator func(dataRaw *data.SelectorDataRaw), expectedErrors ...error) {
					dataRaw := &data.SelectorDataRaw{ID: pointer.FromString(data.NewID())}
					mutator(dataRaw)
					errorsTest.ExpectEqual(structureValidator.New(logTest.NewLogger()).Validate(dataRaw), expectedErrors...)
				},
				Entry("succeeds", func(dataRaw *data.SelectorDataRaw) {}),
				Entry("id missing", func(dataRaw *data.SelectorDataRaw) { dataRaw.ID = nil }, errorsTest.WithPointerSource(structureValidator.ErrorValueNotExists(), "/id")),
				Entry("id empty", func(dataRaw *data.SelectorDataRaw) { dataRaw.ID = pointer.FromString("") }, errorsTest.WithPointerSource(structureValidator.ErrorValueEmpty(), "/id")),
			)
		})
	})

	Context("SelectorProvenance", func() {
		Context("Matches", func() {
			id := pointer.FromString(data.NewID())

			DescribeTable("return the expected results when the selector provenance",
				func(provenance *data.SelectorProvenance, otherProvenance *data.SelectorProvenance, expectedResult bool) {
					Expect(provenance.Matches(otherProvenance)).To(Equal(expectedResult))
				},
				Entry("both are nil", nil, nil, false),
				Entry("provenance is nil", nil, &data.SelectorProvenance{DataRaw: &data.SelectorDataRaw{ID: id}}, false),
				Entry("other provenance is nil", &data.SelectorProvenance{DataRaw: &data.SelectorDataRaw{ID: id}}, nil, false),
				Entry("data raw is nil", &data.SelectorProvenance{}, &data.SelectorProvenance{DataRaw: &data.SelectorDataRaw{ID: id}}, false),
				Entry("data raw id mismatch", &data.SelectorProvenance{DataRaw: &data.SelectorDataRaw{ID: id}}, &data.SelectorProvenance{DataRaw: &data.SelectorDataRaw{ID: pointer.FromString("mismatch")}}, false),
				Entry("data raw id match", &data.SelectorProvenance{DataRaw: &data.SelectorDataRaw{ID: id}}, &data.SelectorProvenance{DataRaw: &data.SelectorDataRaw{ID: id}}, true),
			)
		})

		Context("Validate", func() {
			DescribeTable("validates the selector provenance",
				func(provenance *data.SelectorProvenance, expectedErrors ...error) {
					errorsTest.ExpectEqual(structureValidator.New(logTest.NewLogger()).Validate(provenance), expectedErrors...)
				},
				Entry("succeeds", &data.SelectorProvenance{DataRaw: &data.SelectorDataRaw{ID: pointer.FromString(data.NewID())}}),
				Entry("data raw missing", &data.SelectorProvenance{}, errorsTest.WithPointerSource(structureValidator.ErrorValueNotExists(), "/dataRaw")),
				Entry("data raw id missing", &data.SelectorProvenance{DataRaw: &data.SelectorDataRaw{}}, errorsTest.WithPointerSource(structureValidator.ErrorValueNotExists(), "/dataRaw/id")),
			)
		})
	})

	It("DataSortFieldTime is expected", func() {
		Expect(data.DataSortFieldTime).To(Equal("time"))
	})

	Context("DataFilter", func() {
		Context("Validate", func() {
			from := time.Now().Add(-time.Hour)
			to := time.Now()

			DescribeTable("validates the data filter",
				func(filter *data.DataFilter, expectedErrors ...error) {
					errorsTest.ExpectEqual(structureValidator.New(logTest.NewLogger()).Validate(filter), expectedErrors...)
				},
				Entry("type", &data.DataFilter{Type: pointer.FromString("basal")}),
				Entry("type, subtype and time range", &data.DataFilter{Type: pointer.FromString("deviceEvent"), SubType: pointer.FromString("status"), Time: &times.TimeRange{From: &from, To: &to}}),
				Entry("time range end only", &data.DataFilter{Type: pointer.FromString("basal"), Time: &times.TimeRange{To: &to}}),
				Entry("type missing", &data.DataFilter{}, errorsTest.WithPointerSource(structureValidator.ErrorValueNotExists(), "/type")),
				Entry("type empty", &data.DataFilter{Type: pointer.FromString("")}, errorsTest.WithPointerSource(structureValidator.ErrorValueEmpty(), "/type")),
				Entry("subtype empty", &data.DataFilter{Type: pointer.FromString("deviceEvent"), SubType: pointer.FromString("")}, errorsTest.WithPointerSource(structureValidator.ErrorValueEmpty(), "/subType")),
				Entry("time range end before start", &data.DataFilter{Type: pointer.FromString("basal"), Time: &times.TimeRange{From: &to, To: &from}}, errorsTest.WithPointerSource(structureValidator.ErrorValueTimeNotAfter(from, to), "/time/to")),
			)
		})
	})

	Context("Selector", func() {
		Context("Validate", func() {
			DescribeTable("validates the selector",
				func(selector *data.Selector, expectedErrors ...error) {
					errorsTest.ExpectEqual(structureValidator.New(logTest.NewLogger()).Validate(selector), expectedErrors...)
				},
				Entry("provenance", &data.Selector{Provenance: &data.SelectorProvenance{DataRaw: &data.SelectorDataRaw{ID: pointer.FromString(data.NewID())}}}),
				Entry("provenance data raw id missing", &data.Selector{Provenance: &data.SelectorProvenance{DataRaw: &data.SelectorDataRaw{}}}, errorsTest.WithPointerSource(structureValidator.ErrorValueNotExists(), "/provenance/dataRaw/id")),
				Entry("provenance with id", &data.Selector{ID: pointer.FromString(data.NewID()), Provenance: &data.SelectorProvenance{DataRaw: &data.SelectorDataRaw{ID: pointer.FromString(data.NewID())}}}, errorsTest.WithPointerSource(structureValidator.ErrorValueExists(), "/provenance")),
				Entry("provenance with deduplicator", &data.Selector{Deduplicator: &data.SelectorDeduplicator{Hash: pointer.FromString(data.NewID())}, Provenance: &data.SelectorProvenance{DataRaw: &data.SelectorDataRaw{ID: pointer.FromString(data.NewID())}}}, errorsTest.WithPointerSource(structureValidator.ErrorValueExists(), "/provenance")),
				Entry("provenance with origin", &data.Selector{Origin: &data.SelectorOrigin{ID: pointer.FromString(data.NewID())}, Provenance: &data.SelectorProvenance{DataRaw: &data.SelectorDataRaw{ID: pointer.FromString(data.NewID())}}}, errorsTest.WithPointerSource(structureValidator.ErrorValueExists(), "/provenance")),
				Entry("provenance with time", &data.Selector{Time: pointer.FromTime(time.Now()), Provenance: &data.SelectorProvenance{DataRaw: &data.SelectorDataRaw{ID: pointer.FromString(data.NewID())}}}, errorsTest.WithPointerSource(structureValidator.ErrorValueExists(), "/time")),
				Entry("nothing", &data.Selector{}, errorsTest.WithPointerSource(structureValidator.ErrorValuesNotExistForOne("id", "deduplicator", "origin", "provenance"), "")),
				Entry("id with revision", &data.Selector{ID: pointer.FromString(data.NewID()), Revision: pointer.FromInt(0)}),
				Entry("id with origin", &data.Selector{ID: pointer.FromString(data.NewID()), Origin: &data.SelectorOrigin{ID: pointer.FromString(data.NewID())}}, errorsTest.WithPointerSource(structureValidator.ErrorValueExists(), "/origin")),
				Entry("id with deduplicator", &data.Selector{ID: pointer.FromString(data.NewID()), Deduplicator: &data.SelectorDeduplicator{Hash: pointer.FromString(data.NewID())}}, errorsTest.WithPointerSource(structureValidator.ErrorValueExists(), "/deduplicator")),
				Entry("id with negative revision", &data.Selector{ID: pointer.FromString(data.NewID()), Revision: pointer.FromInt(-1)}, errorsTest.WithPointerSource(structureValidator.ErrorValueNotGreaterThanOrEqualTo(-1, 0), "/revision")),
				Entry("origin with revision", &data.Selector{Origin: &data.SelectorOrigin{ID: pointer.FromString(data.NewID())}, Revision: pointer.FromInt(2)}),
				Entry("deduplicator with revision", &data.Selector{Deduplicator: &data.SelectorDeduplicator{Hash: pointer.FromString(data.NewID())}, Revision: pointer.FromInt(2)}),
				Entry("provenance with revision", &data.Selector{Provenance: &data.SelectorProvenance{DataRaw: &data.SelectorDataRaw{ID: pointer.FromString(data.NewID())}}, Revision: pointer.FromInt(1)}),
				Entry("origin with negative revision", &data.Selector{Origin: &data.SelectorOrigin{ID: pointer.FromString(data.NewID())}, Revision: pointer.FromInt(-1)}, errorsTest.WithPointerSource(structureValidator.ErrorValueNotGreaterThanOrEqualTo(-1, 0), "/revision")),
				Entry("revision only", &data.Selector{Revision: pointer.FromInt(1)}, errorsTest.WithPointerSource(structureValidator.ErrorValuesNotExistForOne("id", "deduplicator", "origin", "provenance"), "")),
			)
		})

		Context("Parse", func() {
			It("parses the revision", func() {
				id := data.NewID()
				object := map[string]any{"id": id, "revision": 3}
				parser := structureParser.NewObject(logTest.NewLogger(), &object)
				Expect(data.ParseSelector(parser)).To(Equal(&data.Selector{ID: pointer.FromString(id), Revision: pointer.FromInt(3)}))
				Expect(parser.NotParsed()).To(BeEmpty())
			})

			It("does not parse a provenance selector from a request", func() {
				object := map[string]any{"provenance": map[string]any{"dataRaw": map[string]any{"id": data.NewID()}}}
				parser := structureParser.NewObject(logTest.NewLogger(), &object)
				selector := data.ParseSelector(parser)
				Expect(selector).ToNot(BeNil())
				Expect(selector.Provenance).To(BeNil())
				Expect(parser.NotParsed()).To(HaveKey("provenance"))
			})
		})

		Context("Matches", func() {
			id := pointer.FromString(data.NewID())
			deduplicatorHash := pointer.FromString(data.NewID())
			originID := pointer.FromString(data.NewID())
			dataRawID := pointer.FromString(data.NewID())

			DescribeTable("return the expected results when the selector",
				func(selector *data.Selector, otherSector *data.Selector, expectedResult bool) {
					Expect(selector.Matches(otherSector)).To(Equal(expectedResult))
				},
				Entry("both are nil", nil, nil, false),
				Entry("selector is nil", nil, &data.Selector{}, false),
				Entry("other selector is nil", &data.Selector{}, nil, false),
				Entry("id, deduplicator, and origin are nil", &data.Selector{}, &data.Selector{}, false),
				Entry("other selector id is nil", &data.Selector{ID: id}, &data.Selector{}, false),
				Entry("other selector id mismatch", &data.Selector{ID: id}, &data.Selector{ID: pointer.FromString("mismatch")}, false),
				Entry("other selector id match", &data.Selector{ID: id}, &data.Selector{ID: id}, true),
				Entry("other selector deduplicator is nil", &data.Selector{Deduplicator: &data.SelectorDeduplicator{Hash: deduplicatorHash}}, &data.Selector{}, false),
				Entry("other selector deduplicator id mismatch", &data.Selector{Deduplicator: &data.SelectorDeduplicator{Hash: deduplicatorHash}}, &data.Selector{Deduplicator: &data.SelectorDeduplicator{Hash: pointer.FromString("mismatch")}}, false),
				Entry("other selector deduplicator match", &data.Selector{Deduplicator: &data.SelectorDeduplicator{Hash: deduplicatorHash}}, &data.Selector{Deduplicator: &data.SelectorDeduplicator{Hash: deduplicatorHash}}, true),
				Entry("other selector origin is nil", &data.Selector{Origin: &data.SelectorOrigin{ID: originID}}, &data.Selector{}, false),
				Entry("other selector origin id mismatch", &data.Selector{Origin: &data.SelectorOrigin{ID: originID}}, &data.Selector{Origin: &data.SelectorOrigin{ID: pointer.FromString("mismatch")}}, false),
				Entry("other selector origin match", &data.Selector{Origin: &data.SelectorOrigin{ID: originID}}, &data.Selector{Origin: &data.SelectorOrigin{ID: originID}}, true),
				Entry("other selector provenance is nil", &data.Selector{Provenance: &data.SelectorProvenance{DataRaw: &data.SelectorDataRaw{ID: dataRawID}}}, &data.Selector{}, false),
				Entry("other selector provenance data raw id mismatch", &data.Selector{Provenance: &data.SelectorProvenance{DataRaw: &data.SelectorDataRaw{ID: dataRawID}}}, &data.Selector{Provenance: &data.SelectorProvenance{DataRaw: &data.SelectorDataRaw{ID: pointer.FromString("mismatch")}}}, false),
				Entry("other selector provenance match", &data.Selector{Provenance: &data.SelectorProvenance{DataRaw: &data.SelectorDataRaw{ID: dataRawID}}}, &data.Selector{Provenance: &data.SelectorProvenance{DataRaw: &data.SelectorDataRaw{ID: dataRawID}}}, true),
			)
		})

		Context("NewerThan", func() {
			now := time.Now()
			id := pointer.FromString(data.NewID())
			tm := pointer.FromTime(now)
			tmString := pointer.FromString(tm.Format(time.RFC3339Nano))

			DescribeTable("return the expected results when the selector",
				func(deduplicator *data.Selector, otherDeduplicator *data.Selector, expectedResult bool) {
					Expect(deduplicator.NewerThan(otherDeduplicator)).To(Equal(expectedResult))
				},
				Entry("both are nil", nil, nil, false),
				Entry("selector is nil", nil, &data.Selector{}, false),
				Entry("other selector is nil", &data.Selector{}, nil, true),
				Entry("id, deduplicator, and origin are nil", &data.Selector{}, &data.Selector{}, false),
				Entry("selector time is nil", &data.Selector{ID: id}, &data.Selector{Time: tm}, false),
				Entry("other selector time is nil", &data.Selector{ID: id, Time: tm}, &data.Selector{}, true),
				Entry("selector time earlier", &data.Selector{ID: id, Time: tm}, &data.Selector{Time: pointer.FromTime(now.Add(time.Hour))}, false),
				Entry("selector time same", &data.Selector{ID: id, Time: tm}, &data.Selector{Time: tm}, false),
				Entry("selector time same in different time zone", &data.Selector{ID: id, Time: tm}, &data.Selector{Time: pointer.FromTime(now.In(time.FixedZone("Etc/GMT-1", int(-time.Hour.Seconds()))))}, false),
				Entry("selector time later", &data.Selector{ID: id, Time: tm}, &data.Selector{Time: pointer.FromTime(now.Add(-time.Hour))}, true),
				Entry("other selector deduplicator is nil", &data.Selector{Deduplicator: &data.SelectorDeduplicator{}}, &data.Selector{}, true),
				Entry("other selector deduplicator is not nil", &data.Selector{Deduplicator: &data.SelectorDeduplicator{}}, &data.Selector{Deduplicator: &data.SelectorDeduplicator{}}, true),
				Entry("other selector origin is nil", &data.Selector{Origin: &data.SelectorOrigin{}}, &data.Selector{}, true),
				Entry("selector origin time is nil", &data.Selector{}, &data.Selector{Origin: &data.SelectorOrigin{Time: tmString}}, false),
				Entry("other selector origin time is nil", &data.Selector{Origin: &data.SelectorOrigin{Time: tmString}}, &data.Selector{}, true),
				Entry("selector origin time earlier", &data.Selector{Origin: &data.SelectorOrigin{Time: tmString}}, &data.Selector{Origin: &data.SelectorOrigin{Time: pointer.FromString(now.Add(time.Hour).Format(time.RFC3339Nano))}}, false),
				Entry("selector origin time same", &data.Selector{Origin: &data.SelectorOrigin{Time: tmString}}, &data.Selector{Origin: &data.SelectorOrigin{Time: tmString}}, false),
				Entry("selector origin time same in different time zone", &data.Selector{Origin: &data.SelectorOrigin{Time: tmString}}, &data.Selector{Origin: &data.SelectorOrigin{Time: pointer.FromString(now.In(time.FixedZone("Etc/GMT-1", int(-time.Hour.Seconds()))).Format(time.RFC3339Nano))}}, false),
				Entry("selector origin time later", &data.Selector{Origin: &data.SelectorOrigin{Time: tmString}}, &data.Selector{Origin: &data.SelectorOrigin{Time: pointer.FromString(now.Add(-time.Hour).Format(time.RFC3339Nano))}}, true),
				Entry("selector provenance is never newer", &data.Selector{Provenance: &data.SelectorProvenance{DataRaw: &data.SelectorDataRaw{ID: id}}}, &data.Selector{Provenance: &data.SelectorProvenance{DataRaw: &data.SelectorDataRaw{ID: id}}}, false),
			)
		})
	})

	Context("NewID", func() {
		It("returns a string of 32 lowercase hexadecimal characters", func() {
			Expect(data.NewID()).To(MatchRegexp("^[0-9a-f]{32}$"))
		})

		It("returns different IDs for each invocation", func() {
			Expect(data.NewID()).ToNot(Equal(data.NewID()))
		})
	})

	Context("IsValidID, IDValidator, and ValidateID", func() {
		DescribeTable("return the expected results when the input",
			func(value string, expectedErrors ...error) {
				Expect(data.IsValidID(value)).To(Equal(len(expectedErrors) == 0))
				errorReporter := structureTest.NewErrorReporter()
				data.IDValidator(value, errorReporter)
				errorsTest.ExpectEqual(errorReporter.Error(), expectedErrors...)
				errorsTest.ExpectEqual(data.ValidateID(value), expectedErrors...)
			},
			Entry("is empty", "", structureValidator.ErrorValueEmpty()),
			Entry("has string length out of range (lower)", "0123456789abcdef0123456789abcde", data.ErrorValueStringAsIDNotValid("0123456789abcdef0123456789abcde")),
			Entry("has string length in range", test.RandomStringFromRangeAndCharset(32, 32, test.CharsetHexadecimalLowercase)),
			Entry("has string length in range for Jellyfish", test.RandomStringFromRangeAndCharset(32, 32, test.CharsetNumeric+test.CharsetLowercase)),
			Entry("has string length out of range (upper)", "0123456789abcdef0123456789abcdef0", data.ErrorValueStringAsIDNotValid("0123456789abcdef0123456789abcdef0")),
			Entry("has uppercase characters", "0123456789ABCDEF0123456789abcdef", data.ErrorValueStringAsIDNotValid("0123456789ABCDEF0123456789abcdef")),
			Entry("has symbols", "0123456789$%^&*(0123456789abcdef", data.ErrorValueStringAsIDNotValid("0123456789$%^&*(0123456789abcdef")),
			Entry("has whitespace", "0123456789      0123456789abcdef", data.ErrorValueStringAsIDNotValid("0123456789      0123456789abcdef")),
		)
	})

	Context("Errors", func() {
		DescribeTable("have expected details when error",
			errorsTest.ExpectErrorDetails,
			Entry("is ErrorValueStringAsIDNotValid with empty string", data.ErrorValueStringAsIDNotValid(""), "value-not-valid", "value is not valid", `value "" is not valid as data id`),
			Entry("is ErrorValueStringAsIDNotValid with non-empty string", data.ErrorValueStringAsIDNotValid("0123456789abcdef0123456789abcdef"), "value-not-valid", "value is not valid", `value "0123456789abcdef0123456789abcdef" is not valid as data id`),
		)
	})
})
