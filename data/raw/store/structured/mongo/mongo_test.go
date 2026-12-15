package mongo_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"slices"
	"time"

	"github.com/tidepool-org/platform/sort"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/gstruct"

	"go.mongodb.org/mongo-driver/bson"
	bsonPrimitive "go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"

	compressTest "github.com/tidepool-org/platform/compress/test"
	"github.com/tidepool-org/platform/crypto"
	dataRaw "github.com/tidepool-org/platform/data/raw"
	dataRawStoreStructuredMongo "github.com/tidepool-org/platform/data/raw/store/structured/mongo"
	dataRawStoreStructuredMongoTest "github.com/tidepool-org/platform/data/raw/store/structured/mongo/test"
	dataRawTest "github.com/tidepool-org/platform/data/raw/test"
	dataTest "github.com/tidepool-org/platform/data/test"
	"github.com/tidepool-org/platform/errors"
	errorsTest "github.com/tidepool-org/platform/errors/test"
	"github.com/tidepool-org/platform/log"
	logTest "github.com/tidepool-org/platform/log/test"
	"github.com/tidepool-org/platform/page"
	pageTest "github.com/tidepool-org/platform/page/test"
	"github.com/tidepool-org/platform/pointer"
	storeStructured "github.com/tidepool-org/platform/store/structured"
	storeStructuredMongo "github.com/tidepool-org/platform/store/structured/mongo"
	storeStructuredMongoTest "github.com/tidepool-org/platform/store/structured/mongo/test"
	storeStructuredTest "github.com/tidepool-org/platform/store/structured/test"
	"github.com/tidepool-org/platform/test"
	userTest "github.com/tidepool-org/platform/user/test"
)

var _ = Describe("Mongo", func() {
	Context("Store", func() {
		var config *storeStructuredMongo.Config
		var logger *logTest.Logger
		var store *dataRawStoreStructuredMongo.Store

		BeforeEach(func() {
			config = storeStructuredMongoTest.NewConfig()
			logger = logTest.NewLogger()
		})

		AfterEach(func() {
			if store != nil {
				Expect(store.Terminate(context.Background())).To(Succeed())
			}
		})

		Context("NewStore", func() {
			It("returns an error when unsuccessful", func() {
				var err error
				store, err = dataRawStoreStructuredMongo.NewStore(nil)
				errorsTest.ExpectEqual(err, errors.New("database config is empty"))
				Expect(store).To(BeNil())
			})

			It("returns a new store when successful", func() {
				var err error
				store, err = dataRawStoreStructuredMongo.NewStore(config)
				Expect(err).ToNot(HaveOccurred())
				Expect(store).ToNot(BeNil())
			})
		})

		Context("with a new store", func() {
			var mongoCollection *mongo.Collection

			BeforeEach(func() {
				var err error
				store, err = dataRawStoreStructuredMongo.NewStore(config)
				Expect(err).ToNot(HaveOccurred())
				Expect(store).ToNot(BeNil())
				mongoCollection = store.GetCollection("raw")
			})

			Context("EnsureIndexes", func() {
				It("returns successfully and creates the expected index", func() {
					Expect(store.EnsureIndexes()).To(Succeed())
					cursor, err := mongoCollection.Indexes().List(context.Background())
					Expect(err).ToNot(HaveOccurred())
					Expect(cursor).ToNot(BeNil())
					var indexes []storeStructuredMongoTest.MongoIndex
					Expect(cursor.All(context.Background(), &indexes)).To(Succeed())
					Expect(indexes).To(ConsistOf(
						MatchFields(IgnoreExtras, Fields{
							"Key": Equal(storeStructuredMongoTest.MakeKeySlice("_id")),
						}),
						MatchFields(IgnoreExtras, Fields{
							"Key":  Equal(storeStructuredMongoTest.MakeKeySlice("userId", "dataSetId", "createdTime")),
							"Name": Equal("UserIdDataSetIdCreatedTime"),
						}),
						MatchFields(IgnoreExtras, Fields{
							"Key":  Equal(storeStructuredMongoTest.MakeKeySlice("userId", "dataSetId", "processedTime", "mediaType", "metadata.minimumSequenceGroup", "metadata.minimumSequenceNumber", "createdTime")),
							"Name": Equal("UserIdDataSetIdProcessedTimeMediaTypeMinimumSequenceCreatedTime"),
						}),
						MatchFields(IgnoreExtras, Fields{
							"Key":  Equal(storeStructuredMongoTest.MakeKeySlice("userId", "dataSetId", "metadata.minimumSequenceGroup", "metadata.minimumSequenceNumber")),
							"Name": Equal("UserIdDataSetIdProcessedMinimumSequence"),
							"PartialFilterExpression": Equal(bson.D{
								{Key: "processedTime", Value: bson.D{{Key: "$exists", Value: true}}},
								{Key: "metadata.minimumSequenceGroup", Value: bson.D{{Key: "$exists", Value: true}}},
							}),
						}),
						MatchFields(IgnoreExtras, Fields{
							"Key":  Equal(storeStructuredMongoTest.MakeKeySlice("userId", "dataSetId", "metadata.processedOrdinal")),
							"Name": Equal("UserIdDataSetIdProcessedOrdinal"),
							"PartialFilterExpression": Equal(bson.D{
								{Key: "metadata.processedOrdinal", Value: bson.D{{Key: "$exists", Value: true}}},
							}),
						}),
						MatchFields(IgnoreExtras, Fields{
							"Key":  Equal(storeStructuredMongoTest.MakeKeySlice("userId", "dataSetId", "metadata.incompleteBoluses.bolusId", "metadata.minimumSequenceGroup", "metadata.minimumSequenceNumber")),
							"Name": Equal("UserIdDataSetIdProcessedIncompleteBolusIdMinimumSequence"),
							"PartialFilterExpression": Equal(bson.D{
								{Key: "processedTime", Value: bson.D{{Key: "$exists", Value: true}}},
								{Key: "metadata.incompleteBoluses.bolusId", Value: bson.D{{Key: "$exists", Value: true}}},
							}),
						}),
					))
				})
			})

			Context("with store, ctx, and user", func() {
				var ctx context.Context
				var userID string

				BeforeEach(func() {
					Expect(store.EnsureIndexes()).To(Succeed())
					ctx = log.NewContextWithLogger(context.Background(), logger)
					userID = userTest.RandomUserID()
				})

				Context("List", func() {
					It("returns an error when the context is missing", func() {
						result, err := store.List(context.Context(nil), userID, nil, nil, nil)
						errorsTest.ExpectEqual(err, errors.New("context is missing"))
						Expect(result).To(BeNil())
					})

					It("returns an error when the user id is missing", func() {
						result, err := store.List(ctx, "", nil, nil, nil)
						errorsTest.ExpectEqual(err, errors.New("user id is missing"))
						Expect(result).To(BeNil())
					})

					It("returns an error when the user id is invalid", func() {
						result, err := store.List(ctx, "invalid", nil, nil, nil)
						errorsTest.ExpectEqual(err, errors.New("user id is invalid"))
						Expect(result).To(BeNil())
					})

					It("returns an error when the filter is invalid", func() {
						filter := dataRawTest.RandomFilter(test.RandomOptionals())
						filter.DataSetID = pointer.From("")
						result, err := store.List(ctx, userID, filter, nil, nil)
						errorsTest.ExpectEqual(err, errors.New("filter is invalid"))
						Expect(result).To(BeNil())
					})

					It("returns an error when the pagination is invalid", func() {
						pagination := pageTest.RandomPagination()
						pagination.Page = -1
						result, err := store.List(ctx, userID, nil, nil, pagination)
						errorsTest.ExpectEqual(err, errors.New("pagination is invalid"))
						Expect(result).To(BeNil())
					})

					It("returns an error when a document is invalid", func() {
						_, err := mongoCollection.InsertMany(context.Background(), bson.A{bson.M{"userId": userID, "revision": "invalid"}})
						Expect(err).ToNot(HaveOccurred())
						result, err := store.List(ctx, userID, nil, nil, nil)
						errorsTest.ExpectEqual(err, errors.New("unable to list raw"))
						Expect(result).To(BeNil())
					})

					Context("with data", func() {
						var now time.Time
						var otherUserID string
						var dataSetID string
						var userDocs dataRawStoreStructuredMongo.Documents
						var allDocs dataRawStoreStructuredMongo.Documents
						var sortedUserDocs dataRawStoreStructuredMongo.Documents

						BeforeEach(func() {
							now = time.Now().UTC()

							past := now.Add(-2 * time.Hour)
							future := now.Add(2 * time.Hour)

							otherUserID = userTest.RandomUserID()
							dataSetID = dataTest.RandomDataSetID()
							otherDataSetID := dataTest.RandomDataSetID()

							// document0: target user, target dataSetID, no processedTime, archivableTime in future, no archivedTime
							document0 := dataRawStoreStructuredMongoTest.RandomDocumentWithUserIDAndDataSetID(userID, dataSetID, test.RandomOptionals())
							document0.CreatedTime = test.RandomTimeBefore(past)
							document0.ProcessedTime = nil
							document0.ArchivableTime = &future
							document0.ArchivedTime = nil

							// document1: target user, target dataSetID, processedTime set, archivableTime in past, no archivedTime
							document1 := dataRawStoreStructuredMongoTest.RandomDocumentWithUserIDAndDataSetID(userID, dataSetID, test.RandomOptionals())
							document1.CreatedTime = test.RandomTimeBefore(document0.CreatedTime.Add(-24 * time.Hour))
							document1.ProcessedTime = &past
							document1.ArchivableTime = &past
							document1.ArchivedTime = nil

							// document2: target user, different dataSetID, processedTime set, no archivableTime, archivedTime set
							document2 := dataRawStoreStructuredMongoTest.RandomDocumentWithUserIDAndDataSetID(userID, otherDataSetID, test.RandomOptionals())
							document2.CreatedTime = test.RandomTimeBefore(document1.CreatedTime.Add(-24 * time.Hour))
							document2.ProcessedTime = &past
							document2.ArchivableTime = nil
							document2.ArchivedTime = &past

							// document3: target user, target dataSetID, no processedTime, no archivableTime, no archivedTime
							document3 := dataRawStoreStructuredMongoTest.RandomDocumentWithUserIDAndDataSetID(userID, dataSetID, test.RandomOptionals())
							document3.CreatedTime = test.RandomTimeBefore(document2.CreatedTime.Add(-24 * time.Hour))
							document3.ProcessedTime = nil
							document3.ArchivableTime = nil
							document3.ArchivedTime = nil

							// document4, document5: different user
							document4 := dataRawStoreStructuredMongoTest.RandomDocumentWithUserIDAndDataSetID(otherUserID, dataSetID, test.RandomOptionals())
							document5 := dataRawStoreStructuredMongoTest.RandomDocumentWithUserIDAndDataSetID(otherUserID, dataTest.RandomDataSetID(), test.RandomOptionals())

							userDocs = []*dataRawStoreStructuredMongo.Document{document0, document1, document2, document3}
							allDocs = append(userDocs, document4, document5)

							sortedUserDocs = slices.Clone(userDocs)
							slices.SortFunc(sortedUserDocs, func(a, b *dataRawStoreStructuredMongo.Document) int { return a.CreatedTime.Compare(b.CreatedTime) })

							_, err := mongoCollection.InsertMany(context.Background(), test.AsAnyArray(allDocs))
							Expect(err).ToNot(HaveOccurred())
						})

						It("returns empty when the user id is unknown", func() {
							result, err := store.List(ctx, userTest.RandomUserID(), nil, nil, nil)
							Expect(err).ToNot(HaveOccurred())
							Expect(result).To(BeNil())
						})

						It("returns all user records when filter is nil", func() {
							result, err := store.List(ctx, userID, nil, nil, nil)
							Expect(err).ToNot(HaveOccurred())
							Expect(result).To(HaveLen(4))
						})

						It("returns all user records when filter is empty", func() {
							result, err := store.List(ctx, userID, &dataRaw.Filter{}, nil, nil)
							Expect(err).ToNot(HaveOccurred())
							Expect(result).To(HaveLen(4))
						})

						It("returns only records matching the created date", func() {
							createdDate := userDocs[0].CreatedTime.Format(dataRawStoreStructuredMongo.IDDateFormat)
							filter := &dataRaw.Filter{CreatedDate: pointer.From(createdDate)}
							result, err := store.List(ctx, userID, filter, nil, nil)
							Expect(err).ToNot(HaveOccurred())
							Expect(result).To(HaveLen(1))
							for _, r := range result {
								Expect(r.CreatedTime.Format(dataRawStoreStructuredMongo.IDDateFormat)).To(Equal(createdDate))
							}
						})

						It("returns only records created at or after the created time start", func() {
							createdTimeStart := sortedUserDocs[1].CreatedTime
							filter := &dataRaw.Filter{CreatedTimeStart: pointer.From(createdTimeStart)}
							result, err := store.List(ctx, userID, filter, nil, nil)
							Expect(err).ToNot(HaveOccurred())
							Expect(result).To(HaveLen(3))
							for _, r := range result {
								Expect(r.CreatedTime.Before(createdTimeStart)).To(BeFalse())
							}
						})

						It("returns only records matching the created date at or after the created time start", func() {
							createdDate := sortedUserDocs[0].CreatedTime.Format(dataRawStoreStructuredMongo.IDDateFormat)
							filter := &dataRaw.Filter{
								CreatedDate:      pointer.From(createdDate),
								CreatedTimeStart: pointer.From(sortedUserDocs[0].CreatedTime.Add(time.Millisecond)),
							}
							result, err := store.List(ctx, userID, filter, nil, nil)
							Expect(err).ToNot(HaveOccurred())
							Expect(result).To(BeEmpty())
						})

						It("returns only records matching the created date when the created time start is earlier", func() {
							createdDate := sortedUserDocs[1].CreatedTime.Format(dataRawStoreStructuredMongo.IDDateFormat)
							filter := &dataRaw.Filter{
								CreatedDate:      pointer.From(createdDate),
								CreatedTimeStart: pointer.From(sortedUserDocs[0].CreatedTime),
							}
							result, err := store.List(ctx, userID, filter, nil, nil)
							Expect(err).ToNot(HaveOccurred())
							Expect(result).To(HaveLen(1))
							Expect(result[0].CreatedTime.Format(dataRawStoreStructuredMongo.IDDateFormat)).To(Equal(createdDate))
						})

						It("returns only records matching the dataSetID filter", func() {
							filter := &dataRaw.Filter{DataSetID: pointer.From(dataSetID)}
							result, err := store.List(ctx, userID, filter, nil, nil)
							Expect(err).ToNot(HaveOccurred())
							Expect(result).To(HaveLen(3))
							for _, r := range result {
								Expect(r.DataSetID).To(Equal(dataSetID))
							}
						})

						It("returns only records of the media types", func() {
							mediaTypes := []string{sortedUserDocs[0].MediaType, sortedUserDocs[2].MediaType}
							filter := &dataRaw.Filter{MediaTypes: pointer.From(mediaTypes)}
							result, err := store.List(ctx, userID, filter, nil, nil)
							Expect(err).ToNot(HaveOccurred())
							Expect(result).ToNot(BeEmpty())
							for _, r := range result {
								Expect(mediaTypes).To(ContainElement(r.MediaType))
							}
						})

						It("returns only processed records when processed is true", func() {
							filter := &dataRaw.Filter{Processed: pointer.From(true)}
							result, err := store.List(ctx, userID, filter, nil, nil)
							Expect(err).ToNot(HaveOccurred())
							Expect(result).To(HaveLen(2))
							for _, r := range result {
								Expect(r.ProcessedTime).ToNot(BeNil())
							}
						})

						It("returns only unprocessed records when processed is false", func() {
							filter := &dataRaw.Filter{Processed: pointer.From(false)}
							result, err := store.List(ctx, userID, filter, nil, nil)
							Expect(err).ToNot(HaveOccurred())
							Expect(result).To(HaveLen(2))
							for _, r := range result {
								Expect(r.ProcessedTime).To(BeNil())
							}
						})

						It("returns only archivable records when archivable is true", func() {
							filter := &dataRaw.Filter{Archivable: pointer.From(true)}
							result, err := store.List(ctx, userID, filter, nil, nil)
							Expect(err).ToNot(HaveOccurred())
							Expect(result).To(HaveLen(1))
							for _, r := range result {
								Expect(r.ArchivableTime).ToNot(BeNil())
								Expect(r.ArchivableTime.Before(now)).To(BeTrue())
							}
						})

						It("returns only archivable records when archivable is false", func() {
							filter := &dataRaw.Filter{Archivable: pointer.From(false)}
							result, err := store.List(ctx, userID, filter, nil, nil)
							Expect(err).ToNot(HaveOccurred())
							Expect(result).To(HaveLen(3))
							for _, r := range result {
								if r.ArchivableTime != nil {
									Expect(r.ArchivableTime.Before(now)).To(BeFalse())
								}
							}
						})

						It("returns only archivable records when archivable is true", func() {
							filter := &dataRaw.Filter{Archivable: pointer.From(true)}
							result, err := store.List(ctx, userID, filter, nil, nil)
							Expect(err).ToNot(HaveOccurred())
							Expect(result).To(HaveLen(1))
							for _, r := range result {
								Expect(r.ArchivableTime).ToNot(BeNil())
								Expect(r.ArchivableTime.Before(now)).To(BeTrue())
							}
						})

						It("returns only archived records when archived is true", func() {
							filter := &dataRaw.Filter{Archived: pointer.From(true)}
							result, err := store.List(ctx, userID, filter, nil, nil)
							Expect(err).ToNot(HaveOccurred())
							Expect(result).To(HaveLen(1))
							for _, r := range result {
								Expect(r.ArchivedTime).ToNot(BeNil())
							}
						})

						It("returns only non-archived records when archived is false", func() {
							filter := &dataRaw.Filter{Archived: pointer.From(false)}
							result, err := store.List(ctx, userID, filter, nil, nil)
							Expect(err).ToNot(HaveOccurred())
							Expect(result).To(HaveLen(3))
							for _, r := range result {
								Expect(r.ArchivedTime).To(BeNil())
							}
						})

						It("returns results ordered by createdTime ascending", func() {
							result, err := store.List(ctx, userID, nil, nil, nil)
							Expect(err).ToNot(HaveOccurred())
							Expect(result).To(HaveLen(len(userDocs)))
							for i := 1; i < len(result); i++ {
								Expect(result[i-1].CreatedTime.Before(result[i].CreatedTime) || result[i-1].CreatedTime.Equal(result[i].CreatedTime)).To(BeTrue())
							}
						})

						It("returns paginated results", func() {
							pagination := page.NewPagination()
							pagination.Page = 1
							pagination.Size = 2
							result, err := store.List(ctx, userID, nil, nil, pagination)
							Expect(err).ToNot(HaveOccurred())
							Expect(result).To(HaveLen(2))

							logger.AssertDebug("List", log.Fields{"userId": userID, "filter": &dataRaw.Filter{}, "pagination": pagination, "count": 2})
						})
					})

					It("returns an error when the sort is invalid", func() {
						result, err := store.List(ctx, userID, nil, &sort.Sorts{sort.NewSort("invalid", sort.DirectionAscending)}, nil)
						Expect(err).To(MatchError(HavePrefix("sorts is invalid")))
						Expect(result).To(BeNil())
					})

					Context("with sequences", func() {
						var dataSetID string
						var now time.Time
						var from100 *dataRawStoreStructuredMongo.Document
						var from50 *dataRawStoreStructuredMongo.Document
						var inLaterGroup *dataRawStoreStructuredMongo.Document
						var spanningGroups *dataRawStoreStructuredMongo.Document
						var unprocessed *dataRawStoreStructuredMongo.Document
						var withoutSequence *dataRawStoreStructuredMongo.Document

						newDocument := func(dataSetID string, processed bool, createdTime time.Time) *dataRawStoreStructuredMongo.Document {
							document := dataRawStoreStructuredMongoTest.RandomDocumentWithUserIDAndDataSetID(userID, dataSetID, test.RequireOptionals())
							document.CreatedTime = createdTime
							document.ProcessedTime = nil
							if processed {
								document.ProcessedTime = pointer.From(createdTime.Add(time.Minute))
							}
							document.ArchivableTime = nil
							document.Metadata = map[string]any{}
							return document
						}

						newSequencedDocument := func(dataSetID string, processed bool, createdTime time.Time, minimumGroup int64, minimumNumber int64, maximumGroup int64, maximumNumber int64) *dataRawStoreStructuredMongo.Document {
							document := newDocument(dataSetID, processed, createdTime)
							document.Metadata[dataRaw.MetadataKeyMinimumSequenceGroup] = minimumGroup
							document.Metadata[dataRaw.MetadataKeyMinimumSequenceNumber] = minimumNumber
							document.Metadata[dataRaw.MetadataKeyMaximumSequenceGroup] = maximumGroup
							document.Metadata[dataRaw.MetadataKeyMaximumSequenceNumber] = maximumNumber
							return document
						}

						listIDs := func(filter *dataRaw.Filter, sorts ...*sort.Sort) []string {
							var listSorts *sort.Sorts
							if len(sorts) > 0 {
								listSorts = pointer.From(sort.Sorts(sorts))
							}
							result, err := store.List(ctx, userID, filter, listSorts, nil)
							Expect(err).ToNot(HaveOccurred())
							ids := []string{}
							for _, raw := range result {
								ids = append(ids, raw.ID)
							}
							return ids
						}

						sequenceAscending := sort.NewSort(dataRaw.SortFieldSequence, sort.DirectionAscending)
						createdTimeAscending := sort.NewSort(dataRaw.SortFieldCreatedTime, sort.DirectionAscending)

						documentID := func(document *dataRawStoreStructuredMongo.Document) string {
							return document.AsRaw().ID
						}

						BeforeEach(func() {
							dataSetID = dataTest.RandomDataSetID()
							now = time.Now().UTC().Truncate(time.Millisecond).Add(-time.Hour)
							from100 = newSequencedDocument(dataSetID, true, now.Add(-6*time.Minute), 0, 100, 0, 199)
							from50 = newSequencedDocument(dataSetID, true, now.Add(-5*time.Minute), 0, 50, 0, 149)
							inLaterGroup = newSequencedDocument(dataSetID, true, now.Add(-4*time.Minute), 1, 10, 1, 109)
							spanningGroups = newSequencedDocument(dataSetID, true, now.Add(-3*time.Minute), 0, 300, 1, 5)
							unprocessed = newSequencedDocument(dataSetID, false, now.Add(-2*time.Minute), 0, 200, 0, 299)
							withoutSequence = newDocument(dataSetID, true, now.Add(-time.Minute))
							inOtherDataSet := newSequencedDocument(dataTest.RandomDataSetID(), true, now, 0, 300, 0, 399)
							_, err := mongoCollection.InsertMany(context.Background(), test.AsAnyArray(dataRawStoreStructuredMongo.Documents{
								from100, from50, inLaterGroup, spanningGroups, unprocessed, withoutSequence, inOtherDataSet,
							}))
							Expect(err).ToNot(HaveOccurred())
						})

						It("returns only records entirely in the sequence group, excluding those without a sequence", func() {
							filter := &dataRaw.Filter{DataSetID: pointer.From(dataSetID), SequenceGroup: pointer.From(int64(0))}
							Expect(listIDs(filter)).To(ConsistOf(documentID(from100), documentID(from50), documentID(unprocessed)))
						})

						It("returns only records entirely in another sequence group", func() {
							filter := &dataRaw.Filter{DataSetID: pointer.From(dataSetID), SequenceGroup: pointer.From(int64(1))}
							Expect(listIDs(filter)).To(ConsistOf(documentID(inLaterGroup)))
						})

						It("returns only processed records whose minimum sequence is in the group and after the number, including one spanning groups", func() {
							filter := &dataRaw.Filter{
								DataSetID:           pointer.From(dataSetID),
								Processed:           pointer.From(true),
								SequenceGroup:       pointer.From(int64(0)),
								SequenceNumberAfter: pointer.From(int64(50)),
							}
							Expect(listIDs(filter)).To(ConsistOf(documentID(from100), documentID(spanningGroups)))
						})

						It("returns only records whose minimum sequence is in the group and at or after the number", func() {
							filter := &dataRaw.Filter{
								DataSetID:          pointer.From(dataSetID),
								SequenceGroup:      pointer.From(int64(0)),
								SequenceNumberFrom: pointer.From(int64(100)),
							}
							Expect(listIDs(filter)).To(ConsistOf(documentID(from100), documentID(unprocessed), documentID(spanningGroups)))
						})

						It("returns every record of the group at or after zero", func() {
							filter := &dataRaw.Filter{
								DataSetID:          pointer.From(dataSetID),
								SequenceGroup:      pointer.From(int64(0)),
								SequenceNumberFrom: pointer.From(int64(0)),
							}
							Expect(listIDs(filter)).To(ConsistOf(documentID(from100), documentID(from50), documentID(unprocessed), documentID(spanningGroups)))
						})

						Context("with processed ordinals", func() {
							BeforeEach(func() {
								for ordinal, document := range []*dataRawStoreStructuredMongo.Document{from100, from50, spanningGroups} {
									_, err := mongoCollection.UpdateOne(context.Background(), bson.M{"_id": document.ID}, bson.M{"$set": bson.M{"metadata.processedOrdinal": float64(ordinal + 1)}})
									Expect(err).ToNot(HaveOccurred())
								}
							})

							It("returns only records with a processed ordinal at or after the one given", func() {
								filter := &dataRaw.Filter{DataSetID: pointer.From(dataSetID), Processed: pointer.From(true), ProcessedOrdinalFrom: pointer.From(int64(2))}
								Expect(listIDs(filter)).To(ConsistOf(documentID(from50), documentID(spanningGroups)))
							})

							It("uses the processed ordinal index", func() {
								explain := bson.M{}
								command := bson.D{
									{Key: "explain", Value: bson.D{
										{Key: "find", Value: mongoCollection.Name()},
										{Key: "filter", Value: bson.M{
											"userId":                    userID,
											"dataSetId":                 dataSetID,
											"processedTime":             bson.M{"$exists": true},
											"metadata.processedOrdinal": bson.M{"$gte": int64(2)},
										}},
									}},
								}
								Expect(mongoCollection.Database().RunCommand(ctx, command).Decode(&explain)).To(Succeed())
								plan, err := bson.MarshalExtJSON(explain["queryPlanner"], false, false)
								Expect(err).ToNot(HaveOccurred())
								Expect(string(plan)).To(ContainSubstring("UserIdDataSetIdProcessedOrdinal"))
							})
						})

						It("returns only records whose minimum sequence is in the group and before the number", func() {
							filter := &dataRaw.Filter{
								DataSetID:            pointer.From(dataSetID),
								SequenceGroup:        pointer.From(int64(0)),
								SequenceNumberBefore: pointer.From(int64(100)),
							}
							Expect(listIDs(filter)).To(ConsistOf(documentID(from50)))
						})

						It("returns only records whose minimum sequence is in the group, after one number and before another", func() {
							filter := &dataRaw.Filter{
								DataSetID:            pointer.From(dataSetID),
								SequenceGroup:        pointer.From(int64(0)),
								SequenceNumberAfter:  pointer.From(int64(50)),
								SequenceNumberBefore: pointer.From(int64(300)),
							}
							Expect(listIDs(filter)).To(ConsistOf(documentID(from100), documentID(unprocessed)))
						})

						It("sorts the records of the sequence group by sequence, descending", func() {
							filter := &dataRaw.Filter{DataSetID: pointer.From(dataSetID), SequenceGroup: pointer.From(int64(0))}
							Expect(listIDs(filter, sort.NewSort(dataRaw.SortFieldSequence, sort.DirectionDescending))).To(Equal([]string{
								documentID(unprocessed), documentID(from100), documentID(from50),
							}))
						})

						It("lists the processed records back from a number, page by page by sequence", func() {
							filter := &dataRaw.Filter{
								DataSetID:            pointer.From(dataSetID),
								Processed:            pointer.From(true),
								SequenceGroup:        pointer.From(int64(0)),
								SequenceNumberBefore: pointer.From(int64(300)),
							}
							pagination := &page.Pagination{Page: 0, Size: 1}
							result, err := store.List(ctx, userID, filter, &sort.Sorts{sort.NewSort(dataRaw.SortFieldSequence, sort.DirectionDescending)}, pagination)
							Expect(err).ToNot(HaveOccurred())
							Expect(result).To(HaveLen(1))
							Expect(result[0].ID).To(Equal(documentID(from100)))
							filter.SequenceNumberBefore = pointer.From(int64(100))
							result, err = store.List(ctx, userID, filter, &sort.Sorts{sort.NewSort(dataRaw.SortFieldSequence, sort.DirectionDescending)}, pagination)
							Expect(err).ToNot(HaveOccurred())
							Expect(result).To(HaveLen(1))
							Expect(result[0].ID).To(Equal(documentID(from50)))
						})

						It("lists the processed records back from a number by the processed minimum sequence index, examining only those it returns", func() {
							explain := bson.M{}
							command := bson.D{
								{Key: "explain", Value: bson.D{
									{Key: "find", Value: mongoCollection.Name()},
									{Key: "filter", Value: bson.M{
										"userId":                         userID,
										"dataSetId":                      dataSetID,
										"processedTime":                  bson.M{"$exists": true},
										"metadata.minimumSequenceGroup":  int64(0),
										"metadata.minimumSequenceNumber": bson.M{"$lt": int64(300)},
									}},
									{Key: "sort", Value: bson.D{{Key: "metadata.minimumSequenceGroup", Value: -1}, {Key: "metadata.minimumSequenceNumber", Value: -1}}},
									{Key: "limit", Value: 1},
								}},
								{Key: "verbosity", Value: "executionStats"},
							}
							Expect(mongoCollection.Database().RunCommand(ctx, command).Decode(&explain)).To(Succeed())
							plan, err := bson.MarshalExtJSON(explain["queryPlanner"].(bson.M)["winningPlan"], false, false)
							Expect(err).ToNot(HaveOccurred())
							Expect(string(plan)).To(ContainSubstring("UserIdDataSetIdProcessedMinimumSequence"))
							Expect(string(plan)).To(ContainSubstring(`"direction":"backward"`))
							Expect(string(plan)).ToNot(ContainSubstring(`"SORT"`))
							Expect(explain["executionStats"]).To(HaveKeyWithValue("totalKeysExamined", BeNumerically("==", 1)))
						})

						Context("with incomplete boluses", func() {
							BeforeEach(func() {
								for document, bolusIDs := range map[*dataRawStoreStructuredMongo.Document][]float64{from100: {7, 8}, from50: {7}, unprocessed: {7}, spanningGroups: {9}} {
									var incompleteBoluses bson.A
									for _, bolusID := range bolusIDs {
										incompleteBoluses = append(incompleteBoluses, bson.M{"bolusId": bolusID, "sequenceNumbers": bson.A{float64(1), float64(2)}, "started": true})
									}
									_, err := mongoCollection.UpdateOne(context.Background(), bson.M{"_id": document.ID}, bson.M{"$set": bson.M{"metadata.incompleteBoluses": incompleteBoluses}})
									Expect(err).ToNot(HaveOccurred())
								}
							})

							It("returns only records whose metadata has the value at the path, through an array", func() {
								filter := &dataRaw.Filter{DataSetID: pointer.From(dataSetID), Metadata: map[string]any{"incompleteBoluses.bolusId": int64(7)}}
								Expect(listIDs(filter)).To(ConsistOf(documentID(from100), documentID(from50), documentID(unprocessed)))
							})

							It("lists the processed records with an incomplete bolus before a number, latest first", func() {
								filter := &dataRaw.Filter{
									DataSetID:            pointer.From(dataSetID),
									Processed:            pointer.From(true),
									SequenceGroup:        pointer.From(int64(0)),
									SequenceNumberBefore: pointer.From(int64(300)),
									Metadata:             map[string]any{"incompleteBoluses.bolusId": int64(7)},
								}
								Expect(listIDs(filter, sort.NewSort(dataRaw.SortFieldSequence, sort.DirectionDescending))).To(Equal([]string{documentID(from100), documentID(from50)}))
							})

							It("lists them by the incomplete bolus index, examining only those it returns", func() {
								explain := bson.M{}
								command := bson.D{
									{Key: "explain", Value: bson.D{
										{Key: "find", Value: mongoCollection.Name()},
										{Key: "filter", Value: bson.M{
											"userId":                             userID,
											"dataSetId":                          dataSetID,
											"processedTime":                      bson.M{"$exists": true},
											"metadata.incompleteBoluses.bolusId": int64(7),
											"metadata.minimumSequenceGroup":      int64(0),
											"metadata.minimumSequenceNumber":     bson.M{"$lt": int64(300)},
										}},
										{Key: "sort", Value: bson.D{{Key: "metadata.minimumSequenceGroup", Value: -1}, {Key: "metadata.minimumSequenceNumber", Value: -1}}},
										{Key: "limit", Value: 10},
									}},
									{Key: "verbosity", Value: "executionStats"},
								}
								Expect(mongoCollection.Database().RunCommand(ctx, command).Decode(&explain)).To(Succeed())
								plan, err := bson.MarshalExtJSON(explain["queryPlanner"].(bson.M)["winningPlan"], false, false)
								Expect(err).ToNot(HaveOccurred())
								Expect(string(plan)).To(ContainSubstring("UserIdDataSetIdProcessedIncompleteBolusIdMinimumSequence"))
								Expect(string(plan)).ToNot(ContainSubstring(`"SORT"`))
								Expect(explain["executionStats"]).To(HaveKeyWithValue("nReturned", BeNumerically("==", 2)))
								Expect(explain["executionStats"]).To(HaveKeyWithValue("totalKeysExamined", BeNumerically("==", 2)))
							})
						})

						It("returns records of any processed state when processed is not specified", func() {
							filter := &dataRaw.Filter{
								DataSetID:           pointer.From(dataSetID),
								SequenceGroup:       pointer.From(int64(0)),
								SequenceNumberAfter: pointer.From(int64(50)),
							}
							Expect(listIDs(filter)).To(ConsistOf(documentID(from100), documentID(unprocessed), documentID(spanningGroups)))
						})

						It("returns empty when no minimum sequence number in the group is after the number", func() {
							filter := &dataRaw.Filter{
								DataSetID:           pointer.From(dataSetID),
								SequenceGroup:       pointer.From(int64(0)),
								SequenceNumberAfter: pointer.From(int64(300)),
							}
							Expect(listIDs(filter)).To(BeEmpty())
						})

						It("combines the sequence group with the archivable filter", func() {
							filter := &dataRaw.Filter{
								DataSetID:     pointer.From(dataSetID),
								Archivable:    pointer.From(false),
								SequenceGroup: pointer.From(int64(0)),
							}
							Expect(listIDs(filter)).To(ConsistOf(documentID(from100), documentID(from50), documentID(unprocessed)))
						})

						It("sorts by created time by default", func() {
							filter := &dataRaw.Filter{DataSetID: pointer.From(dataSetID)}
							Expect(listIDs(filter)).To(Equal([]string{
								documentID(from100), documentID(from50), documentID(inLaterGroup), documentID(spanningGroups), documentID(unprocessed), documentID(withoutSequence),
							}))
						})

						It("sorts by minimum sequence group, then number, then created time, with records without a sequence first", func() {
							sameSequence := newSequencedDocument(dataSetID, false, now.Add(-7*time.Minute), 0, 100, 0, 101)
							_, err := mongoCollection.InsertOne(context.Background(), sameSequence)
							Expect(err).ToNot(HaveOccurred())
							filter := &dataRaw.Filter{DataSetID: pointer.From(dataSetID)}
							Expect(listIDs(filter, sequenceAscending, createdTimeAscending)).To(Equal([]string{
								documentID(withoutSequence), documentID(from50), documentID(sameSequence), documentID(from100), documentID(unprocessed), documentID(spanningGroups), documentID(inLaterGroup),
							}))
						})

						It("sorts the records of the sequence group by sequence", func() {
							filter := &dataRaw.Filter{DataSetID: pointer.From(dataSetID), SequenceGroup: pointer.From(int64(0))}
							Expect(listIDs(filter, sequenceAscending)).To(Equal([]string{
								documentID(from50), documentID(from100), documentID(unprocessed),
							}))
						})

						It("sorts the records of the sequence group by sequence, latest first", func() {
							filter := &dataRaw.Filter{DataSetID: pointer.From(dataSetID), SequenceGroup: pointer.From(int64(0))}
							Expect(listIDs(filter, sort.NewSort(dataRaw.SortFieldSequence, sort.DirectionDescending))).To(Equal([]string{
								documentID(unprocessed), documentID(from100), documentID(from50),
							}))
						})
					})
				})

				Context("Create", func() {
					var dataSetID string
					var create *dataRaw.Create

					BeforeEach(func() {
						dataSetID = dataTest.RandomDataSetID()
						create = dataRawTest.RandomCreate(test.RandomOptionals())
						create.DigestMD5 = nil
						create.DigestSHA256 = nil
					})

					It("returns an error when the context is missing", func() {
						result, err := store.Create(context.Context(nil), userID, dataSetID, create, bytes.NewReader(nil))
						errorsTest.ExpectEqual(err, errors.New("context is missing"))
						Expect(result).To(BeNil())
					})

					It("returns an error when the user id is missing", func() {
						result, err := store.Create(ctx, "", dataSetID, create, bytes.NewReader(nil))
						errorsTest.ExpectEqual(err, errors.New("user id is missing"))
						Expect(result).To(BeNil())
					})

					It("returns an error when the user id is invalid", func() {
						result, err := store.Create(ctx, "invalid", dataSetID, create, bytes.NewReader(nil))
						errorsTest.ExpectEqual(err, errors.New("user id is invalid"))
						Expect(result).To(BeNil())
					})

					It("returns an error when the data set id is missing", func() {
						result, err := store.Create(ctx, userID, "", create, bytes.NewReader(nil))
						errorsTest.ExpectEqual(err, errors.New("data set id is missing"))
						Expect(result).To(BeNil())
					})

					It("returns an error when the data set id is invalid", func() {
						result, err := store.Create(ctx, userID, "invalid", create, bytes.NewReader(nil))
						errorsTest.ExpectEqual(err, errors.New("data set id is invalid"))
						Expect(result).To(BeNil())
					})

					It("returns an error when the create is missing", func() {
						result, err := store.Create(ctx, userID, dataSetID, nil, bytes.NewReader(nil))
						errorsTest.ExpectEqual(err, errors.New("create is missing"))
						Expect(result).To(BeNil())
					})

					It("returns an error when the create is invalid", func() {
						invalidCreate := &dataRaw.Create{MediaType: pointer.From("")}
						result, err := store.Create(ctx, userID, dataSetID, invalidCreate, bytes.NewReader(nil))
						errorsTest.ExpectEqual(err, errors.New("create is invalid"))
						Expect(result).To(BeNil())
					})

					It("returns an error when the reader is missing", func() {
						result, err := store.Create(ctx, userID, dataSetID, create, nil)
						errorsTest.ExpectEqual(err, errors.New("reader is missing"))
						Expect(result).To(BeNil())
					})

					It("returns an error when the reader returns an error", func() {
						testErr := errorsTest.RandomError()
						result, err := store.Create(ctx, userID, dataSetID, create, test.ErrorReader(testErr))
						errorsTest.ExpectEqual(err, errors.New("unable to read data"))
						Expect(result).To(BeNil())
					})

					It("returns an error when the reader returns too much data", func() {
						result, err := store.Create(ctx, userID, dataSetID, create, test.ZeroReader())
						errorsTest.ExpectEqual(err, errors.New("data size exceeds maximum"))
						Expect(result).To(BeNil())
					})

					It("returns an error when the reader returns too much stored data", func() {
						result, err := store.Create(ctx, userID, dataSetID, create, io.LimitReader(test.RandReader(), dataRaw.SizeStoredMaximum+1))
						errorsTest.ExpectEqual(err, errors.New("data size stored exceeds maximum"))
						Expect(result).To(BeNil())
					})

					It("returns an error when the MD5 digest does not match", func() {
						create.DigestMD5 = pointer.From(crypto.Base64EncodedMD5Hash(test.RandomBytes()))
						result, err := store.Create(ctx, userID, dataSetID, create, bytes.NewReader(test.RandomBytes()))
						errorsTest.ExpectEqual(err, errors.New("calculated MD5 digest does not match expected"))
						Expect(result).To(BeNil())
					})

					It("returns an error when the SHA256 digest does not match", func() {
						create.DigestSHA256 = pointer.From(crypto.Base64EncodedSHA256Hash(test.RandomBytes()))
						result, err := store.Create(ctx, userID, dataSetID, create, bytes.NewReader(test.RandomBytes()))
						errorsTest.ExpectEqual(err, errors.New("calculated SHA256 digest does not match expected"))
						Expect(result).To(BeNil())
					})

					It("returns the result after creating without digests", func() {
						data := test.RandomBytes()
						result, err := store.Create(ctx, userID, dataSetID, create, bytes.NewReader(data))
						Expect(err).ToNot(HaveOccurred())
						Expect(result).To(PointTo(MatchAllFields(Fields{
							"ID":             Not(BeEmpty()),
							"UserID":         Equal(userID),
							"DataSetID":      Equal(dataSetID),
							"Metadata":       Equal(create.Metadata),
							"DigestMD5":      Equal(crypto.Base64EncodedMD5Hash(data)),
							"DigestSHA256":   PointTo(Equal(crypto.Base64EncodedSHA256Hash(data))),
							"MediaType":      Equal(pointer.Default(create.MediaType, dataRaw.MediaTypeDefault)),
							"Size":           Equal(len(data)),
							"ProcessedTime":  BeNil(),
							"ArchivableTime": Equal(create.ArchivableTime),
							"ArchivedTime":   BeNil(),
							"CreatedTime":    BeTemporally("~", time.Now(), time.Second),
							"ModifiedTime":   BeNil(),
							"Revision":       Equal(1),
						})))

						objectID, _, err := dataRawStoreStructuredMongo.ObjectIDAndDateFromID(result.ID)
						Expect(err).ToNot(HaveOccurred())

						var storedDocuments dataRawStoreStructuredMongo.Documents
						cursor, err := mongoCollection.Find(context.Background(), bson.M{"_id": objectID})
						Expect(err).ToNot(HaveOccurred())
						Expect(cursor.All(context.Background(), &storedDocuments)).To(Succeed())
						Expect(storedDocuments).To(HaveLen(1))
					})

					It("returns the result after creating with matching digests", func() {
						data := test.RandomBytes()
						create.DigestMD5 = pointer.From(crypto.Base64EncodedMD5Hash(data))
						create.DigestSHA256 = pointer.From(crypto.Base64EncodedSHA256Hash(data))
						result, err := store.Create(ctx, userID, dataSetID, create, bytes.NewReader(data))
						Expect(err).ToNot(HaveOccurred())
						Expect(result).ToNot(BeNil())
						Expect(result.DigestMD5).To(Equal(*create.DigestMD5))
						Expect(result.DigestSHA256).To(Equal(create.DigestSHA256))
					})

					It("stores original data when there is no data", func() {
						result, err := store.Create(ctx, userID, dataSetID, create, bytes.NewReader(nil))
						Expect(err).ToNot(HaveOccurred())
						Expect(result).ToNot(BeNil())

						objectID, _, err := dataRawStoreStructuredMongo.ObjectIDAndDateFromID(result.ID)
						Expect(err).ToNot(HaveOccurred())
						var storedDocument dataRawStoreStructuredMongo.Document
						Expect(mongoCollection.FindOne(context.Background(), bson.M{"_id": objectID}).Decode(&storedDocument)).To(Succeed())
						Expect(storedDocument.Compressed).To(BeFalse())
					})

					It("stores original data when data is to random to compress", func() {
						data := test.RandomBytes()
						result, err := store.Create(ctx, userID, dataSetID, create, bytes.NewReader(data))
						Expect(err).ToNot(HaveOccurred())
						Expect(result).ToNot(BeNil())

						objectID, _, err := dataRawStoreStructuredMongo.ObjectIDAndDateFromID(result.ID)
						Expect(err).ToNot(HaveOccurred())
						var storedDocument dataRawStoreStructuredMongo.Document
						Expect(mongoCollection.FindOne(context.Background(), bson.M{"_id": objectID}).Decode(&storedDocument)).To(Succeed())
						Expect(storedDocument.Compressed).To(BeFalse())
					})

					It("creates the raw even when the context is cancelled", func() {
						cancelledCtx, cancel := context.WithCancel(ctx)
						cancel()
						result, err := store.Create(cancelledCtx, userID, dataSetID, create, bytes.NewReader(test.RandomBytes()))
						Expect(err).ToNot(HaveOccurred())
						Expect(result).ToNot(BeNil())
						objectID, _, err := dataRawStoreStructuredMongo.ObjectIDAndDateFromID(result.ID)
						Expect(err).ToNot(HaveOccurred())
						Expect(mongoCollection.CountDocuments(context.Background(), bson.M{"_id": objectID})).To(Equal(int64(1)))
					})

					It("stores compressed data when data is large enough to benefit from compression", func() {
						data := slices.Repeat(test.RandomBytesFromRange(1, 10), 100)
						result, err := store.Create(ctx, userID, dataSetID, create, bytes.NewReader(data))
						Expect(err).ToNot(HaveOccurred())
						Expect(result).ToNot(BeNil())

						objectID, _, err := dataRawStoreStructuredMongo.ObjectIDAndDateFromID(result.ID)
						Expect(err).ToNot(HaveOccurred())
						var storedDocument dataRawStoreStructuredMongo.Document
						Expect(mongoCollection.FindOne(context.Background(), bson.M{"_id": objectID}).Decode(&storedDocument)).To(Succeed())
						Expect(storedDocument.Compressed).To(BeTrue())
					})
				})

				Context("Get", func() {
					var id string
					var condition *storeStructured.Condition

					BeforeEach(func() {
						id = dataRawTest.RandomDataRawID()
						condition = storeStructuredTest.RandomCondition()
					})

					It("returns an error when the context is missing", func() {
						result, err := store.Get(context.Context(nil), id, condition)
						errorsTest.ExpectEqual(err, errors.New("context is missing"))
						Expect(result).To(BeNil())
					})

					It("returns an error when the id is missing", func() {
						result, err := store.Get(ctx, "", condition)
						errorsTest.ExpectEqual(err, errors.New("id is missing"))
						Expect(result).To(BeNil())
					})

					It("returns an error when the id is invalid", func() {
						result, err := store.Get(ctx, "invalid", condition)
						errorsTest.ExpectEqual(err, errors.New("id is invalid"))
						Expect(result).To(BeNil())
					})

					It("returns an error when the condition is invalid", func() {
						condition.Revision = pointer.From(-1)
						result, err := store.Get(ctx, id, condition)
						errorsTest.ExpectEqual(err, errors.New("condition is invalid"))
						Expect(result).To(BeNil())
					})

					It("returns an error when the document is invalid", func() {
						objectID, _, err := dataRawStoreStructuredMongo.ObjectIDAndDateFromID(id)
						Expect(err).ToNot(HaveOccurred())
						_, err = mongoCollection.InsertMany(context.Background(), bson.A{bson.M{"_id": objectID, "revision": "invalid"}})
						Expect(err).ToNot(HaveOccurred())
						result, err := store.Get(ctx, id, nil)
						errorsTest.ExpectEqual(err, errors.New("unable to get raw"))
						Expect(result).To(BeNil())
					})

					Context("with data", func() {
						var document *dataRawStoreStructuredMongo.Document

						BeforeEach(func() {
							document = dataRawStoreStructuredMongoTest.RandomDocumentWithUserIDAndDataSetID(userID, dataTest.RandomDataSetID(), test.RandomOptionals())
							id = dataRawStoreStructuredMongo.IDFromObjectIDAndDate(document.ID, document.CreatedTime)
							condition = &storeStructured.Condition{Revision: pointer.From(document.Revision)}

							otherDocuments := []*dataRawStoreStructuredMongo.Document{
								dataRawStoreStructuredMongoTest.RandomDocumentWithUserIDAndDataSetID(userID, dataTest.RandomDataSetID(), test.RandomOptionals()),
								dataRawStoreStructuredMongoTest.RandomDocumentWithUserIDAndDataSetID(userID, dataTest.RandomDataSetID(), test.RandomOptionals()),
							}
							_, err := mongoCollection.InsertMany(context.Background(), test.AsAnyArray(append(otherDocuments, document)))
							Expect(err).ToNot(HaveOccurred())
						})

						AfterEach(func() {
							if condition != nil {
								logger.AssertDebug("Get", log.Fields{"id": id, "condition": condition})
							} else {
								logger.AssertDebug("Get", log.Fields{"id": id})
							}
						})

						It("returns nil when the id does not match", func() {
							id = dataRawTest.RandomDataRawID()

							result, err := store.Get(ctx, id, condition)
							Expect(err).ToNot(HaveOccurred())
							Expect(result).To(BeNil())
						})

						It("returns nil when the condition revision does not match", func() {
							condition = &storeStructured.Condition{Revision: pointer.From(document.Revision + 1)}

							result, err := store.Get(ctx, id, condition)
							Expect(err).ToNot(HaveOccurred())
							Expect(result).To(BeNil())
						})

						It("returns the result when the id exists and condition is nil", func() {
							condition = nil

							result, err := store.Get(ctx, id, condition)
							Expect(err).ToNot(HaveOccurred())
							Expect(result).ToNot(BeNil())
							Expect(result.ID).To(Equal(id))
							Expect(result.UserID).To(Equal(document.UserID))
						})

						It("returns the result when the id condition matches", func() {
							result, err := store.Get(ctx, id, condition)
							Expect(err).ToNot(HaveOccurred())
							Expect(result).ToNot(BeNil())
							Expect(result.ID).To(Equal(id))
						})
					})
				})

				Context("GetContent", func() {
					var id string
					var condition *storeStructured.Condition

					BeforeEach(func() {
						id = dataRawTest.RandomDataRawID()
						condition = storeStructuredTest.RandomCondition()
					})

					It("returns an error when the context is missing", func() {
						result, err := store.GetContent(context.Context(nil), id, condition)
						errorsTest.ExpectEqual(err, errors.New("context is missing"))
						Expect(result).To(BeNil())
					})

					It("returns an error when the id is missing", func() {
						result, err := store.GetContent(ctx, "", condition)
						errorsTest.ExpectEqual(err, errors.New("id is missing"))
						Expect(result).To(BeNil())
					})

					It("returns an error when the id is invalid", func() {
						result, err := store.GetContent(ctx, "invalid", condition)
						errorsTest.ExpectEqual(err, errors.New("id is invalid"))
						Expect(result).To(BeNil())
					})

					It("returns an error when the condition is invalid", func() {
						condition.Revision = pointer.From(-1)
						result, err := store.GetContent(ctx, id, condition)
						errorsTest.ExpectEqual(err, errors.New("condition is invalid"))
						Expect(result).To(BeNil())
					})

					It("returns an error when the document is invalid", func() {
						objectID, _, err := dataRawStoreStructuredMongo.ObjectIDAndDateFromID(id)
						Expect(err).ToNot(HaveOccurred())
						_, err = mongoCollection.InsertMany(context.Background(), bson.A{bson.M{"_id": objectID, "revision": "invalid"}})
						Expect(err).ToNot(HaveOccurred())
						result, err := store.GetContent(ctx, id, nil)
						errorsTest.ExpectEqual(err, errors.New("unable to get content"))
						Expect(result).To(BeNil())
					})

					Context("with data", func() {
						var document *dataRawStoreStructuredMongo.Document
						var originalData []byte

						BeforeEach(func() {
							document = dataRawStoreStructuredMongoTest.RandomDocumentWithCompressed(false, test.RandomOptionals())
							id = dataRawStoreStructuredMongo.IDFromObjectIDAndDate(document.ID, document.CreatedTime)
							condition = &storeStructured.Condition{Revision: pointer.From(document.Revision)}
							originalData = document.Data.Data

							otherDocuments := []*dataRawStoreStructuredMongo.Document{
								dataRawStoreStructuredMongoTest.RandomDocumentWithUserIDAndDataSetID(userID, dataTest.RandomDataSetID(), test.RandomOptionals()),
								dataRawStoreStructuredMongoTest.RandomDocumentWithUserIDAndDataSetID(userID, dataTest.RandomDataSetID(), test.RandomOptionals()),
							}
							_, err := mongoCollection.InsertMany(context.Background(), test.AsAnyArray(append(otherDocuments, document)))
							Expect(err).ToNot(HaveOccurred())
						})

						AfterEach(func() {
							if condition != nil {
								logger.AssertDebug("GetContent", log.Fields{"id": id, "condition": condition})
							} else {
								logger.AssertDebug("GetContent", log.Fields{"id": id})
							}
						})

						It("returns nil when the id does not exist", func() {
							id = dataRawTest.RandomDataRawID()

							result, err := store.GetContent(ctx, id, condition)
							Expect(err).ToNot(HaveOccurred())
							Expect(result).To(BeNil())
						})

						It("returns content when the id exists and condition is nil", func() {
							condition = nil

							result, err := store.GetContent(ctx, id, condition)
							Expect(err).ToNot(HaveOccurred())
							Expect(result).ToNot(BeNil())
							Expect(result.DigestMD5).To(Equal(document.DigestMD5))
							Expect(result.MediaType).To(Equal(document.MediaType))
							Expect(result.ReadCloser).ToNot(BeNil())

							data, readErr := io.ReadAll(result.ReadCloser)
							Expect(readErr).ToNot(HaveOccurred())
							Expect(data).To(Equal(originalData))
						})

						It("returns content when the id and the condition match", func() {
							result, err := store.GetContent(ctx, id, condition)
							Expect(err).ToNot(HaveOccurred())
							Expect(result).ToNot(BeNil())
							Expect(result.DigestMD5).To(Equal(document.DigestMD5))
							Expect(result.MediaType).To(Equal(document.MediaType))
							Expect(result.ReadCloser).ToNot(BeNil())

							data, readErr := io.ReadAll(result.ReadCloser)
							Expect(readErr).ToNot(HaveOccurred())
							Expect(data).To(Equal(originalData))
						})

						Context("when the document is compressed", func() {
							BeforeEach(func() {
								document.Compressed = true
								document.Data = bsonPrimitive.Binary{Data: compressTest.Compress(originalData)}
							})

							It("returns content when the id exists and condition is nil", func() {
								condition = nil

								result, err := store.GetContent(ctx, id, condition)
								Expect(err).ToNot(HaveOccurred())
								Expect(result).ToNot(BeNil())
								Expect(result.DigestMD5).To(Equal(document.DigestMD5))
								Expect(result.MediaType).To(Equal(document.MediaType))
								Expect(result.ReadCloser).ToNot(BeNil())

								data, readErr := io.ReadAll(result.ReadCloser)
								Expect(readErr).ToNot(HaveOccurred())
								Expect(data).To(Equal(originalData))
							})

							It("returns content when the id and the condition match", func() {
								result, err := store.GetContent(ctx, id, condition)
								Expect(err).ToNot(HaveOccurred())
								Expect(result).ToNot(BeNil())
								Expect(result.DigestMD5).To(Equal(document.DigestMD5))
								Expect(result.MediaType).To(Equal(document.MediaType))
								Expect(result.ReadCloser).ToNot(BeNil())

								data, readErr := io.ReadAll(result.ReadCloser)
								Expect(readErr).ToNot(HaveOccurred())
								Expect(data).To(Equal(originalData))
							})
						})
					})
				})

				Context("Update", func() {
					var id string
					var condition *storeStructured.Condition
					var update *dataRaw.Update

					BeforeEach(func() {
						id = dataRawTest.RandomDataRawID()
						condition = storeStructuredTest.RandomCondition()
						update = dataRawTest.RandomUpdate(test.RandomOptionals())
					})

					It("returns an error when the context is missing", func() {
						result, err := store.Update(context.Context(nil), id, condition, update)
						errorsTest.ExpectEqual(err, errors.New("context is missing"))
						Expect(result).To(BeNil())
					})

					It("returns an error when the id is missing", func() {
						result, err := store.Update(ctx, "", condition, update)
						errorsTest.ExpectEqual(err, errors.New("id is missing"))
						Expect(result).To(BeNil())
					})

					It("returns an error when the id is invalid", func() {
						result, err := store.Update(ctx, "invalid", condition, update)
						errorsTest.ExpectEqual(err, errors.New("id is invalid"))
						Expect(result).To(BeNil())
					})

					It("returns an error when the condition is invalid", func() {
						condition.Revision = pointer.From(-1)
						result, err := store.Update(ctx, id, condition, update)
						errorsTest.ExpectEqual(err, errors.New("condition is invalid"))
						Expect(result).To(BeNil())
					})

					It("returns an error when the update is missing", func() {
						result, err := store.Update(ctx, id, condition, nil)
						errorsTest.ExpectEqual(err, errors.New("update is missing"))
						Expect(result).To(BeNil())
					})

					It("returns an error when the update is invalid", func() {
						update.ProcessedTime = pointer.From(time.Time{})
						result, err := store.Update(ctx, id, condition, update)
						errorsTest.ExpectEqual(err, errors.New("update is invalid"))
						Expect(result).To(BeNil())
					})

					It("returns an error when the document is invalid", func() {
						objectID, _, err := dataRawStoreStructuredMongo.ObjectIDAndDateFromID(id)
						Expect(err).ToNot(HaveOccurred())
						_, err = mongoCollection.InsertMany(context.Background(), bson.A{bson.M{"_id": objectID, "revision": "invalid"}})
						Expect(err).ToNot(HaveOccurred())
						result, err := store.Update(ctx, id, nil, update)
						errorsTest.ExpectEqual(err, errors.New("unable to update raw"))
						Expect(result).To(BeNil())
					})

					It("returns an error when the updated document is invalid", func() {
						objectID, _, err := dataRawStoreStructuredMongo.ObjectIDAndDateFromID(id)
						Expect(err).ToNot(HaveOccurred())
						_, err = mongoCollection.InsertMany(context.Background(), bson.A{bson.M{"_id": objectID, "compressed": "invalid"}})
						Expect(err).ToNot(HaveOccurred())
						result, err := store.Update(ctx, id, nil, update)
						errorsTest.ExpectEqual(err, errors.New("unable to update raw"))
						Expect(result).To(BeNil())
					})

					Context("with data", func() {
						var document *dataRawStoreStructuredMongo.Document

						BeforeEach(func() {
							document = dataRawStoreStructuredMongoTest.RandomDocumentWithUserIDAndDataSetID(userID, dataTest.RandomDataSetID(), test.RandomOptionals())
							id = dataRawStoreStructuredMongo.IDFromObjectIDAndDate(document.ID, document.CreatedTime)
							condition = &storeStructured.Condition{Revision: pointer.From(document.Revision)}

							otherDocuments := []*dataRawStoreStructuredMongo.Document{
								dataRawStoreStructuredMongoTest.RandomDocumentWithUserIDAndDataSetID(userID, dataTest.RandomDataSetID(), test.RandomOptionals()),
								dataRawStoreStructuredMongoTest.RandomDocumentWithUserIDAndDataSetID(userID, dataTest.RandomDataSetID(), test.RandomOptionals()),
							}
							_, err := mongoCollection.InsertMany(context.Background(), test.AsAnyArray(append(otherDocuments, document)))
							Expect(err).ToNot(HaveOccurred())
						})

						AfterEach(func() {
							if condition != nil {
								logger.AssertDebug("Update", log.Fields{"id": id, "condition": condition, "update": update})
							} else {
								logger.AssertDebug("Update", log.Fields{"id": id, "update": update})
							}
						})

						It("returns nil when the id does not exist", func() {
							id = dataRawTest.RandomDataRawID()

							result, err := store.Update(ctx, id, condition, update)
							Expect(err).ToNot(HaveOccurred())
							Expect(result).To(BeNil())
						})

						It("returns nil when the condition revision does not match", func() {
							condition = &storeStructured.Condition{Revision: pointer.From(document.Revision + 1)}

							result, err := store.Update(ctx, id, condition, update)
							Expect(err).ToNot(HaveOccurred())
							Expect(result).To(BeNil())
						})

						It("returns updated result when condition is nil", func() {
							condition = nil

							result, err := store.Update(ctx, id, condition, update)
							Expect(err).ToNot(HaveOccurred())
							Expect(result).ToNot(BeNil())
							Expect(result.ProcessedTime).To(Equal(pointer.DefaultPointer(update.ProcessedTime, document.ProcessedTime)))
							Expect(result.ArchivableTime).To(Equal(pointer.DefaultPointer(update.ArchivableTime, document.ArchivableTime)))
							Expect(result.ArchivedTime).To(Equal(pointer.DefaultPointer(update.ArchivedTime, document.ArchivedTime)))
							if update.Metadata != nil {
								Expect(result.Metadata).To(Equal(*update.Metadata))
							} else {
								Expect(result.Metadata).To(Equal(document.Metadata))
							}
							Expect(result.ModifiedTime).To(PointTo(BeTemporally("~", time.Now(), time.Second)))
						})

						It("returns updated result when condition revision matches", func() {
							result, err := store.Update(ctx, id, condition, update)
							Expect(err).ToNot(HaveOccurred())
							Expect(result).ToNot(BeNil())
							Expect(result.ProcessedTime).To(Equal(pointer.DefaultPointer(update.ProcessedTime, document.ProcessedTime)))
							Expect(result.ArchivableTime).To(Equal(pointer.DefaultPointer(update.ArchivableTime, document.ArchivableTime)))
							Expect(result.ArchivedTime).To(Equal(pointer.DefaultPointer(update.ArchivedTime, document.ArchivedTime)))
							if update.Metadata != nil {
								Expect(result.Metadata).To(Equal(*update.Metadata))
							} else {
								Expect(result.Metadata).To(Equal(document.Metadata))
							}
							Expect(result.ModifiedTime).To(PointTo(BeTemporally("~", time.Now(), time.Second)))
						})

						It("updates when the context is cancelled", func() {
							cancelledCtx, cancel := context.WithCancel(ctx)
							cancel()
							condition = nil
							result, err := store.Update(cancelledCtx, id, nil, update)
							Expect(err).ToNot(HaveOccurred())
							Expect(result).ToNot(BeNil())
						})

						Context("processed", func() {
							BeforeEach(func() {
								condition = nil
								processedTime := time.Now().UTC().Truncate(time.Millisecond)
								_, err := mongoCollection.UpdateOne(context.Background(), bson.M{"_id": document.ID}, bson.M{"$set": bson.M{"processedTime": processedTime, "archivableTime": processedTime}, "$unset": bson.M{"archivedTime": true}})
								Expect(err).ToNot(HaveOccurred())
								document.ArchivedTime = nil
							})

							It("clears the processed and archivable times and keeps the rest", func() {
								update = &dataRaw.Update{ClearProcessed: true}
								result, err := store.Update(ctx, id, nil, update)
								Expect(err).ToNot(HaveOccurred())
								Expect(result).ToNot(BeNil())
								Expect(result.ProcessedTime).To(BeNil())
								Expect(result.ArchivableTime).To(BeNil())
								Expect(result.ArchivedTime).To(Equal(document.ArchivedTime))
								Expect(result.Metadata).To(Equal(document.Metadata))
								Expect(result.Revision).To(Equal(document.Revision + 1))
								Expect(result.ModifiedTime).To(PointTo(BeTemporally("~", time.Now(), time.Second)))
							})

							It("clears the processed state and sets the metadata in one update", func() {
								metadata := map[string]any{"rewind": true}
								update = &dataRaw.Update{ClearProcessed: true, Metadata: &metadata}
								result, err := store.Update(ctx, id, nil, update)
								Expect(err).ToNot(HaveOccurred())
								Expect(result).ToNot(BeNil())
								Expect(result.ProcessedTime).To(BeNil())
								Expect(result.Metadata).To(Equal(metadata))
							})

							It("returns nil and changes nothing when the raw is archived", func() {
								archivedTime := time.Now().UTC().Truncate(time.Millisecond)
								_, err := mongoCollection.UpdateOne(context.Background(), bson.M{"_id": document.ID}, bson.M{"$set": bson.M{"archivedTime": archivedTime}})
								Expect(err).ToNot(HaveOccurred())
								update = &dataRaw.Update{ClearProcessed: true}
								result, err := store.Update(ctx, id, nil, update)
								Expect(err).ToNot(HaveOccurred())
								Expect(result).To(BeNil())
								stored, err := store.Get(ctx, id, nil)
								Expect(err).ToNot(HaveOccurred())
								Expect(stored.ProcessedTime).ToNot(BeNil())
								Expect(stored.Revision).To(Equal(document.Revision))
							})
						})
					})
				})

				Context("Delete", func() {
					var id string
					var condition *storeStructured.Condition

					BeforeEach(func() {
						id = dataRawTest.RandomDataRawID()
						condition = storeStructuredTest.RandomCondition()
					})

					It("returns an error when the context is missing", func() {
						result, err := store.Delete(context.Context(nil), id, condition)
						errorsTest.ExpectEqual(err, errors.New("context is missing"))
						Expect(result).To(BeNil())
					})

					It("returns an error when the id is missing", func() {
						result, err := store.Delete(ctx, "", condition)
						errorsTest.ExpectEqual(err, errors.New("id is missing"))
						Expect(result).To(BeNil())
					})

					It("returns an error when the id is invalid", func() {
						result, err := store.Delete(ctx, "invalid", condition)
						errorsTest.ExpectEqual(err, errors.New("id is invalid"))
						Expect(result).To(BeNil())
					})

					It("returns an error when the condition is invalid", func() {
						condition.Revision = pointer.From(-1)
						result, err := store.Delete(ctx, id, condition)
						errorsTest.ExpectEqual(err, errors.New("condition is invalid"))
						Expect(result).To(BeNil())
					})

					Context("with data", func() {
						var document *dataRawStoreStructuredMongo.Document

						BeforeEach(func() {
							document = dataRawStoreStructuredMongoTest.RandomDocumentWithUserIDAndDataSetID(userID, dataTest.RandomDataSetID(), test.RandomOptionals())
							id = dataRawStoreStructuredMongo.IDFromObjectIDAndDate(document.ID, document.CreatedTime)
							condition = &storeStructured.Condition{Revision: pointer.From(document.Revision)}

							otherDocuments := []*dataRawStoreStructuredMongo.Document{
								dataRawStoreStructuredMongoTest.RandomDocumentWithUserIDAndDataSetID(userID, dataTest.RandomDataSetID(), test.RandomOptionals()),
								dataRawStoreStructuredMongoTest.RandomDocumentWithUserIDAndDataSetID(userID, dataTest.RandomDataSetID(), test.RandomOptionals()),
							}
							_, err := mongoCollection.InsertMany(context.Background(), test.AsAnyArray(append(otherDocuments, document)))
							Expect(err).ToNot(HaveOccurred())
						})

						AfterEach(func() {
							if condition != nil {
								logger.AssertDebug("Delete", log.Fields{"id": id, "condition": condition})
							} else {
								logger.AssertDebug("Delete", log.Fields{"id": id})
							}
						})

						It("returns nil when the id does not exist", func() {
							id = dataRawTest.RandomDataRawID()

							result, err := store.Delete(ctx, id, condition)
							Expect(err).ToNot(HaveOccurred())
							Expect(result).To(BeNil())

							count, err := mongoCollection.CountDocuments(context.Background(), bson.M{"_id": document.ID})
							Expect(err).ToNot(HaveOccurred())
							Expect(count).To(Equal(int64(1)))

							// Other documents not affected
							total, err := mongoCollection.CountDocuments(context.Background(), bson.M{})
							Expect(err).ToNot(HaveOccurred())
							Expect(total).To(Equal(int64(3)))
						})

						It("returns nil when the condition revision does not match", func() {
							condition = &storeStructured.Condition{Revision: pointer.From(document.Revision + 1)}

							result, err := store.Delete(ctx, id, condition)
							Expect(err).ToNot(HaveOccurred())
							Expect(result).To(BeNil())

							count, err := mongoCollection.CountDocuments(context.Background(), bson.M{"_id": document.ID})
							Expect(err).ToNot(HaveOccurred())
							Expect(count).To(Equal(int64(1)))

							// Other documents not affected
							total, err := mongoCollection.CountDocuments(context.Background(), bson.M{})
							Expect(err).ToNot(HaveOccurred())
							Expect(total).To(Equal(int64(3)))
						})

						It("returns the deleted document when condition is nil", func() {
							condition = nil

							result, err := store.Delete(ctx, id, condition)
							Expect(err).ToNot(HaveOccurred())
							Expect(result).ToNot(BeNil())
							Expect(result.ID).To(Equal(id))

							count, err := mongoCollection.CountDocuments(context.Background(), bson.M{"_id": document.ID})
							Expect(err).ToNot(HaveOccurred())
							Expect(count).To(BeZero())

							// Other documents not affected
							total, err := mongoCollection.CountDocuments(context.Background(), bson.M{})
							Expect(err).ToNot(HaveOccurred())
							Expect(total).To(Equal(int64(2)))
						})

						It("returns the deleted document when condition revision matches", func() {
							result, err := store.Delete(ctx, id, condition)
							Expect(err).ToNot(HaveOccurred())
							Expect(result).ToNot(BeNil())
							Expect(result.ID).To(Equal(id))

							count, err := mongoCollection.CountDocuments(context.Background(), bson.M{"_id": document.ID})
							Expect(err).ToNot(HaveOccurred())
							Expect(count).To(BeZero())

							// Other documents not affected
							total, err := mongoCollection.CountDocuments(context.Background(), bson.M{})
							Expect(err).ToNot(HaveOccurred())
							Expect(total).To(Equal(int64(2)))
						})
					})
				})

				Context("DeleteMultiple", func() {
					It("returns an error when the context is missing", func() {
						count, err := store.DeleteMultiple(context.Context(nil), nil)
						errorsTest.ExpectEqual(err, errors.New("context is missing"))
						Expect(count).To(BeZero())
					})

					It("returns an error when any id is invalid", func() {
						count, err := store.DeleteMultiple(ctx, []string{dataRawTest.RandomDataRawID(), "invalid-id"})
						errorsTest.ExpectEqual(err, errors.New("id is invalid"))
						Expect(count).To(BeZero())
					})

					Context("with data", func() {
						var documents []*dataRawStoreStructuredMongo.Document

						BeforeEach(func() {
							documents = []*dataRawStoreStructuredMongo.Document{
								dataRawStoreStructuredMongoTest.RandomDocumentWithUserIDAndDataSetID(userID, dataTest.RandomDataSetID(), test.RandomOptionals()),
								dataRawStoreStructuredMongoTest.RandomDocumentWithUserIDAndDataSetID(userID, dataTest.RandomDataSetID(), test.RandomOptionals()),
								dataRawStoreStructuredMongoTest.RandomDocumentWithUserIDAndDataSetID(userID, dataTest.RandomDataSetID(), test.RandomOptionals()),
							}
							_, err := mongoCollection.InsertMany(context.Background(), test.AsAnyArray(documents))
							Expect(err).ToNot(HaveOccurred())
						})

						It("returns zero when ids is nil", func() {
							count, err := store.DeleteMultiple(ctx, nil)
							Expect(err).ToNot(HaveOccurred())
							Expect(count).To(BeZero())

							// Other documents not affected
							total, err := mongoCollection.CountDocuments(context.Background(), bson.M{})
							Expect(err).ToNot(HaveOccurred())
							Expect(total).To(Equal(int64(3)))
						})

						It("returns zero when ids is nil", func() {
							count, err := store.DeleteMultiple(ctx, []string{})
							Expect(err).ToNot(HaveOccurred())
							Expect(count).To(BeZero())

							// Other documents not affected
							total, err := mongoCollection.CountDocuments(context.Background(), bson.M{})
							Expect(err).ToNot(HaveOccurred())
							Expect(total).To(Equal(int64(3)))
						})

						It("returns zero when none of the ids exist", func() {
							ids := []string{dataRawTest.RandomDataRawID(), dataRawTest.RandomDataRawID()}
							count, err := store.DeleteMultiple(ctx, ids)
							Expect(err).ToNot(HaveOccurred())
							Expect(count).To(BeZero())

							// Other documents not affected
							total, err := mongoCollection.CountDocuments(context.Background(), bson.M{})
							Expect(err).ToNot(HaveOccurred())
							Expect(total).To(Equal(int64(3)))
						})

						It("returns the count of deleted documents and leaves others intact", func() {
							ids := []string{
								dataRawStoreStructuredMongo.IDFromObjectIDAndDate(documents[0].ID, documents[0].CreatedTime),
								dataRawStoreStructuredMongo.IDFromObjectIDAndDate(documents[2].ID, documents[2].CreatedTime),
							}

							count, err := store.DeleteMultiple(ctx, ids)
							Expect(err).ToNot(HaveOccurred())
							Expect(count).To(Equal(2))

							remaining, err := mongoCollection.CountDocuments(context.Background(), bson.M{})
							Expect(err).ToNot(HaveOccurred())
							Expect(remaining).To(Equal(int64(1)))

							logger.AssertDebug("DeleteMultiple", log.Fields{"ids": ids})
						})
					})
				})

				Context("DeleteAllByDataSetID", func() {
					var dataSetID string

					BeforeEach(func() {
						dataSetID = dataTest.RandomDataSetID()
					})

					It("returns an error when the context is missing", func() {
						count, err := store.DeleteAllByDataSetID(context.Context(nil), userID, dataSetID)
						errorsTest.ExpectEqual(err, errors.New("context is missing"))
						Expect(count).To(BeZero())
					})

					It("returns an error when the user id is missing", func() {
						count, err := store.DeleteAllByDataSetID(ctx, "", dataSetID)
						errorsTest.ExpectEqual(err, errors.New("user id is missing"))
						Expect(count).To(BeZero())
					})

					It("returns an error when the user id is invalid", func() {
						count, err := store.DeleteAllByDataSetID(ctx, "invalid", dataSetID)
						errorsTest.ExpectEqual(err, errors.New("user id is invalid"))
						Expect(count).To(BeZero())
					})

					It("returns an error when the data set id is missing", func() {
						count, err := store.DeleteAllByDataSetID(ctx, userID, "")
						errorsTest.ExpectEqual(err, errors.New("data set id is missing"))
						Expect(count).To(BeZero())
					})

					It("returns an error when the data set id is invalid", func() {
						count, err := store.DeleteAllByDataSetID(ctx, userID, "invalid")
						errorsTest.ExpectEqual(err, errors.New("data set id is invalid"))
						Expect(count).To(BeZero())
					})

					Context("with data", func() {
						BeforeEach(func() {
							documents := []*dataRawStoreStructuredMongo.Document{
								dataRawStoreStructuredMongoTest.RandomDocumentWithUserIDAndDataSetID(userID, dataSetID, test.RandomOptionals()),
								dataRawStoreStructuredMongoTest.RandomDocumentWithUserIDAndDataSetID(userID, dataSetID, test.RandomOptionals()),
								dataRawStoreStructuredMongoTest.RandomDocumentWithUserIDAndDataSetID(userID, dataTest.RandomDataSetID(), test.RandomOptionals()),
								dataRawStoreStructuredMongoTest.RandomDocumentWithUserIDAndDataSetID(userTest.RandomUserID(), dataSetID, test.RandomOptionals()),
							}
							_, err := mongoCollection.InsertMany(context.Background(), test.AsAnyArray(documents))
							Expect(err).ToNot(HaveOccurred())
						})

						It("returns zero when no matching documents exist by user id", func() {
							anotherUserID := userTest.RandomUserID()

							count, err := store.DeleteAllByDataSetID(ctx, anotherUserID, dataSetID)
							Expect(err).ToNot(HaveOccurred())
							Expect(count).To(BeZero())

							// Other documents not affected
							total, err := mongoCollection.CountDocuments(context.Background(), bson.M{})
							Expect(err).ToNot(HaveOccurred())
							Expect(total).To(Equal(int64(4)))

							logger.AssertDebug("DeleteAllByDataSetID", log.Fields{"userId": anotherUserID, "dataSetId": dataSetID})
						})

						It("returns zero when no matching documents exist by data set id", func() {
							anotherDataSetID := dataTest.RandomDataSetID()

							count, err := store.DeleteAllByDataSetID(ctx, userID, anotherDataSetID)
							Expect(err).ToNot(HaveOccurred())
							Expect(count).To(BeZero())

							// Other documents not affected
							total, err := mongoCollection.CountDocuments(context.Background(), bson.M{})
							Expect(err).ToNot(HaveOccurred())
							Expect(total).To(Equal(int64(4)))

							logger.AssertDebug("DeleteAllByDataSetID", log.Fields{"userId": userID, "dataSetId": anotherDataSetID})
						})

						It("deletes only matching documents and returns the count", func() {
							count, err := store.DeleteAllByDataSetID(ctx, userID, dataSetID)
							Expect(err).ToNot(HaveOccurred())
							Expect(count).To(Equal(2))

							remaining, err := mongoCollection.CountDocuments(context.Background(), bson.M{"userId": userID, "dataSetId": dataSetID})
							Expect(err).ToNot(HaveOccurred())
							Expect(remaining).To(BeZero())

							// Other documents not affected
							total, err := mongoCollection.CountDocuments(context.Background(), bson.M{})
							Expect(err).ToNot(HaveOccurred())
							Expect(total).To(Equal(int64(2)))

							logger.AssertDebug("DeleteAllByDataSetID", log.Fields{"userId": userID, "dataSetId": dataSetID})
						})
					})
				})

				Context("DeleteAllByUserID", func() {
					It("returns an error when the context is missing", func() {
						count, err := store.DeleteAllByUserID(context.Context(nil), userID)
						errorsTest.ExpectEqual(err, errors.New("context is missing"))
						Expect(count).To(BeZero())
					})

					It("returns an error when the user id is missing", func() {
						count, err := store.DeleteAllByUserID(ctx, "")
						errorsTest.ExpectEqual(err, errors.New("user id is missing"))
						Expect(count).To(BeZero())
					})

					It("returns an error when the user id is invalid", func() {
						count, err := store.DeleteAllByUserID(ctx, "invalid")
						errorsTest.ExpectEqual(err, errors.New("user id is invalid"))
						Expect(count).To(BeZero())
					})

					Context("with data", func() {
						var otherUserID string

						BeforeEach(func() {
							otherUserID = userTest.RandomUserID()
							documents := []*dataRawStoreStructuredMongo.Document{
								dataRawStoreStructuredMongoTest.RandomDocumentWithUserIDAndDataSetID(userID, dataTest.RandomDataSetID(), test.RandomOptionals()),
								dataRawStoreStructuredMongoTest.RandomDocumentWithUserIDAndDataSetID(userID, dataTest.RandomDataSetID(), test.RandomOptionals()),
								dataRawStoreStructuredMongoTest.RandomDocumentWithUserIDAndDataSetID(otherUserID, dataTest.RandomDataSetID(), test.RandomOptionals()),
								dataRawStoreStructuredMongoTest.RandomDocumentWithUserIDAndDataSetID(otherUserID, dataTest.RandomDataSetID(), test.RandomOptionals()),
							}
							_, err := mongoCollection.InsertMany(context.Background(), test.AsAnyArray(documents))
							Expect(err).ToNot(HaveOccurred())
						})

						It("returns zero when no matching documents exist", func() {
							anotherUserID := userTest.RandomUserID()

							count, err := store.DeleteAllByUserID(ctx, anotherUserID)
							Expect(err).ToNot(HaveOccurred())
							Expect(count).To(BeZero())

							remaining, err := mongoCollection.CountDocuments(context.Background(), bson.M{"userId": userID})
							Expect(err).ToNot(HaveOccurred())
							Expect(remaining).To(Equal(int64(2)))

							// Other user documents not affected
							otherRemaining, err := mongoCollection.CountDocuments(context.Background(), bson.M{})
							Expect(err).ToNot(HaveOccurred())
							Expect(otherRemaining).To(Equal(int64(4)))

							logger.AssertDebug("DeleteAllByUserID", log.Fields{"userId": anotherUserID})
						})

						It("deletes only the user documents and returns the count", func() {
							count, err := store.DeleteAllByUserID(ctx, userID)
							Expect(err).ToNot(HaveOccurred())
							Expect(count).To(Equal(2))

							remaining, err := mongoCollection.CountDocuments(context.Background(), bson.M{"userId": userID})
							Expect(err).ToNot(HaveOccurred())
							Expect(remaining).To(BeZero())

							// Other user documents not affected
							otherRemaining, err := mongoCollection.CountDocuments(context.Background(), bson.M{})
							Expect(err).ToNot(HaveOccurred())
							Expect(otherRemaining).To(Equal(int64(2)))

							logger.AssertDebug("DeleteAllByUserID", log.Fields{"userId": userID})
						})
					})
				})
			})
		})
	})

	Context("Document", func() {
		var document *dataRawStoreStructuredMongo.Document

		BeforeEach(func() {
			document = dataRawStoreStructuredMongoTest.RandomDocument(test.RandomOptionals())
		})

		Context("AsRaw", func() {
			It("returns the expected", func() {
				Expect(document.AsRaw()).To(PointTo(MatchAllFields(Fields{
					"ID":             Equal(dataRawStoreStructuredMongo.IDFromObjectIDAndDate(document.ID, document.CreatedTime)),
					"UserID":         Equal(document.UserID),
					"DataSetID":      Equal(document.DataSetID),
					"Metadata":       Equal(document.Metadata),
					"DigestMD5":      Equal(document.DigestMD5),
					"DigestSHA256":   Equal(document.DigestSHA256),
					"MediaType":      Equal(document.MediaType),
					"Size":           Equal(document.Size),
					"ProcessedTime":  Equal(document.ProcessedTime),
					"ArchivableTime": Equal(document.ArchivableTime),
					"ArchivedTime":   Equal(document.ArchivedTime),
					"CreatedTime":    Equal(document.CreatedTime),
					"ModifiedTime":   Equal(document.ModifiedTime),
					"Revision":       Equal(document.Revision),
				})))
			})
		})

		Context("AsRaw with nested metadata", func() {
			It("returns nested arrays as slices", func() {
				document.Metadata = map[string]any{"array": bson.A{map[string]any{"array": bson.A{"value"}}}}
				Expect(document.AsRaw().Metadata).To(Equal(map[string]any{"array": []any{map[string]any{"array": []any{"value"}}}}))
			})
		})

		Context("AsContent", func() {
			It("returns content with uncompressed data when Compressed is false", func() {
				expectedData := test.RandomBytes()

				document.Compressed = false
				document.Data = bsonPrimitive.Binary{Data: expectedData}

				content := document.AsContent()
				Expect(content).ToNot(BeNil())
				Expect(content.DigestMD5).To(Equal(document.DigestMD5))
				Expect(content.DigestSHA256).To(Equal(document.DigestSHA256))
				Expect(content.MediaType).To(Equal(document.MediaType))
				Expect(content.ReadCloser).ToNot(BeNil())
				defer content.ReadCloser.Close()

				data, err := io.ReadAll(content.ReadCloser)
				Expect(err).ToNot(HaveOccurred())
				Expect(data).To(Equal(expectedData))
			})

			It("returns decompressed content when Compressed is true", func() {
				expectedData := test.RandomBytes()

				document.Compressed = true
				document.Data = bsonPrimitive.Binary{Data: compressTest.Compress(expectedData)}

				content := document.AsContent()
				Expect(content).ToNot(BeNil())
				Expect(content.DigestMD5).To(Equal(document.DigestMD5))
				Expect(content.DigestSHA256).To(Equal(document.DigestSHA256))
				Expect(content.MediaType).To(Equal(document.MediaType))
				Expect(content.ReadCloser).ToNot(BeNil())
				defer content.ReadCloser.Close()

				data, err := io.ReadAll(content.ReadCloser)
				Expect(err).ToNot(HaveOccurred())
				Expect(data).To(Equal(expectedData))
			})
		})
	})

	Context("Documents", func() {
		Context("AsRaw", func() {
			It("returns nil when documents is nil", func() {
				var documents dataRawStoreStructuredMongo.Documents
				Expect(documents.AsRaw()).To(BeNil())
			})

			It("returns empty slice when documents is empty", func() {
				documents := dataRawStoreStructuredMongo.Documents{}
				raws := documents.AsRaw()
				Expect(raws).ToNot(BeNil())
				Expect(raws).To(BeEmpty())
			})

			It("returns the expected Raws", func() {
				documents := make(dataRawStoreStructuredMongo.Documents, test.RandomIntFromRange(1, 5))
				expectedRaws := make([]*dataRaw.Raw, len(documents))
				for index := range documents {
					documents[index] = dataRawStoreStructuredMongoTest.RandomDocument(test.RandomOptionals())
					expectedRaws[index] = documents[index].AsRaw()
				}
				raws := documents.AsRaw()
				Expect(raws).To(Equal(expectedRaws))
			})
		})
	})

	Context("ObjectIDsFromIDs", func() {
		It("returns nil when ids is nil", func() {
			result, err := dataRawStoreStructuredMongo.ObjectIDsFromIDs(nil)
			Expect(err).ToNot(HaveOccurred())
			Expect(result).To(BeNil())
		})

		It("returns an error when an id is missing", func() {
			ids := []string{dataRawTest.RandomDataRawID(), "", dataRawTest.RandomDataRawID()}
			result, err := dataRawStoreStructuredMongo.ObjectIDsFromIDs(ids)
			errorsTest.ExpectEqual(err, errors.New("id is missing"))
			Expect(result).To(BeNil())
		})

		It("returns an error when an id is invalid", func() {
			ids := []string{dataRawTest.RandomDataRawID(), "invalid"}
			result, err := dataRawStoreStructuredMongo.ObjectIDsFromIDs(ids)
			errorsTest.ExpectEqual(err, errors.New("id is invalid"))
			Expect(result).To(BeNil())
		})

		It("returns the expected ObjectIDs for valid ids", func() {
			expectedObjectIDs := make([]bsonPrimitive.ObjectID, test.RandomIntFromRange(1, 5))
			ids := make([]string, len(expectedObjectIDs))
			for index := range ids {
				expectedObjectIDs[index] = bsonPrimitive.NewObjectID()
				ids[index] = dataRawStoreStructuredMongo.IDFromObjectIDAndDate(expectedObjectIDs[index], test.RandomTime())
			}
			result, err := dataRawStoreStructuredMongo.ObjectIDsFromIDs(ids)
			Expect(err).ToNot(HaveOccurred())
			Expect(result).To(Equal(expectedObjectIDs))
		})
	})

	Context("ObjectIDAndDateFromID", func() {
		It("returns an error when id is missing", func() {
			objectID, date, err := dataRawStoreStructuredMongo.ObjectIDAndDateFromID("")
			errorsTest.ExpectEqual(err, errors.New("id is missing"))
			Expect(objectID).To(Equal(bsonPrimitive.NilObjectID))
			Expect(date).To(Equal(time.Time{}))
		})

		It("returns an error when id has no separator", func() {
			objectID, date, err := dataRawStoreStructuredMongo.ObjectIDAndDateFromID("invalid")
			errorsTest.ExpectEqual(err, errors.New("id is invalid"))
			Expect(objectID).To(Equal(bsonPrimitive.NilObjectID))
			Expect(date).To(Equal(time.Time{}))
		})

		It("returns an error when the first part is not a valid ObjectID", func() {
			objectID, date, err := dataRawStoreStructuredMongo.ObjectIDAndDateFromID("invalid:2024-01-15")
			errorsTest.ExpectEqual(err, errors.New("id is invalid"))
			Expect(objectID).To(Equal(bsonPrimitive.NilObjectID))
			Expect(date).To(Equal(time.Time{}))
		})

		It("returns an error when the second part is not a valid date", func() {
			objectIDHex := bsonPrimitive.NewObjectID().Hex()
			objectID, date, err := dataRawStoreStructuredMongo.ObjectIDAndDateFromID(objectIDHex + ":not-a-date")
			errorsTest.ExpectEqual(err, errors.New("id is invalid"))
			Expect(objectID).To(Equal(bsonPrimitive.NilObjectID))
			Expect(date).To(Equal(time.Time{}))
		})

		It("returns the correct ObjectID and date for a valid id", func() {
			expectedObjectID := bsonPrimitive.NewObjectID()
			expectedDate := test.RandomTime()
			id := dataRawStoreStructuredMongo.IDFromObjectIDAndDate(expectedObjectID, expectedDate)
			objectID, date, err := dataRawStoreStructuredMongo.ObjectIDAndDateFromID(id)
			Expect(err).ToNot(HaveOccurred())
			Expect(objectID).To(Equal(expectedObjectID))
			Expect(date).To(Equal(expectedDate.UTC().Truncate(24 * time.Hour)))
		})
	})

	Context("IDFromObjectIDAndDate", func() {
		It("returns expected", func() {
			objectID := bsonPrimitive.NewObjectID()
			date := test.RandomTime()
			id := dataRawStoreStructuredMongo.IDFromObjectIDAndDate(objectID, date)
			Expect(id).To(Equal(fmt.Sprintf("%s:%s", objectID.Hex(), date.UTC().Format(time.DateOnly))))
		})

		It("round trip as expected through ObjectIDAndDateFromID", func() {
			originalObjectID := bsonPrimitive.NewObjectID()
			originalDate := test.RandomTime()
			id := dataRawStoreStructuredMongo.IDFromObjectIDAndDate(originalObjectID, originalDate)
			parsedObjectID, parsedDate, err := dataRawStoreStructuredMongo.ObjectIDAndDateFromID(id)
			Expect(err).ToNot(HaveOccurred())
			Expect(parsedObjectID).To(Equal(originalObjectID))
			Expect(parsedDate).To(Equal(originalDate.UTC().Truncate(24 * time.Hour)))
		})
	})
})
