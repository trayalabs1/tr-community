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
	"github.com/Southclaws/storyden/app/resources/account/email"
	"github.com/Southclaws/storyden/app/resources/profile/profile_querier"
	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/ent"
	account_ent "github.com/Southclaws/storyden/internal/ent/account"
	email_ent "github.com/Southclaws/storyden/internal/ent/email"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
	"github.com/Southclaws/storyden/internal/utils"
)

func TestAccountEmailEagerLoadProjection(t *testing.T) {
	t.Parallel()

	integration.Test(t, nil, e2e.Setup(), fx.Invoke(func(
		lc fx.Lifecycle,
		root context.Context,
		cl *openapi.ClientWithResponses,
		db *ent.Client,
		sqlDB *sql.DB,
		accountQuery *account_querier.Querier,
		emailRepo *email.Repository,
	) {
		lc.Append(fx.StartHook(func() {
			r := require.New(t)

			address := xid.New().String() + "@example.com"
			signup, err := cl.AuthEmailPasswordSignupWithResponse(root, nil, openapi.AuthEmailPasswordSignupJSONRequestBody{
				Email:    address,
				Password: "password",
			})
			r.NoError(err)
			r.Equal(http.StatusOK, signup.StatusCode())
			id := account.AccountID(utils.Must(xid.FromString(signup.JSON200.Id)))

			_, err = db.Email.Update().
				Where(email_ent.EmailAddress(address)).
				SetVerificationCode("123456").
				Save(root)
			r.NoError(err)

			t.Run("get_by_id_maps_emails", func(t *testing.T) {
				r := require.New(t)

				acc, err := accountQuery.GetByID(root, id)
				r.NoError(err)
				r.Len(acc.EmailAddresses, 1)
				r.False(acc.EmailAddresses[0].ID.IsNil())
				r.Equal(address, acc.EmailAddresses[0].Email.Address)
				r.False(acc.EmailAddresses[0].Verified)
				r.Equal(account.VerifiedStatusNone, acc.VerifiedStatus)
			})

			t.Run("lookup_account_maps_emails", func(t *testing.T) {
				r := require.New(t)

				acc, found, err := emailRepo.LookupAccount(root, mail.Address{Address: address})
				r.NoError(err)
				r.True(found)
				r.Equal(id, acc.ID)
				r.Len(acc.EmailAddresses, 1)
				r.Equal(address, acc.EmailAddresses[0].Email.Address)
			})

			t.Run("lookup_code_still_matches_code", func(t *testing.T) {
				r := require.New(t)

				acc, found, err := emailRepo.LookupCode(root, mail.Address{Address: address}, "123456")
				r.NoError(err)
				r.True(found)
				r.Equal(id, acc.ID)

				_, found, err = emailRepo.LookupCode(root, mail.Address{Address: address}, "000000")
				r.NoError(err)
				r.False(found)

				code, err := emailRepo.GetCode(root, mail.Address{Address: address})
				r.NoError(err)
				r.Equal("123456", code)
			})

			t.Run("projection_selects_only_mapped_and_association_columns", func(t *testing.T) {
				r := require.New(t)

				var mu sync.Mutex
				var queries []string
				drv := dialect.DebugWithContext(entsql.OpenDB(dialect.SQLite, sqlDB), func(_ context.Context, v ...any) {
					mu.Lock()
					defer mu.Unlock()
					queries = append(queries, fmt.Sprint(v...))
				})
				debugClient := ent.NewClient(ent.Driver(drv))

				result, err := debugClient.Account.Query().
					Where(account_ent.ID(xid.ID(id))).
					WithEmails(account.SelectEmailFields).
					Only(root)
				r.NoError(err)

				emails := result.Edges.Emails
				r.Len(emails, 1)
				r.False(emails[0].ID.IsNil())
				r.NotNil(emails[0].AccountID)
				r.Equal(xid.ID(id), *emails[0].AccountID)
				r.Equal(address, emails[0].EmailAddress)
				r.Empty(emails[0].VerificationCode)
				r.True(emails[0].CreatedAt.IsZero())

				var emailQuery string
				for _, q := range queries {
					if strings.Contains(q, "FROM `emails`") {
						emailQuery = q
					}
				}
				r.NotEmpty(emailQuery)
				r.Contains(emailQuery, "`emails`.`id`")
				r.Contains(emailQuery, "`emails`.`email_address`")
				r.Contains(emailQuery, "`emails`.`verified`")
				r.Contains(emailQuery, "`emails`.`account_id`")
				r.NotContains(emailQuery, "verification_code")
				r.NotContains(emailQuery, "created_at")
			})
		}))
	}))
}

func TestSlimAccountLookups(t *testing.T) {
	t.Parallel()

	integration.Test(t, nil, e2e.Setup(), fx.Invoke(func(
		lc fx.Lifecycle,
		root context.Context,
		cl *openapi.ClientWithResponses,
		accountQuery *account_querier.Querier,
		profileQuery *profile_querier.Querier,
	) {
		lc.Append(fx.StartHook(func() {
			r := require.New(t)

			handle := "slim-" + xid.New().String()
			signup, err := cl.AuthPasswordSignupWithResponse(root, nil, openapi.AuthPair{Identifier: handle, Token: "password"})
			r.NoError(err)
			r.Equal(http.StatusOK, signup.StatusCode())
			id := account.AccountID(utils.Must(xid.FromString(signup.JSON200.Id)))

			t.Run("lookup_by_handle_slim", func(t *testing.T) {
				r := require.New(t)

				acc, found, err := accountQuery.LookupByHandleSlim(root, handle)
				r.NoError(err)
				r.True(found)
				r.Equal(id, acc.ID)
				r.Equal(handle, acc.Handle)
				r.NotEmpty(acc.Roles)
				r.Nil(acc.EmailAddresses)
				r.NoError(acc.RejectSuspended())

				acc, found, err = accountQuery.LookupByHandleSlim(root, "missing-"+xid.New().String())
				r.NoError(err)
				r.False(found)
				r.Nil(acc)
			})

			t.Run("resolve_handle_by_handle_and_id", func(t *testing.T) {
				r := require.New(t)

				got, err := openapi.ResolveHandle(root, profileQuery, openapi.AccountHandle(handle))
				r.NoError(err)
				r.Equal(id, got)

				got, err = openapi.ResolveHandle(root, profileQuery, openapi.AccountHandle(id.String()))
				r.NoError(err)
				r.Equal(id, got)
			})

			t.Run("resolve_handle_not_found", func(t *testing.T) {
				r := require.New(t)

				_, err := openapi.ResolveHandle(root, profileQuery, openapi.AccountHandle(xid.New().String()))
				r.ErrorIs(err, openapi.ErrNoAccountWithID)

				_, err = openapi.ResolveHandle(root, profileQuery, openapi.AccountHandle("missing-"+xid.New().String()))
				r.ErrorIs(err, openapi.ErrNoAccountWithHandle)
			})
		}))
	}))
}
