package thread_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/rs/xid"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/account"
	"github.com/Southclaws/storyden/app/resources/account/account_writer"
	"github.com/Southclaws/storyden/app/resources/seed"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/ent"
	ent_post "github.com/Southclaws/storyden/internal/ent/post"
	ent_post_sentiment "github.com/Southclaws/storyden/internal/ent/postsentiment"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
	"github.com/Southclaws/storyden/tests"
)

func TestThreadSimilar(t *testing.T) {
	t.Parallel()

	integration.Test(t, nil, e2e.Setup(), fx.Invoke(func(
		lc fx.Lifecycle,
		root context.Context,
		cl *openapi.ClientWithResponses,
		sh *e2e.SessionHelper,
		db *ent.Client,
		aw *account_writer.Writer,
	) {
		lc.Append(fx.StartHook(func() {
			adminCtx, admin := e2e.WithAccount(root, aw, seed.Account_001_Odin)
			viewerCtx, viewer := e2e.WithAccount(root, aw, seed.Account_003_Baldur)
			_, author := e2e.WithAccount(root, aw, seed.Account_003_Baldur)
			outsiderCtx, _ := e2e.WithAccount(root, aw, seed.Account_003_Baldur)

			adminSession := sh.WithSession(adminCtx)
			viewerSession := sh.WithSession(viewerCtx)

			db.Account.UpdateOneID(xid.ID(admin.ID)).SetAdmin(true).ExecX(root)
			db.Account.UpdateOneID(xid.ID(viewer.ID)).SetAdmin(false).ExecX(root)
			db.Account.UpdateOneID(xid.ID(author.ID)).SetAdmin(false).ExecX(root)

			newChannel := func() xid.ID {
				slug := "similar-" + xid.New().String()
				created := tests.AssertRequest(
					cl.ChannelCreateWithResponse(root, openapi.ChannelInitialProps{
						Name:        slug,
						Slug:        slug,
						Description: "similar posts",
					}, adminSession),
				)(t, http.StatusOK)
				tests.AssertRequest(
					cl.ChannelMemberAddWithResponse(root, created.JSON200.Id, openapi.ChannelMemberAdd{
						AccountId: openapi.Identifier(viewer.ID.String()),
						Role:      openapi.ChannelMemberAddRoleMember,
					}, adminSession),
				)(t, http.StatusOK)
				id, err := xid.FromString(created.JSON200.Id)
				require.NoError(t, err)
				return id
			}

			type opts struct {
				by         *account.Account
				age        time.Duration
				topic      string
				visibility ent_post.Visibility
				unanswered bool
				meta       map[string]any
				reference  xid.ID
			}

			reply := func(channelID, rootID xid.ID, by *account.Account, body string, visibility ent_post.Visibility) *ent.Post {
				return db.Post.Create().
					SetRootPostID(rootID).
					SetBody("<p>" + body + "</p>").
					SetShort(body).
					SetLastReplyAt(time.Now()).
					SetUpdatedAt(time.Now()).
					SetAccountPosts(xid.ID(by.ID)).
					SetChannelID(channelID).
					SetVisibility(visibility).
					SaveX(root)
			}

			thread := func(channelID xid.ID, title string, o opts) *ent.Post {
				if o.by == nil {
					o.by = author
				}
				if o.topic == "" {
					o.topic = "HAIRFALL CONCERNS"
				}
				if o.visibility == "" {
					o.visibility = ent_post.VisibilityPublished
				}

				create := db.Post.Create().
					SetTitle(title).
					SetSlug("q-" + xid.New().String()).
					SetBody("<p>" + title + "</p>").
					SetShort(title).
					SetCreatedAt(time.Now().Add(-o.age - time.Minute)).
					SetLastReplyAt(time.Now()).
					SetUpdatedAt(time.Now()).
					SetAccountPosts(xid.ID(o.by.ID)).
					SetChannelID(channelID).
					SetVisibility(o.visibility)
				if o.meta != nil {
					create.SetMetadata(o.meta)
				}
				if !o.reference.IsNil() {
					create.SetReferencePostID(o.reference)
				}
				p := create.SaveX(root)

				db.PostSentiment.Create().
					SetPostID(p.ID).
					SetPrimaryTopic(o.topic).
					SetScoringStatus(ent_post_sentiment.ScoringStatusScored).
					ExecX(root)

				if !o.unanswered {
					reply(channelID, p.ID, admin, "Coach answer for "+title, ent_post.VisibilityPublished)
				}

				return p
			}

			like := func(p *ent.Post, n int) {
				for range n {
					_, a := e2e.WithAccount(root, aw, seed.Account_003_Baldur)
					db.LikePost.Create().SetAccountID(xid.ID(a.ID)).SetPostID(p.ID).ExecX(root)
				}
			}

			similar := func(p *ent.Post) []openapi.SimilarThread {
				res := tests.AssertRequest(
					cl.ThreadSimilarListWithResponse(root, p.ID.String(), viewerSession),
				)(t, http.StatusOK)
				return res.JSON200.Threads
			}

			titles := func(p *ent.Post) []string {
				return lo.Map(similar(p), func(s openapi.SimilarThread, _ int) string { return s.Title })
			}

			day := 24 * time.Hour

			t.Run("only_eligible_posts", func(t *testing.T) {
				ch := newChannel()
				other := newChannel()

				current := thread(ch, "current", opts{})
				thread(ch, "good-1", opts{age: time.Hour})
				thread(ch, "good-2", opts{age: 29 * day})

				thread(ch, "too-old", opts{age: 31 * day})
				thread(ch, "other-topic", opts{topic: "HOW TO USE"})
				thread(other, "other-channel", opts{})
				thread(ch, "unanswered", opts{unanswered: true})
				thread(ch, "in-review", opts{visibility: ent_post.VisibilityReview})
				thread(ch, "draft", opts{visibility: ent_post.VisibilityDraft})
				thread(ch, "by-coach", opts{by: admin})
				thread(ch, "own", opts{by: viewer})
				thread(ch, "crosspost-copy", opts{meta: map[string]any{"crosspost_source_id": xid.New().String()}})
				thread(ch, "share", opts{reference: current.ID})

				pendingAnswer := thread(ch, "answer-in-review", opts{unanswered: true})
				reply(ch, pendingAnswer.ID, admin, "held", ent_post.VisibilityReview)

				memberOnly := thread(ch, "member-replies-only", opts{unanswered: true})
				reply(ch, memberOnly.ID, author, "me too", ent_post.VisibilityPublished)

				deleted := thread(ch, "deleted", opts{})
				db.Post.UpdateOneID(deleted.ID).SetDeletedAt(time.Now()).ExecX(root)

				assert.Equal(t, []string{"good-1", "good-2"}, titles(current))
			})

			t.Run("ranked_by_engagement_then_newest_and_capped_at_five", func(t *testing.T) {
				ch := newChannel()
				current := thread(ch, "current", opts{})

				liked := thread(ch, "post-likes", opts{age: 10 * day})
				like(liked, 5)

				replied := thread(ch, "replies", opts{age: 10 * day})
				for range 3 {
					reply(ch, replied.ID, author, "same", ent_post.VisibilityPublished)
				}

				replyEngaged := thread(ch, "reply-likes-and-reacts", opts{age: 10 * day})
				r := reply(ch, replyEngaged.ID, author, "nice", ent_post.VisibilityPublished)
				like(r, 1)
				db.React.Create().SetAccountID(xid.ID(viewer.ID)).SetPostID(r.ID).SetEmoji("🔥").ExecX(root)

				held := thread(ch, "older-tie", opts{age: 3 * day})
				for range 4 {
					reply(ch, held.ID, author, "held", ent_post.VisibilityReview)
				}
				thread(ch, "newer-tie", opts{age: 2 * day})
				thread(ch, "sixth", opts{age: 4 * day})

				assert.Equal(t, []string{"post-likes", "reply-likes-and-reacts", "replies", "newer-tie", "older-tie"}, titles(current))
			})

			t.Run("card_fields", func(t *testing.T) {
				ch := newChannel()
				current := thread(ch, "current", opts{})

				first := thread(ch, "question", opts{unanswered: true})
				db.Post.Create().
					SetRootPostID(first.ID).
					SetBody("<p>Member reply</p>").
					SetShort("Member reply").
					SetCreatedAt(time.Now().Add(-2 * time.Hour)).
					SetLastReplyAt(time.Now()).
					SetUpdatedAt(time.Now()).
					SetAccountPosts(xid.ID(author.ID)).
					SetChannelID(ch).
					SetVisibility(ent_post.VisibilityPublished).
					ExecX(root)
				db.Post.Create().
					SetRootPostID(first.ID).
					SetBody("<p>First line.</p><p>Second line.</p>").
					SetShort("First line. Second line.").
					SetCreatedAt(time.Now().Add(-time.Hour)).
					SetLastReplyAt(time.Now()).
					SetUpdatedAt(time.Now()).
					SetAccountPosts(xid.ID(admin.ID)).
					SetChannelID(ch).
					SetVisibility(ent_post.VisibilityPublished).
					ExecX(root)
				reply(ch, first.ID, admin, "Later coach reply", ent_post.VisibilityPublished)
				like(first, 2)
				thread(ch, "filler", opts{})

				got := similar(current)
				require.Len(t, got, 2)
				assert.Equal(t, openapi.SimilarThread{
					Id:       first.ID.String(),
					Slug:     first.Slug,
					Title:    "question",
					Answer:   "First line.",
					Likes:    2,
					Comments: 3,
				}, got[0])
			})

			t.Run("hidden_when_fewer_than_two", func(t *testing.T) {
				ch := newChannel()
				current := thread(ch, "current", opts{})
				thread(ch, "only-one", opts{})

				assert.Empty(t, similar(current))
			})

			t.Run("hidden_without_a_topic", func(t *testing.T) {
				ch := newChannel()
				current := thread(ch, "current", opts{topic: "NA"})
				thread(ch, "a", opts{topic: "NA"})
				thread(ch, "b", opts{topic: "NA"})

				assert.Empty(t, similar(current))
			})

			t.Run("hidden_from_non_members", func(t *testing.T) {
				ch := newChannel()
				current := thread(ch, "current", opts{})
				thread(ch, "a", opts{})
				thread(ch, "b", opts{})

				res := tests.AssertRequest(
					cl.ThreadSimilarListWithResponse(root, current.ID.String(), sh.WithSession(outsiderCtx)),
				)(t, http.StatusOK)
				assert.Empty(t, res.JSON200.Threads)
			})
		}))
	}))
}
