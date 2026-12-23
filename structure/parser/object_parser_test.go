package parser_test

import (
	"math"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/tidepool-org/platform/errors"
	errorsTest "github.com/tidepool-org/platform/errors/test"
	logTest "github.com/tidepool-org/platform/log/test"
	"github.com/tidepool-org/platform/structure"
	structureBase "github.com/tidepool-org/platform/structure/base"
	structureParser "github.com/tidepool-org/platform/structure/parser"
	structureTest "github.com/tidepool-org/platform/structure/test"
)

var _ = Describe("Object", func() {
	var logger *logTest.Logger
	var base *structureBase.Base

	BeforeEach(func() {
		logger = logTest.NewLogger()
		base = structureBase.New(logger).WithSource(structure.NewPointerSource())
	})

	Context("NewObject", func() {
		It("returns successfully", func() {
			Expect(structureParser.NewObject(logTest.NewLogger(), nil)).ToNot(BeNil())
		})
	})

	Context("NewObjectParser", func() {
		It("returns successfully", func() {
			Expect(structureParser.NewObjectParser(base, nil)).ToNot(BeNil())
		})
	})

	Context("with new parser with nil object", func() {
		var parser *structureParser.Object

		BeforeEach(func() {
			parser = structureParser.NewObjectParser(base, nil)
			Expect(parser).ToNot(BeNil())
		})

		Context("Logger", func() {
			It("returns the logger", func() {
				Expect(parser.Logger()).To(BeIdenticalTo(logger))
			})
		})

		Context("Origin", func() {
			It("returns OriginExternal if default", func() {
				Expect(parser.Origin()).To(Equal(structure.OriginExternal))
			})

			It("returns set origin", func() {
				Expect(parser.WithOrigin(structure.OriginInternal).Origin()).To(Equal(structure.OriginInternal))
			})
		})

		Context("HasSource", func() {
			It("returns false if no source set", func() {
				Expect(parser.WithSource(nil).HasSource()).To(BeFalse())
			})

			It("returns true if source set", func() {
				Expect(parser.WithSource(structureTest.NewSource()).HasSource()).To(BeTrue())
			})
		})

		Context("Source", func() {
			It("returns set source", func() {
				src := structureTest.NewSource()
				Expect(parser.WithSource(src).Source()).To(Equal(src))
			})
		})

		Context("HasMeta", func() {
			It("returns false if no meta set", func() {
				Expect(parser.WithMeta(nil).HasMeta()).To(BeFalse())
			})

			It("returns true if meta set", func() {
				Expect(parser.WithMeta(errorsTest.NewMeta()).HasMeta()).To(BeTrue())
			})
		})

		Context("Meta", func() {
			It("returns default meta", func() {
				Expect(parser.Meta()).To(BeNil())
			})

			It("returns set meta", func() {
				meta := errorsTest.NewMeta()
				Expect(parser.WithMeta(meta).Meta()).To(Equal(meta))
			})
		})

		Context("HasError", func() {
			It("returns false if no errors reported", func() {
				Expect(parser.HasError()).To(BeFalse())
			})

			It("returns true if any errors reported", func() {
				base.ReportError(errorsTest.RandomError())
				Expect(parser.HasError()).To(BeTrue())
			})
		})

		Context("Error", func() {
			It("returns the error from the base", func() {
				err := errorsTest.RandomError()
				base.ReportError(err)
				Expect(parser.Error()).To(Equal(errors.Normalize(err)))
			})
		})

		Context("ReportError", func() {
			It("reports the error to the base", func() {
				err := errorsTest.RandomError()
				parser.ReportError(err)
				Expect(base.Error()).To(Equal(errors.Normalize(err)))
			})
		})

		Context("Exists", func() {
			It("returns false", func() {
				Expect(parser.Exists()).To(BeFalse())
			})
		})

		Context("Parse", func() {
			var objectParsable *structureTest.ObjectParsable

			BeforeEach(func() {
				objectParsable = structureTest.NewObjectParsable()
			})

			AfterEach(func() {
				objectParsable.Expectations()
			})

			It("invokes parse and returns current errors", func() {
				err := errorsTest.RandomError()
				base.ReportError(err)
				Expect(parser.Parse(objectParsable)).To(Equal(errors.Normalize(err)))
				Expect(objectParsable.ParseInputs).To(Equal([]structure.ObjectParser{parser}))
			})
		})

		Context("References", func() {
			It("returns nil references", func() {
				Expect(parser.References()).To(BeNil())
			})
		})

		Context("ReferenceExists", func() {
			It("returns false", func() {
				Expect(parser.ReferenceExists("0")).To(BeFalse())
			})
		})

		It("Bool returns nil", func() {
			Expect(parser.Bool("1")).To(BeNil())
		})

		It("Float64 returns nil", func() {
			Expect(parser.Float64("2")).To(BeNil())
		})

		It("Int returns nil", func() {
			Expect(parser.Int("3")).To(BeNil())
		})

		It("String returns nil", func() {
			Expect(parser.String("4")).To(BeNil())
		})

		It("StringArray returns nil", func() {
			Expect(parser.StringArray("5")).To(BeNil())
		})

		It("Time returns nil", func() {
			Expect(parser.Time("6", time.RFC3339Nano)).To(BeNil())
		})

		It("Object returns nil", func() {
			Expect(parser.Object("7")).To(BeNil())
		})

		It("Array returns nil", func() {
			Expect(parser.Array("8")).To(BeNil())
		})

		It("Interface returns nil", func() {
			Expect(parser.Interface("9")).To(BeNil())
		})

		It("IgnoreNotParsed only returns existing errors", func() {
			err := errorsTest.RandomError()
			base.ReportError(err)
			parser.IgnoreNotParsed()
			Expect(parser.Error()).To(Equal(errors.Normalize(err)))
		})

		It("ReportNotParsed only returns existing errors", func() {
			err := errorsTest.RandomError()
			base.ReportError(err)
			parser.ReportNotParsed()
			Expect(parser.Error()).To(Equal(errors.Normalize(err)))
		})

		Context("WithSource", func() {
			It("returns new parser", func() {
				src := structureTest.NewSource()
				result := parser.WithSource(src)
				Expect(result).ToNot(BeNil())
				Expect(result).ToNot(Equal(parser))
			})
		})

		Context("WithMeta", func() {
			It("returns new parser", func() {
				result := parser.WithMeta(errorsTest.NewMeta())
				Expect(result).ToNot(BeNil())
				Expect(result).ToNot(Equal(parser))
			})
		})

		Context("WithReferenceObjectParser", func() {
			It("with source returns new parser", func() {
				src := structureTest.NewSource()
				src.WithReferenceOutputs = []structure.Source{structureTest.NewSource()}
				reference := structureTest.NewReference()
				resultWithSource := parser.WithSource(src)
				resultWithReference := parser.WithReferenceObjectParser(reference)
				Expect(resultWithReference).ToNot(BeNil())
				Expect(resultWithReference).ToNot(Equal(resultWithSource))
				Expect(resultWithReference.Exists()).To(BeFalse())
			})
		})

		Context("WithReferenceArrayParser", func() {
			It("returns new parser", func() {
				reference := structureTest.NewReference()
				result := parser.WithReferenceArrayParser(reference)
				Expect(result).ToNot(BeNil())
				Expect(result).ToNot(Equal(parser))
				Expect(result.Exists()).To(BeFalse())
			})
		})
	})

	Context("with new parser with valid, empty object", func() {
		var parser *structureParser.Object

		BeforeEach(func() {
			parser = structureParser.NewObjectParser(base, &map[string]any{})
			Expect(parser).ToNot(BeNil())
		})

		Context("Error", func() {
			It("returns the error from the base", func() {
				err := errorsTest.RandomError()
				base.ReportError(err)
				Expect(parser.Error()).To(Equal(errors.Normalize(err)))
			})
		})

		Context("Exists", func() {
			It("returns true", func() {
				Expect(parser.Exists()).To(BeTrue())
			})
		})

		Context("Parse", func() {
			var objectParsable *structureTest.ObjectParsable

			BeforeEach(func() {
				objectParsable = structureTest.NewObjectParsable()
			})

			AfterEach(func() {
				objectParsable.Expectations()
			})

			It("invokes parse and returns current errors", func() {
				err := errorsTest.RandomError()
				base.ReportError(err)
				Expect(parser.Parse(objectParsable)).To(Equal(errors.Normalize(err)))
				Expect(objectParsable.ParseInputs).To(Equal([]structure.ObjectParser{parser}))
			})
		})

		Context("References", func() {
			It("returns empty references", func() {
				Expect(parser.References()).To(BeEmpty())
			})
		})
	})

	Context("References", func() {
		var parser *structureParser.Object

		BeforeEach(func() {
			parser = structureParser.NewObjectParser(base, &map[string]any{
				"zero": "exists",
				"one":  "exists",
			})
			Expect(parser).ToNot(BeNil())
		})

		It("returns the array of references", func() {
			Expect(parser.References()).To(ConsistOf("zero", "one"))
		})
	})

	Context("ReferenceExists", func() {
		var parser *structureParser.Object

		BeforeEach(func() {
			parser = structureParser.NewObjectParser(base, &map[string]any{
				"zero": "exists",
			})
			Expect(parser).ToNot(BeNil())
		})

		It("returns true if reference exists", func() {
			Expect(parser.ReferenceExists("zero")).To(BeTrue())
		})

		It("returns false if reference does not exist", func() {
			Expect(parser.ReferenceExists("one")).To(BeFalse())
		})
	})

	Context("Bool", func() {
		var parser *structureParser.Object

		BeforeEach(func() {
			parser = structureParser.NewObjectParser(base, &map[string]any{
				"zero": "not a boolean",
				"one":  true,
			})
			Expect(parser).ToNot(BeNil())
		})

		It("with key not found in the object returns nil", func() {
			Expect(parser.Bool("unknown")).To(BeNil())
			Expect(base.Error()).ToNot(HaveOccurred())
		})

		It("with key with different type returns nil and reports an ErrorTypeNotBool", func() {
			Expect(parser.Bool("zero")).To(BeNil())
			Expect(base.Error()).To(HaveOccurred())
			errorsTest.ExpectEqual(base.Error(), errorsTest.WithPointerSource(structureParser.ErrorTypeNotBool("not a boolean"), "/zero"))
		})

		It("with key with boolean type returns value", func() {
			value := parser.Bool("one")
			Expect(value).ToNot(BeNil())
			Expect(*value).To(BeTrue())
			Expect(base.Error()).ToNot(HaveOccurred())
		})
	})

	Context("Float64", func() {
		var parser *structureParser.Object

		BeforeEach(func() {
			parser = structureParser.NewObjectParser(base, &map[string]any{
				"zero":  false,
				"one":   3,
				"two":   4.0,
				"three": 5.67,
				"four":  int32(6),
				"five":  int64(7),
			})
			Expect(parser).ToNot(BeNil())
		})

		It("with key not found in the object returns nil", func() {
			Expect(parser.Float64("unknown")).To(BeNil())
			Expect(base.Error()).ToNot(HaveOccurred())
		})

		It("with key with different type returns nil and reports an ErrorCodeTypeNotFloat64", func() {
			Expect(parser.Float64("zero")).To(BeNil())
			Expect(base.Error()).To(HaveOccurred())
			errorsTest.ExpectEqual(base.Error(), errorsTest.WithPointerSource(structureParser.ErrorTypeNotFloat64(false), "/zero"))
		})

		It("with key with integer type returns value", func() {
			value := parser.Float64("one")
			Expect(value).ToNot(BeNil())
			Expect(*value).To(BeNumerically("==", 3.))
			Expect(base.Error()).ToNot(HaveOccurred())
		})

		It("with key with float type and whole number returns value", func() {
			value := parser.Float64("two")
			Expect(value).ToNot(BeNil())
			Expect(*value).To(BeNumerically("==", 4.0))
			Expect(base.Error()).ToNot(HaveOccurred())
		})

		It("with key with float type and not whole number returns value", func() {
			value := parser.Float64("three")
			Expect(value).ToNot(BeNil())
			Expect(*value).To(BeNumerically("==", 5.67))
			Expect(base.Error()).ToNot(HaveOccurred())
		})

		It("with key with int32 type returns value", func() {
			value := parser.Float64("four")
			Expect(value).ToNot(BeNil())
			Expect(*value).To(BeNumerically("==", 6.))
			Expect(base.Error()).ToNot(HaveOccurred())
		})

		It("with key with int64 type returns value", func() {
			value := parser.Float64("five")
			Expect(value).ToNot(BeNil())
			Expect(*value).To(BeNumerically("==", 7.))
			Expect(base.Error()).ToNot(HaveOccurred())
		})
	})

	Context("Int", func() {
		var parser *structureParser.Object

		BeforeEach(func() {
			parser = structureParser.NewObjectParser(base, &map[string]any{
				"zero":  false,
				"one":   3,
				"two":   4.0,
				"three": 5.67,
				"four":  int32(6),
				"five":  int64(7),
				"six":   0x1p63,
				"seven": -0x1p63,
			})
			Expect(parser).ToNot(BeNil())
		})

		It("with key not found in the object returns nil", func() {
			Expect(parser.Int("unknown")).To(BeNil())
			Expect(base.Error()).ToNot(HaveOccurred())
		})

		It("with key with different type returns nil and reports an ErrorCodeTypeNotInt", func() {
			Expect(parser.Int("zero")).To(BeNil())
			Expect(base.Error()).To(HaveOccurred())
			errorsTest.ExpectEqual(base.Error(), errorsTest.WithPointerSource(structureParser.ErrorTypeNotInt(false), "/zero"))
		})

		It("with key with integer type returns value", func() {
			value := parser.Int("one")
			Expect(value).ToNot(BeNil())
			Expect(*value).To(BeNumerically("==", 3))
			Expect(base.Error()).ToNot(HaveOccurred())
		})

		It("with key with float type and whole number returns value", func() {
			value := parser.Int("two")
			Expect(value).ToNot(BeNil())
			Expect(*value).To(BeNumerically("==", 4))
			Expect(base.Error()).ToNot(HaveOccurred())
		})

		It("with key with float type and not whole number returns nil and reports an ErrorCodeTypeNotInt", func() {
			Expect(parser.Int("three")).To(BeNil())
			Expect(base.Error()).To(HaveOccurred())
			errorsTest.ExpectEqual(base.Error(), errorsTest.WithPointerSource(structureParser.ErrorTypeNotInt(5.67), "/three"))
		})

		It("with key with int32 type returns value", func() {
			value := parser.Int("four")
			Expect(value).ToNot(BeNil())
			Expect(*value).To(BeNumerically("==", 6))
			Expect(base.Error()).ToNot(HaveOccurred())
		})

		It("with key with int64 type returns value", func() {
			value := parser.Int("five")
			Expect(value).ToNot(BeNil())
			Expect(*value).To(BeNumerically("==", 7))
			Expect(base.Error()).ToNot(HaveOccurred())
		})
		It("with key with float type at the exclusive upper bound returns nil and reports an ErrorCodeTypeNotInt", func() {
			Expect(parser.Int("six")).To(BeNil())
			Expect(base.Error()).To(HaveOccurred())
			errorsTest.ExpectEqual(base.Error(), errorsTest.WithPointerSource(structureParser.ErrorTypeNotInt(0x1p63), "/six"))
		})

		It("with key with float type at the inclusive lower bound returns value", func() {
			value := parser.Int("seven")
			Expect(value).ToNot(BeNil())
			Expect(*value).To(BeNumerically("==", math.MinInt64))
			Expect(base.Error()).ToNot(HaveOccurred())
		})
	})

	Context("Int64", func() {
		var parser *structureParser.Object

		BeforeEach(func() {
			parser = structureParser.NewObjectParser(base, &map[string]any{
				"zero":  false,
				"one":   3,
				"two":   4.0,
				"three": 5.67,
				"four":  int32(6),
				"five":  int64(7),
				"six":   0x1p63,
				"seven": -0x1p63,
			})
			Expect(parser).ToNot(BeNil())
		})

		It("with key not found in the object returns nil", func() {
			Expect(parser.Int64("unknown")).To(BeNil())
			Expect(base.Error()).ToNot(HaveOccurred())
		})

		It("with key with different type returns nil and reports an ErrorCodeTypeNotInt6464", func() {
			Expect(parser.Int64("zero")).To(BeNil())
			Expect(base.Error()).To(HaveOccurred())
			errorsTest.ExpectEqual(base.Error(), errorsTest.WithPointerSource(structureParser.ErrorTypeNotInt64(false), "/zero"))
		})

		It("with key with integer type returns value", func() {
			value := parser.Int64("one")
			Expect(value).ToNot(BeNil())
			Expect(*value).To(BeNumerically("==", 3))
			Expect(base.Error()).ToNot(HaveOccurred())
		})

		It("with key with float type and whole number returns value", func() {
			value := parser.Int64("two")
			Expect(value).ToNot(BeNil())
			Expect(*value).To(BeNumerically("==", 4))
			Expect(base.Error()).ToNot(HaveOccurred())
		})

		It("with key with float type and not whole number returns nil and reports an ErrorCodeTypeNotInt6464", func() {
			Expect(parser.Int64("three")).To(BeNil())
			Expect(base.Error()).To(HaveOccurred())
			errorsTest.ExpectEqual(base.Error(), errorsTest.WithPointerSource(structureParser.ErrorTypeNotInt64(5.67), "/three"))
		})

		It("with key with int32 type returns value", func() {
			value := parser.Int64("four")
			Expect(value).ToNot(BeNil())
			Expect(*value).To(BeNumerically("==", 6))
			Expect(base.Error()).ToNot(HaveOccurred())
		})

		It("with key with int64 type returns value", func() {
			value := parser.Int64("five")
			Expect(value).ToNot(BeNil())
			Expect(*value).To(BeNumerically("==", 7))
			Expect(base.Error()).ToNot(HaveOccurred())
		})
		It("with key with float type at the exclusive upper bound returns nil and reports an ErrorCodeTypeNotInt64", func() {
			Expect(parser.Int64("six")).To(BeNil())
			Expect(base.Error()).To(HaveOccurred())
			errorsTest.ExpectEqual(base.Error(), errorsTest.WithPointerSource(structureParser.ErrorTypeNotInt64(0x1p63), "/six"))
		})

		It("with key with float type at the inclusive lower bound returns value", func() {
			value := parser.Int64("seven")
			Expect(value).ToNot(BeNil())
			Expect(*value).To(BeNumerically("==", math.MinInt64))
			Expect(base.Error()).ToNot(HaveOccurred())
		})
	})

	Context("String", func() {
		var parser *structureParser.Object

		BeforeEach(func() {
			parser = structureParser.NewObjectParser(base, &map[string]any{
				"zero": false,
				"one":  "this is a string",
			})
			Expect(parser).ToNot(BeNil())
		})

		It("with key not found in the object returns nil", func() {
			Expect(parser.String("unknown")).To(BeNil())
			Expect(base.Error()).ToNot(HaveOccurred())
		})

		It("with key with different type returns nil and reports an ErrorCodeTypeNotString", func() {
			Expect(parser.String("zero")).To(BeNil())
			Expect(base.Error()).To(HaveOccurred())
			errorsTest.ExpectEqual(base.Error(), errorsTest.WithPointerSource(structureParser.ErrorTypeNotString(false), "/zero"))
		})

		It("with key with string type returns value", func() {
			value := parser.String("one")
			Expect(value).ToNot(BeNil())
			Expect(*value).To(Equal("this is a string"))
			Expect(base.Error()).ToNot(HaveOccurred())
		})
	})

	Context("StringArray", func() {
		var parser *structureParser.Object

		BeforeEach(func() {
			parser = structureParser.NewObjectParser(base, &map[string]any{
				"zero": false,
				"one": []string{
					"one",
					"two",
				},
				"two": []any{
					"three",
					"four",
				},
				"three": []any{
					"five",
					6,
				},
			})
			Expect(parser).ToNot(BeNil())
		})

		It("with key not found in the object returns nil", func() {
			Expect(parser.StringArray("unknown")).To(BeNil())
			Expect(base.Error()).ToNot(HaveOccurred())
		})

		It("with key with different type returns nil and reports an ErrorCodeTypeNotArray", func() {
			Expect(parser.StringArray("zero")).To(BeNil())
			Expect(base.Error()).To(HaveOccurred())
			errorsTest.ExpectEqual(base.Error(), errorsTest.WithPointerSource(structureParser.ErrorTypeNotArray(false), "/zero"))
		})

		It("with key with string array type returns value", func() {
			value := parser.StringArray("one")
			Expect(value).ToNot(BeNil())
			Expect(*value).To(Equal([]string{"one", "two"}))
			Expect(base.Error()).ToNot(HaveOccurred())
		})

		It("with key with interface array and contains all string type returns value", func() {
			value := parser.StringArray("two")
			Expect(value).ToNot(BeNil())
			Expect(*value).To(Equal([]string{"three", "four"}))
			Expect(base.Error()).ToNot(HaveOccurred())
		})

		It("with key with interface array and does not contains all string type returns partial value and ErrorCodeTypeNotString", func() {
			value := parser.StringArray("three")
			Expect(value).ToNot(BeNil())
			Expect(*value).To(Equal([]string{"five", ""}))
			Expect(base.Error()).To(HaveOccurred())
			errorsTest.ExpectEqual(base.Error(), errorsTest.WithPointerSource(structureParser.ErrorTypeNotString(6), "/three/1"))
		})
	})

	Context("Time", func() {
		var now time.Time
		var parser *structureParser.Object

		BeforeEach(func() {
			now = time.Now()
			parser = structureParser.NewObjectParser(base, &map[string]any{
				"zero":  false,
				"one":   "abc",
				"two":   now.Format(time.RFC3339Nano),
				"three": now,
				"four":  &now,
				"five":  &timeProvider{tm: now},
			})
			Expect(parser).ToNot(BeNil())
		})

		It("with key not found in the object returns nil", func() {
			Expect(parser.Time("unknown", time.RFC3339Nano)).To(BeNil())
			Expect(base.Error()).ToNot(HaveOccurred())
		})

		It("with key with different type returns nil and reports an ErrorCodeTypeNotTime", func() {
			Expect(parser.Time("zero", time.RFC3339Nano)).To(BeNil())
			Expect(base.Error()).To(HaveOccurred())
			errorsTest.ExpectEqual(base.Error(), errorsTest.WithPointerSource(structureParser.ErrorTypeNotTime(false), "/zero"))
		})

		It("with key with different type returns nil and reports an ErrorCodeTimeNotParsable", func() {
			Expect(parser.Time("one", time.RFC3339Nano)).To(BeNil())
			Expect(base.Error()).To(HaveOccurred())
			errorsTest.ExpectEqual(base.Error(), errorsTest.WithPointerSource(structureParser.ErrorValueTimeNotParsable("abc", time.RFC3339Nano), "/one"))
		})

		It("with key with string type returns value", func() {
			value := parser.Time("two", time.RFC3339Nano)
			Expect(value).ToNot(BeNil())
			Expect(*value).To(BeTemporally("==", now))
			Expect(base.Error()).ToNot(HaveOccurred())
		})

		It("with key with time type returns value", func() {
			value := parser.Time("three", time.RFC3339Nano)
			Expect(value).ToNot(BeNil())
			Expect(*value).To(BeTemporally("==", now))
			Expect(base.Error()).ToNot(HaveOccurred())
		})

		It("with key with time pointer type returns value", func() {
			value := parser.Time("four", time.RFC3339Nano)
			Expect(value).ToNot(BeNil())
			Expect(*value).To(BeTemporally("==", now))
			Expect(base.Error()).ToNot(HaveOccurred())
		})

		It("with key with time Time() time.Time interface returns value", func() {
			value := parser.Time("five", time.RFC3339Nano)
			Expect(value).ToNot(BeNil())
			Expect(*value).To(BeTemporally("==", now))
			Expect(base.Error()).ToNot(HaveOccurred())
		})
	})

	Context("Object", func() {
		var parser *structureParser.Object

		BeforeEach(func() {
			parser = structureParser.NewObjectParser(base, &map[string]any{
				"zero": false,
				"one": map[string]any{
					"1": "2",
				},
			})
			Expect(parser).ToNot(BeNil())
		})

		It("with key not found in the object returns nil", func() {
			Expect(parser.Object("unknown")).To(BeNil())
			Expect(base.Error()).ToNot(HaveOccurred())
		})

		It("with key with different type returns nil and reports an ErrorCodeTypeNotObject", func() {
			Expect(parser.Object("zero")).To(BeNil())
			Expect(base.Error()).To(HaveOccurred())
			errorsTest.ExpectEqual(base.Error(), errorsTest.WithPointerSource(structureParser.ErrorTypeNotObject(false), "/zero"))
		})

		It("with key with object type returns value", func() {
			value := parser.Object("one")
			Expect(value).ToNot(BeNil())
			Expect(*value).To(Equal(map[string]any{"1": "2"}))
			Expect(base.Error()).ToNot(HaveOccurred())
		})
	})

	Context("Array", func() {
		var parser *structureParser.Object

		BeforeEach(func() {
			parser = structureParser.NewObjectParser(base, &map[string]any{
				"zero": false,
				"one": []any{
					"1",
					false,
				},
			})
			Expect(parser).ToNot(BeNil())
		})

		It("with key not found in the object returns nil", func() {
			Expect(parser.Array("unknown")).To(BeNil())
			Expect(base.Error()).ToNot(HaveOccurred())
		})

		It("with key with different type returns nil and reports an ErrorCodeTypeNotArray", func() {
			Expect(parser.Array("zero")).To(BeNil())
			Expect(base.Error()).To(HaveOccurred())
			errorsTest.ExpectEqual(base.Error(), errorsTest.WithPointerSource(structureParser.ErrorTypeNotArray(false), "/zero"))
		})

		It("with key with array type returns value", func() {
			value := parser.Array("one")
			Expect(value).ToNot(BeNil())
			Expect(*value).To(Equal([]any{"1", false}))
			Expect(base.Error()).ToNot(HaveOccurred())
		})
	})

	Context("Interface", func() {
		var parser *structureParser.Object

		BeforeEach(func() {
			parser = structureParser.NewObjectParser(base, &map[string]any{
				"zero": false,
				"one": map[string]any{
					"1": "2",
				},
				"two": []any{
					"1",
					false,
				},
			})
			Expect(parser).ToNot(BeNil())
		})

		It("with key not found in the object returns nil", func() {
			Expect(parser.Interface("unknown")).To(BeNil())
			Expect(base.Error()).ToNot(HaveOccurred())
		})

		It("with key with primitive type returns value", func() {
			value := parser.Interface("zero")
			Expect(value).ToNot(BeNil())
			Expect(*value).To(BeFalse())
			Expect(base.Error()).ToNot(HaveOccurred())
		})

		It("with key with object type returns value", func() {
			value := parser.Interface("one")
			Expect(value).ToNot(BeNil())
			Expect(*value).To(Equal(map[string]any{"1": "2"}))
			Expect(base.Error()).ToNot(HaveOccurred())
		})

		It("with key with array type returns value", func() {
			value := parser.Interface("two")
			Expect(value).ToNot(BeNil())
			Expect(*value).To(Equal([]any{"1", false}))
			Expect(base.Error()).ToNot(HaveOccurred())
		})
	})

	Context("NotParsed", func() {
		var parser *structureParser.Object

		BeforeEach(func() {
			parser = structureParser.NewObjectParser(base, &map[string]any{
				"zero": 1,
				"one":  "two",
				"two":  3,
			})
			Expect(parser).ToNot(BeNil())
		})

		It("returns the unparsed references", func() {
			parser.String("one")
			Expect(parser.NotParsed()).To(Equal(map[string]any{
				"zero": 1,
				"two":  3,
			}))
		})
	})

	Context("IgnoreNotParsed", func() {
		var parser *structureParser.Object

		BeforeEach(func() {
			parser = structureParser.NewObjectParser(base, &map[string]any{
				"zero": 1,
				"one":  "two",
				"two":  3,
			})
			Expect(parser).ToNot(BeNil())
		})

		It("without anything parsed marks every reference parsed", func() {
			parser.IgnoreNotParsed()
			Expect(parser.NotParsed()).To(BeNil())
			parser.ReportNotParsed()
			Expect(base.Error()).ToNot(HaveOccurred())
		})

		It("with some items parsed marks the remaining references parsed", func() {
			parser.String("one")
			parser.IgnoreNotParsed()
			Expect(parser.NotParsed()).To(BeNil())
			parser.ReportNotParsed()
			Expect(base.Error()).ToNot(HaveOccurred())
		})

		It("applies to a parser derived with WithSource, which shares the parsed references", func() {
			derived := parser.WithSource(structureTest.NewSource())
			parser.IgnoreNotParsed()
			Expect(derived.NotParsed()).To(BeNil())
			derived.ReportNotParsed()
			Expect(base.Error()).ToNot(HaveOccurred())
		})
	})

	Context("ReportNotParsed", func() {
		var parser *structureParser.Object

		BeforeEach(func() {
			parser = structureParser.NewObjectParser(base, &map[string]any{
				"zero": 1,
				"one":  "two",
				"two":  3,
			})
			Expect(parser).ToNot(BeNil())
		})

		It("without anything parsed reports all unparsed as errors", func() {
			parser.ReportNotParsed()
			Expect(base.Error()).To(HaveOccurred())
			errorsTest.ExpectEqual(base.Error(), errors.Append(
				errorsTest.WithPointerSource(structureParser.ErrorNotParsed(), "/one"),
				errorsTest.WithPointerSource(structureParser.ErrorNotParsed(), "/two"),
				errorsTest.WithPointerSource(structureParser.ErrorNotParsed(), "/zero"),
			))
		})

		It("with some items parsed reports all unparsed as errors", func() {
			parser.String("one")
			parser.ReportNotParsed()
			Expect(base.Error()).To(HaveOccurred())
			errorsTest.ExpectEqual(base.Error(), errors.Append(
				errorsTest.WithPointerSource(structureParser.ErrorNotParsed(), "/two"),
				errorsTest.WithPointerSource(structureParser.ErrorNotParsed(), "/zero"),
			))
		})

		It("with all items parsed has no errors", func() {
			parser.Int("zero")
			parser.String("one")
			parser.Int("two")
			parser.ReportNotParsed()
			Expect(base.Error()).ToNot(HaveOccurred())
		})
	})

	Context("WithOrigin", func() {
		var parser *structureParser.Object

		BeforeEach(func() {
			parser = structureParser.NewObjectParser(base, nil)
			Expect(parser).ToNot(BeNil())
		})

		It("returns a new parser with origin", func() {
			result := parser.WithOrigin(structure.OriginInternal)
			Expect(result).ToNot(BeNil())
			Expect(result).ToNot(BeIdenticalTo(parser))
			Expect(result.Error()).ToNot(HaveOccurred())
			Expect(result.Origin()).To(Equal(structure.OriginInternal))
			Expect(parser.Origin()).To(Equal(structure.OriginExternal))
		})
	})

	Context("WithSource", func() {
		var parser *structureParser.Object

		BeforeEach(func() {
			parser = structureParser.NewObjectParser(base, nil)
			Expect(parser).ToNot(BeNil())
		})

		It("returns new parser", func() {
			src := structureTest.NewSource()
			result := parser.WithSource(src)
			Expect(result).ToNot(BeNil())
			Expect(result).ToNot(Equal(parser))
		})
	})

	Context("WithMeta", func() {
		var parser *structureParser.Object

		BeforeEach(func() {
			parser = structureParser.NewObjectParser(base, nil)
			Expect(parser).ToNot(BeNil())
		})

		It("returns new parser", func() {
			result := parser.WithMeta(errorsTest.NewMeta())
			Expect(result).ToNot(BeNil())
			Expect(result).ToNot(Equal(parser))
		})
	})

	Context("WithReferenceObjectParser", func() {
		var parser *structureParser.Object

		BeforeEach(func() {
			parser = structureParser.NewObjectParser(base, &map[string]any{
				"zero": false,
				"one": map[string]any{
					"1": "2",
				},
			})
			Expect(parser).ToNot(BeNil())
		})

		It("with key not found in the object returns nil", func() {
			objectParser := parser.WithReferenceObjectParser("unknown")
			Expect(objectParser).ToNot(BeNil())
			Expect(objectParser.Exists()).To(BeFalse())
			Expect(base.Error()).ToNot(HaveOccurred())
		})

		It("with key with different type returns nil and reports an ErrorCodeTypeNotObject", func() {
			objectParser := parser.WithReferenceObjectParser("zero")
			Expect(objectParser).ToNot(BeNil())
			Expect(objectParser.Exists()).To(BeFalse())
			Expect(base.Error()).To(HaveOccurred())
			errorsTest.ExpectEqual(base.Error(), errorsTest.WithPointerSource(structureParser.ErrorTypeNotObject(false), "/zero"))
		})

		It("with key with object type returns value", func() {
			objectParser := parser.WithReferenceObjectParser("one")
			Expect(objectParser).ToNot(BeNil())
			Expect(objectParser.Exists()).To(BeTrue())
			Expect(objectParser.References()).To(Equal([]string{"1"}))
			Expect(base.Error()).ToNot(HaveOccurred())
		})
	})

	Context("WithReferenceArrayParser", func() {
		var parser *structureParser.Object

		BeforeEach(func() {
			parser = structureParser.NewObjectParser(base, &map[string]any{
				"zero": false,
				"one": []any{
					"1",
					false,
				},
			})
			Expect(parser).ToNot(BeNil())
		})

		It("with key not found in the object returns nil", func() {
			arrayParser := parser.WithReferenceArrayParser("unknown")
			Expect(arrayParser).ToNot(BeNil())
			Expect(arrayParser.Exists()).To(BeFalse())
			Expect(base.Error()).ToNot(HaveOccurred())
		})

		It("with key with different type returns nil and reports an ErrorCodeTypeNotArray", func() {
			arrayParser := parser.WithReferenceArrayParser("zero")
			Expect(arrayParser).ToNot(BeNil())
			Expect(arrayParser.Exists()).To(BeFalse())
			Expect(base.Error()).To(HaveOccurred())
			errorsTest.ExpectEqual(base.Error(), errorsTest.WithPointerSource(structureParser.ErrorTypeNotArray(false), "/zero"))
		})

		It("with key with object type returns value", func() {
			arrayParser := parser.WithReferenceArrayParser("one")
			Expect(arrayParser).ToNot(BeNil())
			Expect(arrayParser.Exists()).To(BeTrue())
			Expect(arrayParser.References()).To(Equal([]int{0, 1}))
			Expect(base.Error()).ToNot(HaveOccurred())
		})
	})

	Context("WithReferenceErrorReporter", func() {
		var parser *structureParser.Object

		BeforeEach(func() {
			parser = structureParser.NewObjectParser(base, nil)
			Expect(parser).ToNot(BeNil())
		})

		It("with reference returns not nil", func() {
			Expect(parser.WithReferenceErrorReporter("reference")).ToNot(BeNil())
		})
	})
})

type timeProvider struct {
	tm time.Time
}

func (t timeProvider) Time() time.Time {
	return t.tm
}
