package mongo_test

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/gstruct"
	"go.mongodb.org/mongo-driver/mongo/options"

	storeStructuredMongo "github.com/tidepool-org/platform/store/structured/mongo"
	storeStructuredMongoTest "github.com/tidepool-org/platform/store/structured/mongo/test"
)

var _ = Describe("ServerTimeoutClient", func() {
	It("returns an error when the client options are missing", func() {
		serverTimeoutClient, err := storeStructuredMongo.NewServerTimeoutClient(nil)
		Expect(err).To(MatchError("client options is missing"))
		Expect(serverTimeoutClient).To(BeNil())
	})

	Context("with a server timeout client", func() {
		var serverTimeoutClient *storeStructuredMongo.ServerTimeoutClient

		BeforeEach(func() {
			var err error
			serverTimeoutClient, err = storeStructuredMongo.NewServerTimeoutClient(options.Client().ApplyURI(storeStructuredMongoTest.NewConfig().AsConnectionString()))
			Expect(err).ToNot(HaveOccurred())
		})

		It("disconnects without having connected", func() {
			Expect(serverTimeoutClient.Disconnect(context.Background())).To(Succeed())
		})

		It("connects once and returns the same client until disconnected", func() {
			client, err := serverTimeoutClient.Client()
			Expect(err).ToNot(HaveOccurred())
			Expect(client.Timeout()).To(PointTo(BeZero()))
			Expect(serverTimeoutClient.Client()).To(BeIdenticalTo(client))

			Expect(serverTimeoutClient.Disconnect(context.Background())).To(Succeed())
			reconnected, err := serverTimeoutClient.Client()
			Expect(err).ToNot(HaveOccurred())
			Expect(reconnected).ToNot(BeIdenticalTo(client))
			Expect(serverTimeoutClient.Disconnect(context.Background())).To(Succeed())
		})
	})
})
