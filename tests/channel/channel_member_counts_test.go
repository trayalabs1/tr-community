package channel_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/rs/xid"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/account"
	"github.com/Southclaws/storyden/app/resources/channel_membership"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
	"github.com/Southclaws/storyden/internal/utils"
)

func TestChannelMemberCounts(t *testing.T) {
	t.Parallel()

	integration.Test(t, nil, e2e.Setup(), fx.Invoke(func(
		lc fx.Lifecycle,
		root context.Context,
		cl *openapi.ClientWithResponses,
		sh *e2e.SessionHelper,
		membershipRepo *channel_membership.Repository,
	) {
		lc.Append(fx.StartHook(func() {
			r := require.New(t)

			signup := func(prefix string) account.AccountID {
				resp, err := cl.AuthPasswordSignupWithResponse(root, nil, openapi.AuthPair{
					Identifier: prefix + "-" + xid.New().String(),
					Token:      "password",
				})
				r.NoError(err)
				r.Equal(http.StatusOK, resp.StatusCode())
				return account.AccountID(utils.Must(xid.FromString(resp.JSON200.Id)))
			}

			ownerID := signup("owner")
			ownerSession := sh.WithSession(e2e.WithAccountID(root, ownerID))
			memberA := signup("member-a")
			memberB := signup("member-b")

			suffix := xid.New().String()
			create := func(name string) (xid.ID, string) {
				slug := name + "-" + suffix
				resp, err := cl.ChannelCreateWithResponse(root, openapi.ChannelInitialProps{
					Name: slug,
					Slug: slug,
				}, ownerSession)
				r.NoError(err)
				r.Equal(http.StatusOK, resp.StatusCode())
				return utils.Must(xid.FromString(string(resp.JSON200.Id))), slug
			}
			add := func(channelID xid.ID, accountID account.AccountID) {
				resp, err := cl.ChannelMemberAddWithResponse(root, channelID.String(), openapi.ChannelMemberAdd{
					AccountId: openapi.Identifier(accountID.String()),
					Role:      openapi.ChannelMemberAddRoleMember,
				}, ownerSession)
				r.NoError(err)
				r.Equal(http.StatusOK, resp.StatusCode())
			}

			solo, soloSlug := create("solo")
			pair, pairSlug := create("pair")
			trio, trioSlug := create("trio")

			add(pair, memberA)
			add(trio, memberA)
			add(trio, memberB)

			counts, err := membershipRepo.CountByChannels(root, solo, pair, trio, xid.New())
			r.NoError(err)
			r.Equal(1, counts[solo])
			r.Equal(2, counts[pair])
			r.Equal(3, counts[trio])
			r.Equal(0, counts[xid.New()])

			empty, err := membershipRepo.CountByChannels(root)
			r.NoError(err)
			r.Empty(empty)

			list, err := cl.ChannelListWithResponse(root, ownerSession)
			r.NoError(err)
			r.Equal(http.StatusOK, list.StatusCode())

			got := map[string]int{}
			for _, ch := range list.JSON200.Channels {
				if ch.MemberCount != nil {
					got[ch.Slug] = *ch.MemberCount
				}
			}
			r.Equal(1, got[soloSlug])
			r.Equal(2, got[pairSlug])
			r.Equal(3, got[trioSlug])
		}))
	}))
}
