package db_test

import (
	"errors"
	"reflect"
	"strings"
	"task-6/internal/db"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

var (
	errConnectionFailed = errors.New("connection failed")
	errIterationFailed  = errors.New("iteration failed")
)

func TestDBServiceGetNames(t *testing.T) {
	t.Parallel()

	testGetNames(t, "SELECT name FROM users", func(service db.DBService) ([]string, error) {
		return service.GetNames()
	})
}

func TestDBServiceGetUniqueNames(t *testing.T) {
	t.Parallel()

	testGetNames(t, "SELECT DISTINCT name FROM users", func(service db.DBService) ([]string, error) {
		return service.GetUniqueNames()
	})
}

func testGetNames(
	t *testing.T,
	query string,
	get func(db.DBService) ([]string, error),
) {
	t.Helper()

	tests := []struct {
		name       string
		rows       *sqlmock.Rows
		queryError error
		want       []string
		wantError  string
	}{
		{
			name: "success",
			rows: sqlmock.NewRows([]string{"name"}).
				AddRow("Alice").
				AddRow("Bob").
				AddRow("Charlie"),
			want: []string{"Alice", "Bob", "Charlie"},
		},
		{
			name: "empty result",
			rows: sqlmock.NewRows([]string{"name"}),
			want: nil,
		},
		{
			name:       "query error",
			queryError: errConnectionFailed,
			wantError:  "db query",
		},
		{
			name: "scan error",
			rows: sqlmock.NewRows([]string{"name", "extra"}).
				AddRow("Alice", "unexpected"),
			wantError: "rows scanning",
		},
		{
			name: "rows error",
			rows: sqlmock.NewRows([]string{"name"}).
				AddRow("Alice").
				RowError(0, errIterationFailed),
			wantError: "rows error",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			sqlDB, mock, err := sqlmock.New()
			if err != nil {
				t.Fatalf("creating sqlmock: %v", err)
			}
			defer sqlDB.Close()

			expectation := mock.ExpectQuery(query)

			if test.queryError != nil {
				expectation.WillReturnError(test.queryError)
			} else {
				expectation.WillReturnRows(test.rows).RowsWillBeClosed()
			}

			service := db.New(sqlDB)

			got, err := get(service)

			if test.wantError != "" {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				if !strings.Contains(err.Error(), test.wantError) {
					t.Fatalf(
						"error %q does not contain %q",
						err.Error(),
						test.wantError,
					)
				}
			} else if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if test.wantError == "" && !reflect.DeepEqual(got, test.want) {
				t.Fatalf("got %v, want %v", got, test.want)
			}

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatalf("unmet SQL expectations: %v", err)
			}
		})
	}
}
