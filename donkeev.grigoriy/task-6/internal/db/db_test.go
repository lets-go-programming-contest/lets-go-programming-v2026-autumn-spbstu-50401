package db_test

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/grisha-git/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

var (
	errConnectionFailed = errors.New("connection failed")
	errReadingFailed    = errors.New("reading failed")
)

type mockDB struct {
	database *sql.DB
	mock     sqlmock.Sqlmock
}

func newMockDB(t *testing.T) mockDB {
	t.Helper()

	database, mock, err := sqlmock.New(
		sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
	)

	require.NoError(t, err)

	t.Cleanup(func() {
		mock.ExpectClose()
		require.NoError(t, database.Close())
	})

	return mockDB{database: database, mock: mock}
}

func TestNew(t *testing.T) {
	t.Parallel()

	database := newMockDB(t).database

	service := db.New(database)

	require.Same(t, database, service.DB)
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	testNames(
		t,
		"SELECT name FROM users",
		db.DBService.GetNames,
		[]string{"Bob", "Dan", "Bob"},
	)
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	testNames(
		t,
		"SELECT DISTINCT name FROM users",
		db.DBService.GetUniqueNames,
		[]string{"Bob", "Dan"},
	)
}

func testNames(
	t *testing.T,
	query string,
	method func(db.DBService) ([]string, error),
	expectedNames []string,
) {
	t.Helper()

	successRows := sqlmock.NewRows([]string{"name"})

	for _, name := range expectedNames {
		successRows.AddRow(name)
	}

	tests := []struct {
		name        string
		rows        *sqlmock.Rows
		queryErr    error
		expected    []string
		expectedErr error
		errMessage  string
	}{
		{
			name:     "MultipleRows",
			rows:     successRows,
			expected: expectedNames,
		},
		{
			name: "EmptyRows",
			rows: sqlmock.NewRows([]string{"name"}),
		},
		{
			name:        "ConnectionError",
			queryErr:    errConnectionFailed,
			expectedErr: errConnectionFailed,
			errMessage:  "db query: connection failed",
		},
		{
			name: "ScanError",
			rows: sqlmock.NewRows([]string{"name"}).
				AddRow("Bob").
				AddRow(nil),
			errMessage: "rows scanning:",
		},
		{
			name: "RowsError",
			rows: sqlmock.NewRows([]string{"name"}).
				AddRow("Bob").
				AddRow("Dan").
				RowError(1, errReadingFailed),
			expectedErr: errReadingFailed,
			errMessage:  "rows error: reading failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mocked := newMockDB(t)
			database, mock := mocked.database, mocked.mock

			expectation := mock.ExpectQuery(query)

			if tt.queryErr != nil {
				expectation.WillReturnError(tt.queryErr)
			} else {
				expectation.WillReturnRows(tt.rows).
					RowsWillBeClosed()
			}

			service := db.New(database)

			result, err := method(service)

			switch {
			case tt.expectedErr != nil:
				require.ErrorIs(t, err, tt.expectedErr)
				require.EqualError(t, err, tt.errMessage)
			case tt.errMessage != "":
				require.ErrorContains(t, err, tt.errMessage)
			default:
				require.NoError(t, err)
			}

			require.Equal(t, tt.expected, result)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
