package account_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/rs/xid"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"

	"github.com/Southclaws/storyden/app/transports/http/openapi"
	"github.com/Southclaws/storyden/internal/integration"
	"github.com/Southclaws/storyden/internal/integration/e2e"
)

func TestProfileGetResolvesByIDAndHandle(t *testing.T) {
	t.Parallel()

	integration.Test(t, nil, e2e.Setup(), fx.Invoke(func(
		lc fx.Lifecycle,
		root context.Context,
		cl *openapi.ClientWithResponses,
	) {
		lc.Append(fx.StartHook(func() {
			r := require.New(t)

			handle := "resolve-" + xid.New().String()
			signup, err := cl.AuthPasswordSignupWithResponse(root, nil, openapi.AuthPair{
				Identifier: handle,
				Token:      "password",
			})
			r.NoError(err)
			r.Equal(http.StatusOK, signup.StatusCode())
			id := signup.JSON200.Id

			byID, err := cl.ProfileGetWithResponse(root, id)
			r.NoError(err)
			r.Equal(http.StatusOK, byID.StatusCode())
			r.Equal(id, byID.JSON200.Id)
			r.Equal(handle, byID.JSON200.Handle)

			byHandle, err := cl.ProfileGetWithResponse(root, handle)
			r.NoError(err)
			r.Equal(http.StatusOK, byHandle.StatusCode())
			r.Equal(id, byHandle.JSON200.Id)

			etag := byID.HTTPResponse.Header.Get("ETag")
			r.NotEmpty(etag)

			notModified, err := cl.ProfileGetWithResponse(root, id, func(_ context.Context, req *http.Request) error {
				req.Header.Set("If-None-Match", etag)
				return nil
			})
			r.NoError(err)
			r.Equal(http.StatusNotModified, notModified.StatusCode())

			missingID, err := cl.ProfileGetWithResponse(root, xid.New().String())
			r.NoError(err)
			r.Equal(http.StatusNotFound, missingID.StatusCode())

			missingHandle, err := cl.ProfileGetWithResponse(root, "nobody-"+xid.New().String())
			r.NoError(err)
			r.Equal(http.StatusNotFound, missingHandle.StatusCode())
		}))
	}))
}
