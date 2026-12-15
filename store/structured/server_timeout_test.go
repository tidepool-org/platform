package structured_test

import (
	"context"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	storeStructured "github.com/tidepool-org/platform/store/structured"
)

var _ = Describe("ServerTimeout", func() {
	It("returns the server timeout of the context", func() {
		timeout, ok := storeStructured.ServerTimeoutFromContext(storeStructured.NewContextWithServerTimeout(context.Background(), time.Minute))
		Expect(ok).To(BeTrue())
		Expect(timeout).To(Equal(time.Minute))
	})

	It("returns none for a context without one", func() {
		_, ok := storeStructured.ServerTimeoutFromContext(context.Background())
		Expect(ok).To(BeFalse())
	})

	It("returns none for a timeout that is not positive", func() {
		_, ok := storeStructured.ServerTimeoutFromContext(storeStructured.NewContextWithServerTimeout(context.Background(), 0))
		Expect(ok).To(BeFalse())
	})
})
