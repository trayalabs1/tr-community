package httpserver

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx/fxtest"

	"github.com/Southclaws/storyden/internal/config"
)

func freeAddr(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := l.Addr().String()
	require.NoError(t, l.Close())
	return addr
}

func TestPprofServerDisabledByDefault(t *testing.T) {
	lc := fxtest.NewLifecycle(t)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	srv := NewPprofServer(lc, logger, config.Config{PprofListenAddr: freeAddr(t)})

	assert.Nil(t, srv)
}

func TestPprofServerServesWhenEnabled(t *testing.T) {
	lc := fxtest.NewLifecycle(t)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	addr := freeAddr(t)

	srv := NewPprofServer(lc, logger, config.Config{PprofEnabled: true, PprofListenAddr: addr})
	require.NotNil(t, srv)

	lc.RequireStart()
	t.Cleanup(lc.RequireStop)

	var resp *http.Response
	require.Eventually(t, func() bool {
		r, err := http.Get("http://" + addr + "/debug/pprof/heap")
		if err != nil {
			return false
		}
		resp = r
		return true
	}, 5*time.Second, 50*time.Millisecond)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestPprofHandlerRoutes(t *testing.T) {
	h := NewPprofHandler()

	for _, path := range []string{"/debug/pprof/", "/debug/pprof/heap", "/debug/pprof/goroutine", "/debug/pprof/cmdline"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, path, nil))
		assert.Equal(t, http.StatusOK, rec.Code, path)
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/info", nil))
	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestPprofNotOnPublicRouter(t *testing.T) {
	mux := http.NewServeMux()
	handler := Instrument(mux)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/debug/pprof/heap", nil))

	assert.Equal(t, http.StatusNotFound, rec.Code)
}
