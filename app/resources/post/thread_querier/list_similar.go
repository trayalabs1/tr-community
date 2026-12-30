package thread_querier

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/Southclaws/dt"
	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/Southclaws/fault/ftag"
	"github.com/rs/xid"

	"github.com/Southclaws/storyden/app/resources/account"
	"github.com/Southclaws/storyden/app/resources/datagraph"
	"github.com/Southclaws/storyden/app/resources/post"
	"github.com/Southclaws/storyden/internal/ent"
	ent_account "github.com/Southclaws/storyden/internal/ent/account"
	ent_membership "github.com/Southclaws/storyden/internal/ent/channelmembership"
	ent_post "github.com/Southclaws/storyden/internal/ent/post"
	ent_post_sentiment "github.com/Southclaws/storyden/internal/ent/postsentiment"
)

const topicNotApplicable = "NA"

var lineBreak = regexp.MustCompile(`(?i)<br\s*/?>|</(p|li|h[1-6]|div|blockquote)>|\n`)

const (
	likeCount    = `(select count(*) from like_posts l where l.post_id = %[1]s)`
	commentCount = `(select count(*) from posts r where r.root_post_id = %[1]s and r.deleted_at is null and r.visibility = 'published')`
)

const engagementOrder = likeCount + `
+ ` + commentCount + `
+ (select count(*) from like_posts l join posts r on r.id = l.post_id where r.root_post_id = %[1]s and r.deleted_at is null and r.visibility = 'published')
+ (select count(*) from reacts e join posts r on r.id = e.post_id where r.root_post_id = %[1]s and r.deleted_at is null and r.visibility = 'published')
desc`

type SimilarThread struct {
	ID       post.ID
	Slug     string
	Title    string
	Answer   string
	Likes    int
	Comments int
}

func (d *Querier) ListSimilarAnswered(
	ctx context.Context,
	threadID post.ID,
	viewerID account.AccountID,
	since time.Time,
	limit int,
) ([]*SimilarThread, error) {
	current, err := d.db.Post.Query().
		Where(
			ent_post.ID(xid.ID(threadID)),
			ent_post.DeletedAtIsNil(),
			ent_post.VisibilityEQ(ent_post.VisibilityPublished),
		).
		WithSentiment().
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.Internal))
	}

	s := current.Edges.Sentiment
	if s == nil || s.ScoringStatus != ent_post_sentiment.ScoringStatusScored ||
		s.PrimaryTopic == nil || *s.PrimaryTopic == "" || *s.PrimaryTopic == topicNotApplicable {
		return nil, nil
	}

	isMember, err := d.db.ChannelMembership.Query().
		Where(
			ent_membership.ChannelID(current.ChannelID),
			ent_membership.AccountID(xid.ID(viewerID)),
		).
		Exist(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.Internal))
	}
	if !isMember {
		return nil, nil
	}

	query := d.db.Post.Query().
		Where(
			ent_post.RootPostIDIsNil(),
			ent_post.ReferencePostIDIsNil(),
			ent_post.DeletedAtIsNil(),
			ent_post.VisibilityEQ(ent_post.VisibilityPublished),
			ent_post.ChannelID(current.ChannelID),
			ent_post.IDNEQ(current.ID),
			ent_post.CreatedAtGTE(since),
			ent_post.AccountPostsNEQ(xid.ID(viewerID)),
			ent_post.HasAuthorWith(ent_account.Admin(false)),
			ent_post.HasSentimentWith(
				ent_post_sentiment.ScoringStatusEQ(ent_post_sentiment.ScoringStatusScored),
				ent_post_sentiment.PrimaryTopicEQ(*s.PrimaryTopic),
			),
			ent_post.HasPostsWith(
				ent_post.DeletedAtIsNil(),
				ent_post.VisibilityEQ(ent_post.VisibilityPublished),
				ent_post.HasAuthorWith(ent_account.Admin(true)),
			),
		)

	NotCrosspost()(&threadListOptions{q: query})

	results, err := query.
		Order(
			func(sel *sql.Selector) {
				sel.OrderExpr(sql.Expr(fmt.Sprintf(engagementOrder, sel.C(ent_post.FieldID))))
			},
			ent_post.ByCreatedAt(sql.OrderDesc()),
		).
		Limit(limit).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.Internal))
	}
	if len(results) == 0 {
		return nil, nil
	}

	ids := dt.Map(results, func(p *ent.Post) xid.ID { return p.ID })

	counts, err := d.similarCounts(ctx, ids)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	answers, err := d.firstCoachReplies(ctx, ids)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx))
	}

	return dt.MapErr(results, func(p *ent.Post) (*SimilarThread, error) {
		answer, err := firstLine(answers[p.ID])
		if err != nil {
			return nil, fault.Wrap(err, fctx.With(ctx))
		}

		title := p.Title
		if title == "" {
			title = p.Short
		}

		return &SimilarThread{
			ID:       post.ID(p.ID),
			Slug:     p.Slug,
			Title:    title,
			Answer:   answer,
			Likes:    counts[p.ID].Likes,
			Comments: counts[p.ID].Comments,
		}, nil
	})
}

type similarCount struct {
	ID       xid.ID `json:"id"`
	Likes    int    `json:"likes"`
	Comments int    `json:"comments"`
}

func (d *Querier) similarCounts(ctx context.Context, ids []xid.ID) (map[xid.ID]similarCount, error) {
	var rows []similarCount

	err := d.db.Post.Query().
		Where(ent_post.IDIn(ids...)).
		Modify(func(sel *sql.Selector) {
			id := sel.C(ent_post.FieldID)
			sel.Select(id).
				AppendSelectExprAs(sql.Expr(fmt.Sprintf(likeCount, id)), "likes").
				AppendSelectExprAs(sql.Expr(fmt.Sprintf(commentCount, id)), "comments")
		}).
		Scan(ctx, &rows)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.Internal))
	}

	counts := make(map[xid.ID]similarCount, len(rows))
	for _, r := range rows {
		counts[r.ID] = r
	}

	return counts, nil
}

func (d *Querier) firstCoachReplies(ctx context.Context, rootIDs []xid.ID) (map[xid.ID]string, error) {
	replies, err := d.db.Post.Query().
		Where(
			ent_post.RootPostIDIn(rootIDs...),
			ent_post.DeletedAtIsNil(),
			ent_post.VisibilityEQ(ent_post.VisibilityPublished),
			ent_post.HasAuthorWith(ent_account.Admin(true)),
			noEarlierCoachReply,
		).
		Select(ent_post.FieldRootPostID, ent_post.FieldBody).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.Internal))
	}

	bodies := make(map[xid.ID]string, len(replies))
	for _, r := range replies {
		bodies[*r.RootPostID] = r.Body
	}

	return bodies, nil
}

func noEarlierCoachReply(sel *sql.Selector) {
	earlier := sql.Table(ent_post.Table).As("earlier")
	coach := sql.Table(ent_account.Table).As("coach")

	sel.Where(sql.NotExists(
		sql.Select(earlier.C(ent_post.FieldID)).
			From(earlier).
			Join(coach).
			On(earlier.C(ent_post.FieldAccountPosts), coach.C(ent_account.FieldID)).
			Where(sql.And(
				sql.ColumnsEQ(earlier.C(ent_post.FieldRootPostID), sel.C(ent_post.FieldRootPostID)),
				sql.ColumnsLT(earlier.C(ent_post.FieldCreatedAt), sel.C(ent_post.FieldCreatedAt)),
				sql.IsNull(earlier.C(ent_post.FieldDeletedAt)),
				sql.EQ(earlier.C(ent_post.FieldVisibility), ent_post.VisibilityPublished.String()),
				sql.EQ(coach.C(ent_account.FieldAdmin), true),
			)),
	))
}

func firstLine(body string) (string, error) {
	for _, segment := range lineBreak.Split(body, -1) {
		content, err := datagraph.NewRichText(segment)
		if err != nil {
			return "", fault.Wrap(err)
		}

		if line := strings.TrimSpace(content.Plaintext()); line != "" {
			return line, nil
		}
	}

	return "", nil
}
