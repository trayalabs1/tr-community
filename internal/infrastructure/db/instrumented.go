package db

import (
	"database/sql"

	"github.com/XSAM/otelsql"
	semconv "go.opentelemetry.io/otel/semconv/v1.24.0"
)

func openInstrumented(driver, path string) (*sql.DB, error) {
	system := semconv.DBSystemSqlite
	if driver == "pgx" {
		system = semconv.DBSystemPostgreSQL
	}

	return otelsql.Open(driver, path,
		otelsql.WithAttributes(system),
		otelsql.WithDisableSkipErrMeasurement(true),
		otelsql.WithSpanOptions(otelsql.SpanOptions{
			DisableErrSkip:       true,
			OmitConnResetSession: true,
			OmitConnPrepare:      true,
			OmitConnectorConnect: true,
			OmitRows:             true,
		}),
	)
}
