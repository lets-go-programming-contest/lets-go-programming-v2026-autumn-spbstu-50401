package db_test

import (
	"errors"
	"testing"

	"github.com/AxellorWave/task-6/internal/db"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

const (
	namesQuery       = "SELECT name FROM users"
	uniqueNamesQuery = "SELECT DISTINCT name FROM users"
)

var (
	errQuery = errors.New("query failed")
	errRows  = errors.New("rows failed")
)

type namesGetter func(service db.DBService) ([]string, error)

type dbTestCase struct {
	name        string
	prepare     func(mock sqlmock.Sqlmock, query string)
	expected    []string
	expectedErr error
	errContains string
}

func dbTestCases() []dbTestCase {
	return []dbTestCase{
		{
			name: "several rows",
			prepare: func(mock sqlmock.Sqlmock, query string) {
				rows := sqlmock.NewRows([]string{"name"}).AddRow("Danil").AddRow("Ivan").AddRow("Danil")
				mock.ExpectQuery(query).WillReturnRows(rows)
			},
			expected: []string{"Danil", "Ivan", "Danil"},
		},
		{
			name: "empty result",
			prepare: func(mock sqlmock.Sqlmock, query string) {
				mock.ExpectQuery(query).WillReturnRows(sqlmock.NewRows([]string{"name"}))
			},
			expected: nil,
		},
		{
			name: "query error",
			prepare: func(mock sqlmock.Sqlmock, query string) {
				mock.ExpectQuery(query).WillReturnError(errQuery)
			},
			expectedErr: errQuery,
			errContains: "db query",
		},
		{
			name: "scan error",
			prepare: func(mock sqlmock.Sqlmock, query string) {
				mock.ExpectQuery(query).WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow(nil))
			},
			errContains: "rows scanning",
		},
		{
			name: "rows error",
			prepare: func(mock sqlmock.Sqlmock, query string) {
				rows := sqlmock.NewRows([]string{"name"}).AddRow("Danil").RowError(0, errRows)
				mock.ExpectQuery(query).WillReturnRows(rows)
			},
			expectedErr: errRows,
			errContains: "rows error",
		},
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	runDBTestCases(t, namesQuery, db.DBService.GetNames)
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	runDBTestCases(t, uniqueNamesQuery, db.DBService.GetUniqueNames)
}

func TestNew(t *testing.T) {
	t.Parallel()

	mockDB, _, err := sqlmock.New()
	require.NoError(t, err)

	defer mockDB.Close()

	service := db.New(mockDB)

	require.Equal(t, mockDB, service.DB)
}

func runDBTestCases(t *testing.T, query string, getNames namesGetter) {
	t.Helper()

	for _, testCase := range dbTestCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			require.NoError(t, err)

			defer mockDB.Close()

			testCase.prepare(mock, query)

			names, err := getNames(db.New(mockDB))

			if testCase.errContains != "" {
				require.ErrorContains(t, err, testCase.errContains)
				require.Nil(t, names)
			} else {
				require.NoError(t, err)
				require.Equal(t, testCase.expected, names)
			}

			if testCase.expectedErr != nil {
				require.ErrorIs(t, err, testCase.expectedErr)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
