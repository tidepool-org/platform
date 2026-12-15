package mongo

import (
	"context"
	"sync"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/tidepool-org/platform/errors"
)

// ServerTimeoutClient connects on first use, so only services that write with a server timeout open it.
type ServerTimeoutClient struct {
	clientOptions *options.ClientOptions
	client        *mongo.Client
	mutex         sync.Mutex
}

func NewServerTimeoutClient(clientOptions *options.ClientOptions) (*ServerTimeoutClient, error) {
	if clientOptions == nil {
		return nil, errors.New("client options is missing")
	}

	// A timeout of zero enables client-side operation timeout, which sends maxTimeMS from the context deadline. The
	// driver does not support socket and write concern timeouts beside it, so they stay on the regular client only.
	serverTimeoutOptions := options.MergeClientOptions(clientOptions, options.Client().SetTimeout(0))
	serverTimeoutOptions.SocketTimeout = nil
	if writeConcern := serverTimeoutOptions.WriteConcern; writeConcern != nil && writeConcern.WTimeout != 0 {
		writeConcernWithoutTimeout := *writeConcern
		writeConcernWithoutTimeout.WTimeout = 0
		serverTimeoutOptions.WriteConcern = &writeConcernWithoutTimeout
	}

	return &ServerTimeoutClient{
		clientOptions: serverTimeoutOptions,
	}, nil
}

func (s *ServerTimeoutClient) Client() (*mongo.Client, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.client == nil {
		client, err := mongo.Connect(context.Background(), s.clientOptions)
		if err != nil {
			return nil, errors.Wrap(err, "unable to connect server timeout client")
		}
		s.client = client
	}
	return s.client, nil
}

func (s *ServerTimeoutClient) Disconnect(ctx context.Context) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.client == nil {
		return nil
	}
	if err := s.client.Disconnect(ctx); err != nil {
		return err
	}
	s.client = nil
	return nil
}
