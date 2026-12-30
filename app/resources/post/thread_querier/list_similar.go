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

const engagementOrder = `(select count(*) from like_posts l where l.post_id = %[1]s)
+ (select count(*) from posts r where r.root_post_id = %[1]s and r.deleted_at is null and r.visibility = 'published')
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

	publishedReply := []func(*sql.Selector){
		ent_post.DeletedAtIsNil(),
		ent_post.VisibilityEQ(ent_post.VisibilityPublished),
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
		WithLikes().
		WithPosts(func(pq *ent.PostQuery) {
			for _, p := range publishedReply {
				pq.Where(p)
			}
			pq.WithAuthor().Order(ent_post.ByCreatedAt())
		}).
		All(ctx)
	if err != nil {
		return nil, fault.Wrap(err, fctx.With(ctx), ftag.With(ftag.Internal))
	}

	return dt.MapErr(results, mapSimilarThread)
}

func mapSimilarThread(p *ent.Post) (*SimilarThread, error) {
	title := p.Title
	if title == "" {
		title = p.Short
	}

	answer := ""
	for _, r := range p.Edges.Posts {
		if r.Edges.Author == nil || !r.Edges.Author.Admin {
			continue
		}

		line, err := firstLine(r.Body)
		if err != nil {
			return nil, fault.Wrap(err)
		}

		answer = line
		break
	}

	return &SimilarThread{
		ID:       post.ID(p.ID),
		Slug:     p.Slug,
		Title:    title,
		Answer:   answer,
		Likes:    len(p.Edges.Likes),
		Comments: len(p.Edges.Posts),
	}, nil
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
