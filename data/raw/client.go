package raw

import (
	"context"
	"io"

	"github.com/tidepool-org/platform/sort"

	"github.com/tidepool-org/platform/page"
	"github.com/tidepool-org/platform/request"
)

//go:generate mockgen -source=client.go -destination=test/client_mocks.go -package=test -typed

type Client interface {
	// List returns the raw data the filter selects, in the order of the sorts, by created time if none.
	List(ctx context.Context, userID string, filter *Filter, sorts *sort.Sorts, pagination *page.Pagination) ([]*Raw, error)
	Create(ctx context.Context, userID string, dataSetID string, create *Create, data io.Reader) (*Raw, error)
	Get(ctx context.Context, id string, condition *request.Condition) (*Raw, error)
	GetContent(ctx context.Context, id string, condition *request.Condition) (*Content, error)
	Update(ctx context.Context, id string, condition *request.Condition, update *Update) (*Raw, error)
	Delete(ctx context.Context, id string, condition *request.Condition) (*Raw, error)
	DeleteMultiple(ctx context.Context, ids []string) (int, error)
	DeleteAllByDataSetID(ctx context.Context, userID string, dataSetID string) (int, error)
	DeleteAllByUserID(ctx context.Context, userID string) (int, error)
}
