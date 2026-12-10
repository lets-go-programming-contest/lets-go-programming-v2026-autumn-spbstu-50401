package db_test

import (
	"errors"
	"task-6/internal/db"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

var (
	errQuery = errors.New("query failed")
	errRow   = errors.New("reading next row failed")
)

func TestGetNames(t *testing.T) {
	t.Parallel()

	testNames(t, "SELECT name FROM users", []string{"Anna", "Anna", "Ivan"}, db.DBService.GetNames)
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	testNames(t, "SELECT DISTINCT name FROM users", []string{"Anna", "Ivan"}, db.DBService.GetUniqueNames)
}

func testNames(t *testing.T, sql string, names []string, call func(db.DBService) ([]string, error)) {
	t.Helper()

	rows := sqlmock.NewRows([]string{"name"})
	for _, name := range names {
		rows.AddRow(name)
	}

	cases := []struct {
		name      string
		rows      *sqlmock.Rows
		queryErr  error
		want      []string
		wantErr   error
		errPrefix string
	}{
		{name: "success", rows: rows, want: names},
		{name: "empty", rows: sqlmock.NewRows([]string{"name"})},
		{name: "query_error", queryErr: errQuery, wantErr: errQuery, errPrefix: "db query:"},
		{
			name:      "scan_error",
			rows:      sqlmock.NewRows([]string{"name"}).AddRow(nil),
			errPrefix: "rows scanning:",
		},
		{
			name: "row_error",
			rows: sqlmock.NewRows([]string{"name"}).
				AddRow("Anna").
				AddRow("Ivan").
				RowError(1, errRow),
			wantErr:   errRow,
			errPrefix: "rows error:",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			require.NoError(t, err)

			t.Cleanup(func() {
				_ = mockDB.Close()
			})

			query := mock.ExpectQuery(sql)

			if tc.queryErr != nil {
				query.WillReturnError(tc.queryErr)
			} else {
				query.WillReturnRows(tc.rows).RowsWillBeClosed()
			}

			got, err := call(db.New(mockDB))

			if tc.errPrefix == "" {
				require.NoError(t, err)
			} else {
				require.ErrorContains(t, err, tc.errPrefix)
			}

			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
			}

			require.Equal(t, tc.want, got)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
