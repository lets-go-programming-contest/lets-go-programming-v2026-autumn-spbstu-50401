package db_test

import (
	"database/sql"
	"io"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func TestReadNamesOnQueryError(t *testing.T) {
	t.Parallel()

	for _, query := range nameQueries() {
		t.Run(query.label, func(t *testing.T) {
			t.Parallel()

			fixture := openMockDatabase(t)
			fixture.ExpectQuery(query.sql).WillReturnError(sql.ErrConnDone)

			names, err := query.read(fixture.service)
			require.ErrorIs(t, err, sql.ErrConnDone)
			require.Nil(t, names)
		})
	}
}

func TestReadNamesOnScanError(t *testing.T) {
	t.Parallel()

	for _, query := range nameQueries() {
		t.Run(query.label, func(t *testing.T) {
			t.Parallel()

			fixture := openMockDatabase(t)
			rows := sqlmock.NewRows([]string{"name"}).AddRow("Olga").AddRow(nil)

			fixture.ExpectQuery(query.sql).WillReturnRows(rows).RowsWillBeClosed()

			names, err := query.read(fixture.service)
			require.ErrorContains(t, err, "rows scanning")
			require.Nil(t, names)
		})
	}
}

func TestReadNamesOnRowError(t *testing.T) {
	t.Parallel()

	for _, query := range nameQueries() {
		t.Run(query.label, func(t *testing.T) {
			t.Parallel()

			fixture := openMockDatabase(t)
			rows := sqlmock.NewRows([]string{"name"}).
				AddRow("Olga").
				AddRow("Pavel").
				RowError(1, io.ErrUnexpectedEOF)

			fixture.ExpectQuery(query.sql).WillReturnRows(rows).RowsWillBeClosed()

			names, err := query.read(fixture.service)
			require.ErrorIs(t, err, io.ErrUnexpectedEOF)
			require.Nil(t, names)
		})
	}
}
