package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/lulliloo-ui/task-6/internal/db"
)

//nolint:gochecknoglobals // static test errors
var (
	errExpected = errors.New("ExpectedError")
	errRows     = errors.New("rows error")
)

type rowTestDB struct {
	names       []string
	errExpected error
}

//nolint:gochecknoglobals // test table for table-driven tests
var testTable = []rowTestDB{
	{
		names: []string{"Ivan", "Gena"},
	},
	{
		names:       nil,
		errExpected: errExpected,
	},
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	for i, row := range testTable {
		t.Run("", func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New()
			if err != nil {
				t.Fatalf("an error '%s' was not expected when marshaling expected json data", err)
			}
			defer mockDB.Close()

			dbService := db.New(mockDB)

			mock.ExpectQuery("SELECT name FROM users").
				WillReturnRows(mockDBRows(row.names)).
				WillReturnError(row.errExpected)

			names, err := dbService.GetNames()

			if row.errExpected != nil {
				require.ErrorIs(t, err, row.errExpected, "row: %d", i)
				require.Nil(t, names, "row: %d, names must be nil", i)

				return
			}

			require.NoError(t, err, "row: %d", i)
			require.Equal(t, row.names, names, "row: %d", i)
		})
	}
}

func TestGetNamesScanError(t *testing.T) {
	t.Parallel()

	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer mockDB.Close()

	dbService := db.New(mockDB)

	mock.ExpectQuery("SELECT name FROM users").
		WillReturnRows(sqlmock.NewRows([]string{"name", "extra"}).
			AddRow("Ivan", "extra"))

	names, err := dbService.GetNames()
	require.Error(t, err)
	require.Nil(t, names)
	require.Contains(t, err.Error(), "rows scanning")
}

func TestGetNamesRowsErr(t *testing.T) {
	t.Parallel()

	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer mockDB.Close()

	dbService := db.New(mockDB)

	mock.ExpectQuery("SELECT name FROM users").
		WillReturnRows(sqlmock.NewRows([]string{"name"}).
			AddRow("Ivan").
			AddRow("Gena").
			RowError(1, errRows))

	names, err := dbService.GetNames()
	require.Error(t, err)
	require.Nil(t, names)
	require.Contains(t, err.Error(), "rows error")
	require.ErrorIs(t, err, errRows)
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	for i, row := range testTable {
		t.Run("", func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New()
			if err != nil {
				t.Fatalf("an error '%s' was not expected when marshaling expected json data", err)
			}
			defer mockDB.Close()

			dbService := db.New(mockDB)

			mock.ExpectQuery("SELECT DISTINCT name FROM users").
				WillReturnRows(mockDBRows(row.names)).
				WillReturnError(row.errExpected)

			names, err := dbService.GetUniqueNames()

			if row.errExpected != nil {
				require.ErrorIs(t, err, row.errExpected, "row: %d", i)
				require.Nil(t, names, "row: %d, names must be nil", i)

				return
			}

			require.NoError(t, err, "row: %d", i)
			require.Equal(t, row.names, names, "row: %d", i)
		})
	}
}

func TestGetUniqueNamesScanError(t *testing.T) {
	t.Parallel()

	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer mockDB.Close()

	dbService := db.New(mockDB)

	mock.ExpectQuery("SELECT DISTINCT name FROM users").
		WillReturnRows(sqlmock.NewRows([]string{"name", "extra"}).
			AddRow("Ivan", "extra"))

	names, err := dbService.GetUniqueNames()
	require.Error(t, err)
	require.Nil(t, names)
	require.Contains(t, err.Error(), "rows scanning")
}

func TestGetUniqueNamesRowsErr(t *testing.T) {
	t.Parallel()

	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer mockDB.Close()

	dbService := db.New(mockDB)

	mock.ExpectQuery("SELECT DISTINCT name FROM users").
		WillReturnRows(sqlmock.NewRows([]string{"name"}).
			AddRow("Ivan").
			AddRow("Gena").
			RowError(1, errRows))

	names, err := dbService.GetUniqueNames()
	require.Error(t, err)
	require.Nil(t, names)
	require.Contains(t, err.Error(), "rows error")
	require.ErrorIs(t, err, errRows)
}

func mockDBRows(names []string) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{"name"})
	for _, name := range names {
		rows = rows.AddRow(name)
	}

	return rows
}
