package thread

import (
	"context"
	"time"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"

	"github.com/Southclaws/storyden/app/resources/post"
	"github.com/Southclaws/storyden/app/resources/post/thread_querier"
	"github.com/Southclaws/storyden/app/services/authentication/session"
)

const (
	similarWindow = 30 * 24 * time.Hour
	similarMin    = 2
	similarLimit  = 5
)

func (s *service) Similar(ctx context.Context, threadID post.ID) ([]*thread_querier.SimilarThread, error) {
	accountID, err := session.GetAccountID(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	similar, err := s.threadQuerier.ListSimilarAnswered(ctx, threadID, accountID, time.Now().Add(-similarWindow), similarLimit)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	if len(similar) < similarMin {
		return []*thread_querier.SimilarThread{}, nil
	}

	return similar, nil
}
