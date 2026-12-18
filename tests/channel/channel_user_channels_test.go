package channel_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/rs/xid"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/account"
	"github.com/Southclaws/storyden/app/resources/channel"
	channel_service "github.com/Southclaws/storyden/app/services/channel"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
	"github.com/Southclaws/storyden/internal/utils"
)

func TestGetUserChannels(t *testing.T) {
	t.Parallel()

	integration.Test(t, nil, e2e.Setup(), fx.Invoke(func(
		lc fx.Lifecycle,
		root context.Context,
		cl *openapi.ClientWithResponses,
		sh *e2e.SessionHelper,
		svc channel_service.Service,
		channelRepo *channel.Repository,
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
			otherID := signup("other")
			ownerSession := sh.WithSession(e2e.WithAccountID(root, ownerID))
			otherSession := sh.WithSession(e2e.WithAccountID(root, otherID))

			suffix := xid.New().String()
			create := func(name string, session openapi.RequestEditorFn) channel.ChannelID {
				resp, err := cl.ChannelCreateWithResponse(root, openapi.ChannelInitialProps{
					Name: name + "-" + suffix,
					Slug: name + "-" + suffix,
				}, session)
				r.NoError(err)
				r.Equal(http.StatusOK, resp.StatusCode())
				return channel.ChannelID(utils.Must(xid.FromString(string(resp.JSON200.Id))))
			}

			a := create("alpha", ownerSession)
			b := create("beta", ownerSession)
			c := create("gamma", ownerSession)
			foreign := create("delta", otherSession)

			got, err := svc.GetUserChannels(root, ownerID)
			r.NoError(err)

			gotIDs := make([]channel.ChannelID, 0, len(got))
			for _, ch := range got {
				gotIDs = append(gotIDs, ch.ID)
			}
			r.ElementsMatch([]channel.ChannelID{a, b, c}, gotIDs)
			r.NotContains(gotIDs, foreign)

			none, err := svc.GetUserChannels(root, signup("lonely"))
			r.NoError(err)
			r.Empty(none)

			r.NoError(channelRepo.Delete(root, b))

			afterDelete, err := svc.GetUserChannels(root, ownerID)
			r.NoError(err)
			afterIDs := make([]channel.ChannelID, 0, len(afterDelete))
			for _, ch := range afterDelete {
				afterIDs = append(afterIDs, ch.ID)
			}
			r.ElementsMatch([]channel.ChannelID{a, c}, afterIDs)
		}))
	}))
}
