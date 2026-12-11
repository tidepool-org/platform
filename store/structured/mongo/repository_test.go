package mongo_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/tidepool-org/platform/sort"

	"go.mongodb.org/mongo-driver/bson"

	storeStructuredMongo "github.com/tidepool-org/platform/store/structured/mongo"
)

var _ = Describe("Repository", func() {
	Context("SortDocument", func() {
		keys := map[string][]string{
			"time":     {"time"},
			"sequence": {"metadata.group", "metadata.number"},
		}

		It("returns the keys of each field in turn, ascending as 1 and descending as -1", func() {
			sorts := &sort.Sorts{sort.NewSort("sequence", sort.DirectionDescending), sort.NewSort("time", sort.DirectionAscending)}
			Expect(storeStructuredMongo.SortDocument(sorts, keys)).To(Equal(bson.D{
				{Key: "metadata.group", Value: -1},
				{Key: "metadata.number", Value: -1},
				{Key: "time", Value: 1},
			}))
		})

		It("returns an error for a field without keys", func() {
			document, err := storeStructuredMongo.SortDocument(&sort.Sorts{sort.NewSort("unknown", sort.DirectionAscending)}, keys)
			Expect(err).To(MatchError(`sort field "unknown" is not supported`))
			Expect(document).To(BeNil())
		})
	})
})
