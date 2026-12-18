package channel_test

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/rs/xid"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/account"
	"github.com/Southclaws/storyden/app/resources/channel_membership"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/ent"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
	"github.com/Southclaws/storyden/internal/utils"
)

func TestChannelCountByChannel(t *testing.T) {
	t.Parallel()

	integration.Test(t, nil, e2e.Setup(), fx.Invoke(func(
		lc fx.Lifecycle,
		root context.Context,
		cl *openapi.ClientWithResponses,
		sh *e2e.SessionHelper,
		sqlDB *sql.DB,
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

			slug := "count-" + xid.New().String()
			created, err := cl.ChannelCreateWithResponse(root, openapi.ChannelInitialProps{Name: slug, Slug: slug}, ownerSession)
			r.NoError(err)
			r.Equal(http.StatusOK, created.StatusCode())
			channelID := utils.Must(xid.FromString(string(created.JSON200.Id)))

			for _, id := range []account.AccountID{memberA, memberB} {
				resp, err := cl.ChannelMemberAddWithResponse(root, channelID.String(), openapi.ChannelMemberAdd{
					AccountId: openapi.Identifier(id.String()),
					Role:      openapi.ChannelMemberAddRoleMember,
				}, ownerSession)
				r.NoError(err)
				r.Equal(http.StatusOK, resp.StatusCode())
			}

			var mu sync.Mutex
			var queries []string
			drv := dialect.DebugWithContext(entsql.OpenDB(dialect.SQLite, sqlDB), func(_ context.Context, v ...any) {
				mu.Lock()
				defer mu.Unlock()
				queries = append(queries, fmt.Sprint(v...))
			})
			repo := channel_membership.New(ent.NewClient(ent.Driver(drv)))

			count, err := repo.CountByChannel(root, channelID)
			r.NoError(err)
			r.Equal(3, count)

			missing, err := repo.CountByChannel(root, xid.New())
			r.NoError(err)
			r.Equal(0, missing)

			mu.Lock()
			defer mu.Unlock()
			var countQueries []string
			for _, q := range queries {
				if strings.Contains(q, "FROM `channel_memberships`") && strings.Contains(q, "COUNT(") {
					countQueries = append(countQueries, q)
				}
			}
			r.Len(countQueries, 2)
			for _, q := range countQueries {
				r.Contains(q, "COUNT(*)")
				r.NotContains(q, "COUNT(`channel_memberships`.`id`)")
			}

			page, err := cl.ChannelMemberListWithResponse(root, channelID.String(), &openapi.ChannelMemberListParams{}, ownerSession)
			r.NoError(err)
			r.Equal(http.StatusOK, page.StatusCode())
			r.Equal(3, page.JSON200.Total)
		}))
	}))
}
