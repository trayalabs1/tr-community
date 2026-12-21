package account_test

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"net/mail"
	"strings"
	"sync"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/rs/xid"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/resources/account"
	"github.com/Southclaws/storyden/app/resources/account/account_querier"
	"github.com/Southclaws/storyden/app/resources/account/authentication"
	"github.com/Southclaws/storyden/app/resources/account/email"
	"github.com/Southclaws/storyden/app/resources/account/role/role_querier"
	"github.com/Southclaws/storyden/app/resources/pagination"
	"github.com/Southclaws/storyden/app/resources/profile/profile_querier"
	"github.com/Southclaws/storyden/app/resources/profile/profile_search"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/ent"
	email_ent "github.com/Southclaws/storyden/internal/ent/email"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
	"github.com/Southclaws/storyden/internal/utils"
)

type queryLog struct {
	mu      sync.Mutex
	queries []string
}

func (l *queryLog) reset() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.queries = nil
}

func (l *queryLog) touching(table string) []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	var out []string
	for _, q := range l.queries {
		if strings.Contains(q, "`"+table+"`") {
			out = append(out, q)
		}
	}
	return out
}

func newLoggedClient(sqlDB *sql.DB) (*ent.Client, *queryLog) {
	l := &queryLog{}
	drv := dialect.DebugWithContext(entsql.OpenDB(dialect.SQLite, sqlDB), func(_ context.Context, v ...any) {
		l.mu.Lock()
		defer l.mu.Unlock()
		l.queries = append(l.queries, fmt.Sprint(v...))
	})
	return ent.NewClient(ent.Driver(drv)), l
}

func TestAccountLoadersDoNotEagerLoadAuthentications(t *testing.T) {
	t.Parallel()

	integration.Test(t, nil, e2e.Setup(), fx.Invoke(func(
		lc fx.Lifecycle,
		root context.Context,
		cl *openapi.ClientWithResponses,
		sh *e2e.SessionHelper,
		db *ent.Client,
		sqlDB *sql.DB,
	) {
		lc.Append(fx.StartHook(func() {
			r := require.New(t)

			handle := "authload-" + xid.New().String()
			address := handle + "@example.com"
			signup, err := cl.AuthEmailPasswordSignupWithResponse(root, nil, openapi.AuthEmailPasswordSignupJSONRequestBody{
				Email:    address,
				Password: "password",
				Handle:   &handle,
			})
			r.NoError(err)
			r.Equal(http.StatusOK, signup.StatusCode())
			id := account.AccountID(utils.Must(xid.FromString(signup.JSON200.Id)))

			_, err = db.Email.Update().
				Where(email_ent.EmailAddress(address)).
				SetVerificationCode("123456").
				Save(root)
			r.NoError(err)

			logged, log := newLoggedClient(sqlDB)
			accountQuery := account_querier.New(logged, role_querier.New(logged))
			emailRepo := email.New(logged)
			profileQuery := profile_querier.New(logged, role_querier.New(logged))
			profileSearch := profile_search.New(logged)

			assertNoAuthQuery := func(t *testing.T) {
				require.Empty(t, log.touching("authentications"))
			}

			t.Run("account_get_by_id", func(t *testing.T) {
				r := require.New(t)
				log.reset()

				acc, err := accountQuery.GetByID(root, id)
				r.NoError(err)
				r.Equal(handle, acc.Handle)
				r.Len(acc.EmailAddresses, 1)
				r.Equal(address, acc.EmailAddresses[0].Email.Address)
				r.NotEmpty(acc.Roles)
				assertNoAuthQuery(t)
			})

			t.Run("account_lookup_by_handle", func(t *testing.T) {
				r := require.New(t)
				log.reset()

				acc, found, err := accountQuery.LookupByHandle(root, handle)
				r.NoError(err)
				r.True(found)
				r.Equal(id, acc.ID)
				r.Len(acc.EmailAddresses, 1)
				assertNoAuthQuery(t)
			})

			t.Run("email_lookup_account", func(t *testing.T) {
				r := require.New(t)
				log.reset()

				acc, found, err := emailRepo.LookupAccount(root, mail.Address{Address: address})
				r.NoError(err)
				r.True(found)
				r.Equal(id, acc.ID)
				r.Len(acc.EmailAddresses, 1)
				assertNoAuthQuery(t)
			})

			t.Run("email_lookup_code", func(t *testing.T) {
				r := require.New(t)
				log.reset()

				acc, found, err := emailRepo.LookupCode(root, mail.Address{Address: address}, "123456")
				r.NoError(err)
				r.True(found)
				r.Equal(id, acc.ID)

				_, found, err = emailRepo.LookupCode(root, mail.Address{Address: address}, "000000")
				r.NoError(err)
				r.False(found)
				assertNoAuthQuery(t)
			})

			t.Run("profile_get_by_id", func(t *testing.T) {
				r := require.New(t)
				log.reset()

				p, err := profileQuery.GetByID(root, id)
				r.NoError(err)
				r.Equal(handle, p.Handle)
				assertNoAuthQuery(t)
			})

			t.Run("profile_search", func(t *testing.T) {
				r := require.New(t)
				log.reset()

				res, err := profileSearch.Search(root, pagination.NewPageParams(1, 50))
				r.NoError(err)
				r.NotEmpty(res.Items)
				assertNoAuthQuery(t)
			})

			t.Run("direct_auth_methods_still_query_authentications", func(t *testing.T) {
				r := require.New(t)
				log.reset()

				methods, err := authentication.New(logged).GetAuthMethods(root, id)
				r.NoError(err)
				r.Len(methods, 1)
				r.Equal(authentication.ServicePassword, methods[0].Service)
				r.NotEmpty(log.touching("authentications"))
			})

			t.Run("password_signin_and_session_endpoints", func(t *testing.T) {
				r := require.New(t)

				ok, err := cl.AuthEmailPasswordSigninWithResponse(root, openapi.AuthEmailPasswordSigninJSONRequestBody{Email: address, Password: "password"})
				r.NoError(err)
				r.Equal(http.StatusOK, ok.StatusCode())

				bad, err := cl.AuthEmailPasswordSigninWithResponse(root, openapi.AuthEmailPasswordSigninJSONRequestBody{Email: address, Password: "wrong-password-123"})
				r.NoError(err)
				r.Equal(http.StatusUnauthorized, bad.StatusCode())

				session := sh.WithSession(e2e.WithAccountID(root, id))

				me, err := cl.AccountGetWithResponse(root, session)
				r.NoError(err)
				r.Equal(http.StatusOK, me.StatusCode())
				r.Len(me.JSON200.EmailAddresses, 1)

				methods, err := cl.AccountAuthProviderListWithResponse(root, session)
				r.NoError(err)
				r.Equal(http.StatusOK, methods.StatusCode())
				r.Len(methods.JSON200.Active, 1)
			})
		}))
	}))
}
