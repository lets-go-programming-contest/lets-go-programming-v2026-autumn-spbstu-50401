package db_test

import (
	"errors"
	"reflect"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/qqiwi/task-6/internal/db"
)

var (
	errQueryFailed = errors.New("query failed")
	errRowFailed   = errors.New("row failed")
)

func TestNamesQueries(t *testing.T) {
	t.Parallel()

	methods := []struct {
		name  string
		query string
		call  func(db.DBService) ([]string, error)
	}{
		{"names", "SELECT name FROM users", db.DBService.GetNames},
		{"unique", "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames},
	}

	for _, method := range methods {
		t.Run(method.name, func(t *testing.T) {
			t.Parallel()

			testQueryScenarios(t, method.query, method.call)
		})
	}
}

func testQueryScenarios(t *testing.T, query string, call func(db.DBService) ([]string, error)) {
	t.Helper()

	cases := []struct {
		name       string
		rows       *sqlmock.Rows
		queryError error
		want       []string
		wantError  error
	}{
		{"two rows", sqlmock.NewRows([]string{"name"}).AddRow("Ana").AddRow("Boris"), nil, []string{"Ana", "Boris"}, nil},
		{"empty", sqlmock.NewRows([]string{"name"}), nil, nil, nil},
		{"query error", nil, errQueryFailed, nil, errQueryFailed},
		{"scan error", sqlmock.NewRows([]string{"name"}).AddRow(nil), nil, nil, nil},
		{
			"rows error",
			sqlmock.NewRows([]string{"name"}).AddRow("Ana").AddRow("Boris").RowError(1, errRowFailed),
			nil, nil, errRowFailed,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			connection, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}

			defer connection.Close()

			expectation := mock.ExpectQuery(regexp.QuoteMeta(query))

			if tc.queryError != nil {
				expectation.WillReturnError(tc.queryError)
			} else {
				expectation.WillReturnRows(tc.rows)
			}

			got, err := call(db.New(connection))

			if tc.name == "scan error" {
				if err == nil {
					t.Fatal("expected scan error")
				}
			} else if !errors.Is(err, tc.wantError) || (tc.wantError == nil && err != nil) {
				t.Fatalf("error = %v, want %v", err, tc.wantError)
			}

			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("names = %v, want %v", got, tc.want)
			}

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
