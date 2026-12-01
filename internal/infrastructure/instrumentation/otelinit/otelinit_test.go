package otelinit

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/fx/fxtest"

	"github.com/Southclaws/storyden/internal/config"
)

func testConfig() config.Config {
	return config.Config{
		ServiceName:              "storyden-test",
		DeploymentEnvironment:    "test",
		OTELTracesSamplerArg:     1.0,
		OTELMetricExportInterval: 0,
	}
}

func testResource(t *testing.T, cfg config.Config) *resource.Resource {
	t.Helper()
	res, err := newResource(context.Background(), cfg)
	require.NoError(t, err)
	return res
}

func resourceAttrs(res *resource.Resource) map[string]string {
	attrs := map[string]string{}
	for _, kv := range res.Attributes() {
		attrs[string(kv.Key)] = kv.Value.Emit()
	}
	return attrs
}

func TestResourceUsesConfigServiceNameAndKeepsTelemetrySDK(t *testing.T) {
	attrs := resourceAttrs(testResource(t, testConfig()))

	assert.Equal(t, "storyden-test", attrs["service.name"])
	assert.Equal(t, "test", attrs["deployment.environment.name"])
	assert.Equal(t, "go", attrs["telemetry.sdk.language"])
	assert.NotEmpty(t, attrs["telemetry.sdk.name"])
}

func TestResourceHonoursStandardOTELEnvVars(t *testing.T) {
	t.Setenv("OTEL_SERVICE_NAME", "from-otel-env")
	t.Setenv("OTEL_RESOURCE_ATTRIBUTES", "service.version=9.9.9,team=platform")

	attrs := resourceAttrs(testResource(t, testConfig()))

	assert.Equal(t, "from-otel-env", attrs["service.name"])
	assert.Equal(t, "9.9.9", attrs["service.version"])
	assert.Equal(t, "platform", attrs["team"])
}

func TestResourceOmitsEmptyDeploymentEnvironmentAndDevelVersion(t *testing.T) {
	cfg := testConfig()
	cfg.DeploymentEnvironment = ""

	attrs := resourceAttrs(testResource(t, cfg))

	assert.NotContains(t, attrs, "deployment.environment.name")
	assert.NotEqual(t, "(devel)", attrs["service.version"])
}

func TestSamplerEnvVarOverridesConfiguredRatio(t *testing.T) {
	t.Setenv("OTEL_TRACES_SAMPLER", "always_off")
	lc := fxtest.NewLifecycle(t)
	exporter := tracetest.NewInMemoryExporter()

	_, err := New(context.Background(), lc, testConfig(), slog.Default(), testResource(t, testConfig()),
		[]sdktrace.TracerProviderOption{sdktrace.WithSyncer(exporter)})
	require.NoError(t, err)

	_, span := otel.Tracer("sampler").Start(context.Background(), "dropped")
	span.End()

	assert.Empty(t, exporter.GetSpans())
}

func TestNewRegistersGlobalTracerProvider(t *testing.T) {
	a := assert.New(t)
	lc := fxtest.NewLifecycle(t)

	exporter := tracetest.NewInMemoryExporter()

	p, err := New(
		context.Background(),
		lc,
		testConfig(),
		slog.Default(),
		testResource(t, testConfig()),
		[]sdktrace.TracerProviderOption{sdktrace.WithSyncer(exporter)},
	)
	require.NoError(t, err)
	require.NotNil(t, p.Tracer)

	_, span := otel.Tracer("scope-under-test").Start(context.Background(), "unit")
	span.End()

	spans := exporter.GetSpans()
	require.Len(t, spans, 1)
	a.Equal("unit", spans[0].Name)
	a.Equal("scope-under-test", spans[0].InstrumentationScope.Name)

	attrs := map[string]string{}
	for _, kv := range spans[0].Resource.Attributes() {
		attrs[string(kv.Key)] = kv.Value.Emit()
	}
	a.Equal("storyden-test", attrs["service.name"])
	a.Equal("test", attrs["deployment.environment.name"])
}

func TestNewRegistersPropagator(t *testing.T) {
	a := assert.New(t)
	lc := fxtest.NewLifecycle(t)

	_, err := New(
		context.Background(),
		lc,
		testConfig(),
		slog.Default(),
		testResource(t, testConfig()),
		[]sdktrace.TracerProviderOption{},
	)
	require.NoError(t, err)

	ctx, span := otel.Tracer("propagation").Start(context.Background(), "outbound")
	defer span.End()

	req, err := http.NewRequest(http.MethodGet, "http://example.invalid/", nil)
	require.NoError(t, err)

	otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(req.Header))
	a.NotEmpty(req.Header.Get("traceparent"))

	extracted := otel.GetTextMapPropagator().Extract(context.Background(), propagation.HeaderCarrier(req.Header))

	a.Equal(
		trace.SpanContextFromContext(ctx).TraceID().String(),
		trace.SpanContextFromContext(extracted).TraceID().String(),
	)
}

func TestNewSkipsMeterProviderWhenNotOTLP(t *testing.T) {
	a := assert.New(t)
	lc := fxtest.NewLifecycle(t)

	p, err := New(
		context.Background(),
		lc,
		testConfig(),
		slog.Default(),
		testResource(t, testConfig()),
		[]sdktrace.TracerProviderOption{},
	)
	require.NoError(t, err)

	a.Nil(p.Meter)
}

func TestMeterProviderExportsToMetricsPathWhenEndpointIsTracesPath(t *testing.T) {
	a := assert.New(t)

	var mu sync.Mutex
	var paths []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		paths = append(paths, r.URL.Path)
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	endpoint, err := url.Parse(server.URL + "/v1/traces")
	require.NoError(t, err)

	cfg := testConfig()
	cfg.OTELProvider = "otlp"
	cfg.OTELEndpoint = *endpoint

	mp, err := newMeterProvider(context.Background(), cfg, testResource(t, cfg))
	require.NoError(t, err)

	counter, err := mp.Meter("test").Int64Counter("test.counter")
	require.NoError(t, err)
	counter.Add(context.Background(), 1)

	require.NoError(t, mp.Shutdown(context.Background()))

	mu.Lock()
	defer mu.Unlock()
	a.Equal([]string{"/v1/metrics"}, paths)
}
