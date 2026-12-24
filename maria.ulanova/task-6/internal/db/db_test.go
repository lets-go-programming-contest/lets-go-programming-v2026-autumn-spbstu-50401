package db_test

import (
	"errors"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"

	"maria.ulanova/task-6/internal/db"
)

var errDatabase = errors.New("database error")

func TestGetNames(t *testing.T) {
	t.Parallel()

	testDatabaseMethods(t, "SELECT name FROM users",
		func(service db.DBService) ([]string, error) {
			return service.GetNames()
		})
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	testDatabaseMethods(t, "SELECT DISTINCT name FROM users",
		func(service db.DBService) ([]string, error) {
			return service.GetUniqueNames()
		})
}

func testDatabaseMethods(
	t *testing.T,
	query string,
	method func(db.DBService) ([]string, error),
) {
	t.Helper()

	tests := []struct {
		name          string
		rows          *sqlmock.Rows
		queryError    error
		expected      []string
		errorContains string
	}{
		{
			name: "successful query",
			rows: sqlmock.NewRows([]string{"name"}).
				AddRow("Anna").
				AddRow("Maria"),
			expected: []string{"Anna", "Maria"},
		},
		{
			name: "empty result",
			rows: sqlmock.NewRows([]string{"name"}),
		},
		{
			name:          "query error",
			queryError:    errDatabase,
			errorContains: "db query",
		},
		{
			name: "scan error",
			rows: sqlmock.NewRows([]string{"name"}).
				AddRow(nil),
			errorContains: "rows scanning",
		},
		{
			name: "rows error",
			rows: sqlmock.NewRows([]string{"name"}).
				AddRow("Anna").
				AddRow("Maria").
				RowError(1, errDatabase),
			errorContains: "rows error",
		},
	}

	for _, testCase := range tests {
		testCase := testCase

		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			connection, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer connection.Close()

			expectation := mock.ExpectQuery(regexp.QuoteMeta(query))

			if testCase.queryError != nil {
				expectation.WillReturnError(testCase.queryError)
			} else {
				expectation.WillReturnRows(testCase.rows)
			}

			service := db.New(connection)
			actual, err := method(service)

			if testCase.errorContains != "" {
				if err == nil ||
					!strings.Contains(err.Error(), testCase.errorContains) {
					t.Fatalf("unexpected error: %v", err)
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}

				if !reflect.DeepEqual(actual, testCase.expected) {
					t.Fatalf("expected %v, got %v",
						testCase.expected, actual)
				}
			}

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
