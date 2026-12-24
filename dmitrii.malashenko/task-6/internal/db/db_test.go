package db_test

import (
	"database/sql"
	"errors"
	"io"
	"slices"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/dmitrii-malashenko/task-6/internal/db"
)

func TestGetNames(t *testing.T) {
	t.Parallel()

	testNames(t, db.DBService.GetNames, "SELECT name FROM users", []string{"Anna", "Ivan", "Anna"})
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	testNames(t, db.DBService.GetUniqueNames, "SELECT DISTINCT name FROM users", []string{"Anna", "Ivan"})
}

func testNames(t *testing.T, get func(db.DBService) ([]string, error), query string, names []string) {
	t.Helper()

	queryErr := sql.ErrConnDone
	readErr := io.ErrUnexpectedEOF
	rows := func() *sqlmock.Rows {
		return sqlmock.NewRows([]string{"name"})
	}
	result := rows()

	for _, name := range names {
		result.AddRow(name)
	}

	cases := []struct {
		name     string
		rows     *sqlmock.Rows
		queryErr error
		want     []string
		wantErr  error
		scanErr  bool
	}{
		{name: "success", rows: result, want: names},
		{name: "empty", rows: rows()},
		{name: "query error", queryErr: queryErr, wantErr: queryErr},
		{name: "scan error", rows: rows().AddRow("Anna").AddRow(nil), scanErr: true},
		{name: "read error", rows: rows().AddRow("Anna").AddRow("Ivan").RowError(1, readErr), wantErr: readErr},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			if err != nil {
				t.Fatal(err)
			}

			defer conn.Close()

			expected := mock.ExpectQuery(query).WithoutArgs()

			if tc.queryErr != nil {
				expected.WillReturnError(tc.queryErr)
			} else {
				expected.WillReturnRows(tc.rows).RowsWillBeClosed()
			}

			got, err := get(db.New(conn))

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}

			if tc.scanErr {
				if err == nil {
					t.Error("expected an error scanning NULL into a string")
				}
			} else if !errors.Is(err, tc.wantErr) {
				t.Errorf("got error %v, want %v", err, tc.wantErr)
			}

			if !slices.Equal(got, tc.want) {
				t.Errorf("got names %v, want %v", got, tc.want)
			}
		})
	}
}
