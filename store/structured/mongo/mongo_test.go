package mongo_test

import (
	"context"
	"sync"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/event"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/writeconcern"

	"github.com/tidepool-org/platform/pointer"
	storeStructured "github.com/tidepool-org/platform/store/structured"
	storeStructuredMongo "github.com/tidepool-org/platform/store/structured/mongo"
	storeStructuredMongoTest "github.com/tidepool-org/platform/store/structured/mongo/test"
)

var _ = Describe("Mongo", Label("mongodb", "slow", "integration"), func() {
	Context("Store", func() {
		var config *storeStructuredMongo.Config
		var store *storeStructuredMongo.Store
		var repository *storeStructuredMongo.Repository
		// unusedIPs for testing error paths. These IPs are defined in
		// TEST-NET-3, for documentation and examples, so in theory they
		// should be unused. Details at:
		// https://datatracker.ietf.org/doc/html/rfc5737
		unusedIPs := []string{
			"203.0.113.2", "203.0.113.3",
		}

		Context("NewStore", func() {
			BeforeEach(func() {
				config = storeStructuredMongoTest.NewConfig()
			})

			AfterEach(func() {
				if store != nil {
					err := store.Terminate(context.Background())
					Expect(err).ToNot(HaveOccurred())
				}
			})

			It("returns an error if the config is missing", func() {
				var err error
				store, err = storeStructuredMongo.NewStore(nil)
				Expect(err).To(MatchError("database config is empty"))
				Expect(store).To(BeNil())
			})

			It("returns an error if the config is invalid", func() {
				config.Addresses = nil
				var err error
				store, err = storeStructuredMongo.NewStore(config)
				Expect(err).To(MatchError("connection options are invalid; error parsing uri: must have at least 1 host"))
				Expect(store).To(BeNil())
			})

			It("returns an error if the addresses are not reachable", func() {
				var err error
				clientOptions := options.Client()
				clientOptions.SetTimeout(time.Millisecond)
				clientOptions.SetSocketTimeout(time.Millisecond)
				clientOptions.SetServerSelectionTimeout(time.Millisecond)
				clientOptions.SetConnectTimeout(time.Millisecond)
				config.Addresses = unusedIPs
				store, err = storeStructuredMongo.NewStoreFromClient(config, clientOptions)
				Expect(store).ToNot(BeNil())
				Expect(err).ToNot(HaveOccurred())
				// We can't compare the exact error here, since different OSes display slightly different errors
				err = store.Ping(context.Background())
				Expect(err).To(HaveOccurred())
			})

			It("returns the correct status if the addresses are not reachable", func() {
				var err error
				clientOptions := options.Client()
				clientOptions.SetTimeout(time.Millisecond)
				clientOptions.SetSocketTimeout(time.Millisecond)
				clientOptions.SetServerSelectionTimeout(time.Millisecond)
				clientOptions.SetConnectTimeout(time.Millisecond)
				config.Addresses = unusedIPs
				store, err = storeStructuredMongo.NewStoreFromClient(config, clientOptions)
				Expect(store).ToNot(BeNil())
				Expect(err).ToNot(HaveOccurred())
				status := store.Status(context.Background())
				Expect(status).ToNot(BeNil())
				Expect(status.Ping).To(Equal("FAILED"))
			})

			It("returns an error if the username or password is invalid", func() {
				config.Username = pointer.FromString("username")
				config.Password = pointer.FromString("password")
				var err error
				store, err = storeStructuredMongo.NewStore(config)
				Expect(store).ToNot(BeNil())
				Expect(err).ToNot(HaveOccurred())
				err = store.Ping(context.Background())
				Expect(err).To(MatchError(`connection() error occurred during connection handshake: auth error: sasl conversation error: unable to authenticate using mechanism "SCRAM-SHA-1": (AuthenticationFailed) Authentication failed.`))
			})

			It("returns no error if successful", func() {
				var err error
				store, err = storeStructuredMongo.NewStore(config)
				Expect(err).ToNot(HaveOccurred())
				Expect(store).ToNot(BeNil())
			})
		})

		Context("with a new store", func() {
			BeforeEach(func() {
				store = storeStructuredMongoTest.GetSuiteStore()
			})

			Context("Status", func() {
				It("returns the appropriate status when initialized", func() {
					status := store.Status(context.Background())
					Expect(status).ToNot(BeNil())
					Expect(status.Ping).To(Equal("OK"))
				})
			})

			Context("GetRepository", func() {
				It("returns a new repository if no repository specified", func() {
					repository = store.GetRepository("")
					Expect(repository).ToNot(BeNil())
				})

				It("returns successfully", func() {
					repository = store.GetRepository("test")
					Expect(repository).ToNot(BeNil())
				})
			})

			Context("with a new repository", func() {
				BeforeEach(func() {
					repository = store.GetRepository("test")
					Expect(repository).ToNot(BeNil())
				})

				Context("CreateAllIndexes", func() {
					It("returns an error if the index is invalid", func() {
						Expect(repository.CreateAllIndexes(context.Background(), []mongo.IndexModel{{}})).To(MatchError("unable to create indexes; index model keys cannot be nil"))
					})

					It("returns successfully with nil indexes", func() {
						Expect(repository.CreateAllIndexes(context.Background(), nil)).To(Succeed())
					})

					It("returns successfully with empty indexes", func() {
						Expect(repository.CreateAllIndexes(context.Background(), []mongo.IndexModel{})).To(Succeed())
					})

					It("returns successfully with multiple indexes", func() {
						Expect(repository.CreateAllIndexes(context.Background(), []mongo.IndexModel{
							{
								Keys: bson.D{{Key: "one", Value: 1}},
								Options: options.Index().
									SetUnique(true).
									SetBackground(true),
							},
							{
								Keys: bson.D{{Key: "two", Value: 1}},
								Options: options.Index().
									SetBackground(true),
							},
							{
								Keys: bson.D{{Key: "three", Value: 1}},
							},
						})).To(Succeed())
					})
				})

				DescribeTable("ConstructUpdate",
					func(set bson.M, unset bson.M, operators []map[string]bson.M, expected bson.M) {
						Expect(repository.ConstructUpdate(set, unset, operators...)).To(Equal(expected))
					},
					Entry("where set is nil and unset is nil", nil, nil, nil, nil),
					Entry("where set is empty and unset is nil", bson.M{}, nil, nil, nil),
					Entry("where set is nil and unset is empty", nil, bson.M{}, nil, nil),
					Entry("where set is empty and unset is empty", bson.M{}, bson.M{}, nil, nil),
					Entry("where set is present and unset is nil", bson.M{"one": "alpha", "two": true}, nil, nil, bson.M{"$set": bson.M{"one": "alpha", "two": true}, "$inc": bson.M{"revision": 1}}),
					Entry("where set is present and unset is empty", bson.M{"one": "alpha", "two": true}, bson.M{}, nil, bson.M{"$set": bson.M{"one": "alpha", "two": true}, "$inc": bson.M{"revision": 1}}),
					Entry("where set is nil and unset is present", nil, bson.M{"three": "charlie", "four": false}, nil, bson.M{"$unset": bson.M{"three": "charlie", "four": false}, "$inc": bson.M{"revision": 1}}),
					Entry("where set is empty and unset is present", bson.M{}, bson.M{"three": "charlie", "four": false}, nil, bson.M{"$unset": bson.M{"three": "charlie", "four": false}, "$inc": bson.M{"revision": 1}}),
					Entry("where set is present and unset is present", bson.M{"one": "alpha", "two": true}, bson.M{"three": "charlie", "four": false}, nil, bson.M{"$set": bson.M{"one": "alpha", "two": true}, "$unset": bson.M{"three": "charlie", "four": false}, "$inc": bson.M{"revision": 1}}),
					Entry("where operators are present", bson.M{"one": "alpha", "two": true}, bson.M{"three": "charlie", "four": false}, []map[string]bson.M{{"$inc": {"alpha": -1}}, {"$unset": {"four": true}}, {"$set": {"two": false}}}, bson.M{"$set": bson.M{"one": "alpha", "two": false}, "$unset": bson.M{"three": "charlie", "four": true}, "$inc": bson.M{"alpha": -1, "revision": 1}}),
					Entry("where operators are all empty", nil, nil, []map[string]bson.M{{"one": bson.M{}, "two": bson.M{}}}, nil),
					Entry("where operators are partially empty", nil, nil, []map[string]bson.M{{"one": bson.M{}, "two": bson.M{"three": "four"}}}, bson.M{"two": bson.M{"three": "four"}, "$inc": bson.M{"revision": 1}}),
				)
			})
		})

		Context("with a store recording the commands it sends", func() {
			var mutex sync.Mutex
			var commands map[string][]bson.Raw
			var clientOptions *options.ClientOptions
			var ctx context.Context

			BeforeEach(func() {
				commands = map[string][]bson.Raw{}
				monitor := &event.CommandMonitor{
					Started: func(_ context.Context, started *event.CommandStartedEvent) {
						mutex.Lock()
						defer mutex.Unlock()
						commands[started.CommandName] = append(commands[started.CommandName], started.Command)
					},
				}
				clientOptions = options.Client().SetMonitor(monitor)
			})

			JustBeforeEach(func() {
				var err error
				store, err = storeStructuredMongo.NewStoreFromClient(storeStructuredMongoTest.NewConfig(), clientOptions)
				Expect(err).ToNot(HaveOccurred())
				repository = store.GetRepository("test")
				ctx = context.Background()
				_, err = repository.InsertOne(ctx, bson.M{"_id": "existing", "count": 0})
				Expect(err).ToNot(HaveOccurred())
				mutex.Lock()
				defer mutex.Unlock()
				commands = map[string][]bson.Raw{}
			})

			AfterEach(func() {
				Expect(repository.Drop(context.Background())).To(Succeed())
				Expect(store.Terminate(context.Background())).To(Succeed())
			})

			// maxTimesMS is the maxTimeMS of each command sent by name, or nil where a command was sent without one
			maxTimesMS := func(commandName string) []any {
				mutex.Lock()
				defer mutex.Unlock()
				var maxTimes []any
				for _, command := range commands[commandName] {
					if value, err := command.LookupErr("maxTimeMS"); err == nil {
						maxTimes = append(maxTimes, value.AsInt64())
					} else {
						maxTimes = append(maxTimes, nil)
					}
				}
				return maxTimes
			}

			writes := []TableEntry{
				Entry("InsertOne", "insert", func(ctx context.Context) error {
					_, err := repository.InsertOne(ctx, bson.M{"count": 1})
					return err
				}),
				Entry("InsertMany", "insert", func(ctx context.Context) error {
					_, err := repository.InsertMany(ctx, []any{bson.M{"count": 1}, bson.M{"count": 2}})
					return err
				}),
				Entry("UpdateOne", "update", func(ctx context.Context) error {
					_, err := repository.UpdateOne(ctx, bson.M{"_id": "existing"}, bson.M{"$inc": bson.M{"count": 1}})
					return err
				}),
				Entry("UpdateMany", "update", func(ctx context.Context) error {
					_, err := repository.UpdateMany(ctx, bson.M{}, bson.M{"$inc": bson.M{"count": 1}})
					return err
				}),
				Entry("UpdateByID", "update", func(ctx context.Context) error {
					_, err := repository.UpdateByID(ctx, "existing", bson.M{"$inc": bson.M{"count": 1}})
					return err
				}),
				Entry("ReplaceOne", "update", func(ctx context.Context) error {
					_, err := repository.ReplaceOne(ctx, bson.M{"_id": "existing"}, bson.M{"count": 9})
					return err
				}),
				Entry("DeleteOne", "delete", func(ctx context.Context) error {
					_, err := repository.DeleteOne(ctx, bson.M{"_id": "existing"})
					return err
				}),
				Entry("DeleteMany", "delete", func(ctx context.Context) error {
					_, err := repository.DeleteMany(ctx, bson.M{})
					return err
				}),
				Entry("BulkWrite", "insert", func(ctx context.Context) error {
					_, err := repository.BulkWrite(ctx, []mongo.WriteModel{mongo.NewInsertOneModel().SetDocument(bson.M{"count": 1})})
					return err
				}),
				Entry("FindOneAndUpdate", "findAndModify", func(ctx context.Context) error {
					return repository.FindOneAndUpdate(ctx, bson.M{"_id": "existing"}, bson.M{"$inc": bson.M{"count": 1}}).Err()
				}),
				Entry("FindOneAndReplace", "findAndModify", func(ctx context.Context) error {
					return repository.FindOneAndReplace(ctx, bson.M{"_id": "existing"}, bson.M{"count": 9}).Err()
				}),
				Entry("FindOneAndDelete", "findAndModify", func(ctx context.Context) error {
					return repository.FindOneAndDelete(ctx, bson.M{"_id": "existing"}).Err()
				}),
			}

			DescribeTable("sends a write without maxTimeMS when the context has no server timeout",
				func(commandName string, write func(ctx context.Context) error) {
					Expect(write(ctx)).To(Succeed())
					Expect(maxTimesMS(commandName)).To(HaveExactElements(BeNil()))
				},
				writes,
			)

			DescribeTable("sends a write with a maxTimeMS within the server timeout",
				func(commandName string, write func(ctx context.Context) error) {
					Expect(write(storeStructured.NewContextWithServerTimeout(ctx, 5*time.Second))).To(Succeed())
					Expect(maxTimesMS(commandName)).To(HaveExactElements(SatisfyAll(BeNumerically(">", 4000), BeNumerically("<=", 5000))))
				},
				writes,
			)

			It("sends a write with a maxTimeMS within the deadline of the context when sooner than the server timeout", func() {
				ctx, cancel := context.WithTimeout(storeStructured.NewContextWithServerTimeout(ctx, time.Minute), 5*time.Second)
				defer cancel()
				_, err := repository.InsertOne(ctx, bson.M{"count": 1})
				Expect(err).ToNot(HaveOccurred())
				Expect(maxTimesMS("insert")).To(HaveExactElements(SatisfyAll(BeNumerically(">", 4000), BeNumerically("<=", 5000))))
			})

			It("sends a read without maxTimeMS when the context has a server timeout", func() {
				Expect(repository.FindOne(storeStructured.NewContextWithServerTimeout(ctx, 5*time.Second), bson.M{"_id": "existing"}).Err()).To(Succeed())
				Expect(maxTimesMS("find")).To(HaveExactElements(BeNil()))
			})

			It("has the server stop a write that runs past the server timeout", func() {
				_, err := repository.UpdateOne(storeStructured.NewContextWithServerTimeout(ctx, 200*time.Millisecond),
					bson.M{"_id": "existing", "$where": "sleep(1000) || true"}, bson.M{"$inc": bson.M{"count": 1}})
				Expect(mongo.IsTimeout(err)).To(BeTrue())
				time.Sleep(time.Second)
				var document bson.M
				Expect(repository.FindOne(ctx, bson.M{"_id": "existing"}).Decode(&document)).To(Succeed())
				Expect(document).To(HaveKeyWithValue("count", BeNumerically("==", 0)))
			})

			Context("Aggregate", func() {
				var merged *storeStructuredMongo.Repository

				match := bson.M{"$match": bson.M{"_id": "existing"}}

				JustBeforeEach(func() {
					merged = store.GetRepository("test_merged")
				})

				AfterEach(func() {
					Expect(merged.Drop(context.Background())).To(Succeed())
				})

				It("sends an aggregate that reads without maxTimeMS when the context has a server timeout", func() {
					cursor, err := repository.Aggregate(storeStructured.NewContextWithServerTimeout(ctx, 5*time.Second), bson.A{match})
					Expect(err).ToNot(HaveOccurred())
					Expect(cursor.Close(ctx)).To(Succeed())
					Expect(maxTimesMS("aggregate")).To(HaveExactElements(BeNil()))
				})

				It("sends an aggregate that writes when the context has no server timeout", func() {
					_, err := repository.Aggregate(ctx, bson.A{match, bson.M{"$merge": bson.M{"into": merged.Name()}}})
					Expect(err).ToNot(HaveOccurred())
					Expect(maxTimesMS("aggregate")).To(HaveExactElements(BeNil()))
					Expect(merged.CountDocuments(ctx, bson.M{})).To(BeEquivalentTo(1))
				})

				It("keeps a maxTimeMS the caller set", func() {
					cursor, err := repository.Aggregate(storeStructured.NewContextWithServerTimeout(ctx, 5*time.Second), bson.A{match}, options.Aggregate().SetMaxTime(7*time.Second))
					Expect(err).ToNot(HaveOccurred())
					Expect(cursor.Close(ctx)).To(Succeed())
					Expect(maxTimesMS("aggregate")).To(HaveExactElements(BeNumerically("==", 7000)))
				})

				DescribeTable("refuses an aggregate that writes when the context has a server timeout",
					func(pipeline func(into string) any) {
						cursor, err := repository.Aggregate(storeStructured.NewContextWithServerTimeout(ctx, 5*time.Second), pipeline(merged.Name()))
						Expect(err).To(MatchError("aggregate with an output stage is not supported with a server timeout"))
						Expect(cursor).To(BeNil())
						Expect(maxTimesMS("aggregate")).To(BeEmpty())
						Expect(merged.CountDocuments(ctx, bson.M{})).To(BeZero())
					},
					Entry("$merge in a bson.A", func(into string) any {
						return bson.A{match, bson.M{"$merge": bson.M{"into": into}}}
					}),
					Entry("$out in a []bson.M", func(into string) any {
						return []bson.M{match, {"$out": into}}
					}),
					Entry("$merge in a mongo.Pipeline", func(into string) any {
						return mongo.Pipeline{{{Key: "$match", Value: bson.M{"_id": "existing"}}}, {{Key: "$merge", Value: bson.M{"into": into}}}}
					}),
				)
			})

			Context("NewRepository", func() {
				var serverTimeoutClient *storeStructuredMongo.ServerTimeoutClient

				BeforeEach(func() {
					var err error
					serverTimeoutClient, err = storeStructuredMongo.NewServerTimeoutClient(clientOptions)
					Expect(err).ToNot(HaveOccurred())
				})

				AfterEach(func() {
					Expect(serverTimeoutClient.Disconnect(context.Background())).To(Succeed())
				})

				It("returns an error when the collection is missing", func() {
					repository, err := storeStructuredMongo.NewRepository(nil, serverTimeoutClient)
					Expect(err).To(MatchError("collection is missing"))
					Expect(repository).To(BeNil())
				})

				It("returns an error when the server timeout client is missing", func() {
					repository, err := storeStructuredMongo.NewRepository(store.GetCollection("test"), nil)
					Expect(err).To(MatchError("server timeout client is missing"))
					Expect(repository).To(BeNil())
				})

				It("returns a repository that sends a write with a maxTimeMS within the server timeout", func() {
					repository, err := storeStructuredMongo.NewRepository(store.GetCollection("test"), serverTimeoutClient)
					Expect(err).ToNot(HaveOccurred())
					_, err = repository.InsertOne(storeStructured.NewContextWithServerTimeout(ctx, 5*time.Second), bson.M{"count": 1})
					Expect(err).ToNot(HaveOccurred())
					Expect(maxTimesMS("insert")).To(HaveExactElements(SatisfyAll(BeNumerically(">", 4000), BeNumerically("<=", 5000))))
				})
			})

			Context("with socket and write concern timeouts on the client", func() {
				BeforeEach(func() {
					writeConcern := writeconcern.Majority()
					writeConcern.WTimeout = 5 * time.Second
					// A retried write waits on the server for the write that timed out and can return its result before the socket timeout
					clientOptions.SetWriteConcern(writeConcern).SetSocketTimeout(time.Second).SetRetryWrites(false)
				})

				// writeConcerns is the write concern of each command sent by name
				writeConcerns := func(commandName string) []bson.M {
					mutex.Lock()
					defer mutex.Unlock()
					var concerns []bson.M
					for _, command := range commands[commandName] {
						var concern bson.M
						Expect(command.Lookup("writeConcern").Unmarshal(&concern)).To(Succeed())
						concerns = append(concerns, concern)
					}
					return concerns
				}

				// slowUpdate updates the existing document in about 2 seconds, past the socket timeout
				slowUpdate := func(ctx context.Context) error {
					_, err := repository.UpdateOne(ctx, bson.M{"_id": "existing", "$where": "sleep(2000) || true"}, bson.M{"$inc": bson.M{"count": 1}})
					return err
				}

				It("keeps the write concern timeout on a write without a server timeout", func() {
					_, err := repository.InsertOne(ctx, bson.M{"count": 1})
					Expect(err).ToNot(HaveOccurred())
					Expect(writeConcerns("insert")).To(HaveExactElements(Equal(bson.M{"w": "majority", "wtimeout": int64(5000)})))
				})

				It("drops the write concern timeout, keeping the rest of the write concern, on a write with a server timeout", func() {
					_, err := repository.InsertOne(storeStructured.NewContextWithServerTimeout(ctx, 5*time.Second), bson.M{"count": 1})
					Expect(err).ToNot(HaveOccurred())
					Expect(writeConcerns("insert")).To(HaveExactElements(Equal(bson.M{"w": "majority"})))
				})

				It("keeps the socket timeout on a write without a server timeout", func() {
					Expect(mongo.IsTimeout(slowUpdate(ctx))).To(BeTrue())
					// The server still finishes the update the client gave up on, which must be done before the collection can be dropped
					Eventually(func(g Gomega) {
						var document bson.M
						g.Expect(repository.FindOne(ctx, bson.M{"_id": "existing"}).Decode(&document)).To(Succeed())
						g.Expect(document).To(HaveKeyWithValue("count", BeNumerically("==", 1)))
					}).WithTimeout(10 * time.Second).WithPolling(100 * time.Millisecond).Should(Succeed())
				})

				It("drops the socket timeout on a write with a server timeout", func() {
					Expect(slowUpdate(storeStructured.NewContextWithServerTimeout(ctx, 5*time.Second))).To(Succeed())
				})
			})
		})
	})

	Context("ModifyQuery", func() {
		It("returns nil if the query is nil", func() {
			Expect(storeStructuredMongo.ModifyQuery(nil,
				func(query bson.M) bson.M {
					query["alpha"] = "bravo"
					return query
				})).To(BeNil())
		})

		It("calls the modifiers that add fields", func() {
			Expect(storeStructuredMongo.ModifyQuery(bson.M{},
				func(query bson.M) bson.M {
					query["alpha"] = "bravo"
					return query
				},
				func(query bson.M) bson.M {
					query["charlie"] = "delta"
					return query
				},
			)).To(Equal(bson.M{"alpha": "bravo", "charlie": "delta"}))
		})

		It("calls the modifiers that set fields", func() {
			Expect(storeStructuredMongo.ModifyQuery(bson.M{"alpha": "bravo"},
				func(query bson.M) bson.M {
					return bson.M{"charlie": "delta"}
				},
			)).To(Equal(bson.M{"charlie": "delta"}))
		})

		It("calls the modifiers that removes fields", func() {
			Expect(storeStructuredMongo.ModifyQuery(bson.M{"alpha": "bravo", "charlie": "delta"},
				func(query bson.M) bson.M {
					delete(query, "charlie")
					return query
				},
			)).To(Equal(bson.M{"alpha": "bravo"}))
		})
	})

	Context("NotDeleted", func() {
		It("returns nil if the query is nil", func() {
			Expect(storeStructuredMongo.NotDeleted(nil)).To(BeNil())
		})

		It("adds the deleted time field to an empty query", func() {
			Expect(storeStructuredMongo.NotDeleted(bson.M{})).To(Equal(bson.M{"deletedTime": bson.M{"$exists": false}}))
		})

		It("adds the deleted time field to a non-empty query", func() {
			Expect(storeStructuredMongo.NotDeleted(bson.M{"alpha": "bravo"})).To(Equal(bson.M{"alpha": "bravo", "deletedTime": bson.M{"$exists": false}}))
		})
	})
})
