package db

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/Southclaws/storyden/internal/config"
)

func TestQuerySpans(t *testing.T) {
	a := assert.New(t)
	r := require.New(t)

	recorder := tracetest.NewSpanRecorder()
	provider := trace.NewTracerProvider(trace.WithSpanProcessor(recorder))
	otel.SetTracerProvider(provider)

	d, x, err := newSQL(config.Config{DatabaseURL: "sqlite://" + t.TempDir() + "/data.db"})
	r.NoError(err)
	t.Cleanup(func() {
		d.Close()
		x.Close()
	})
	r.Empty(recorder.Ended())

	ctx, parent := provider.Tracer("test").Start(context.Background(), "request")

	_, err = d.ExecContext(ctx, "CREATE TABLE people (email TEXT)")
	r.NoError(err)
	_, err = d.ExecContext(ctx, "INSERT INTO people (email) VALUES (?)", "secret@example.com")
	r.NoError(err)

	var emails []string
	r.NoError(x.SelectContext(ctx, &emails, "SELECT email FROM people WHERE email = ?", "secret@example.com"))
	r.NoError(x.PingContext(ctx))
	parent.End()

	var statements []string
	for _, span := range recorder.Ended() {
		if span.Name() == "request" {
			continue
		}

		a.Equal(parent.SpanContext().SpanID(), span.Parent().SpanID(), span.Name())

		attrs := map[string]string{}
		for _, kv := range span.Attributes() {
			attrs[string(kv.Key)] = kv.Value.Emit()
			a.NotContains(kv.Value.Emit(), "secret@example.com")
		}
		a.Equal("sqlite", attrs["db.system"], span.Name())
		statements = append(statements, attrs["db.statement"])
	}

	a.Equal([]string{
		"CREATE TABLE people (email TEXT)",
		"INSERT INTO people (email) VALUES (?)",
		"SELECT email FROM people WHERE email = ?",
	}, statements)
}
