package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"ru.dedalexeich/task-6/internal/db"
)

var (
	errQuery = errors.New("query failed")
	errRead  = errors.New("reading row failed")
)

type rowTestDB struct {
	names       []string
	errExpected error
	scanError   bool
	rowError    error
}

func mockDBRows(row rowTestDB) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{"name"})
	for _, name := range row.names {
		rows.AddRow(name)
	}

	if row.scanError {
		rows.AddRow(nil)
	}

	if row.rowError != nil {
		rows.RowError(1, row.rowError)
	}

	return rows
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	testTable := []rowTestDB{
		{names: []string{"Ivan", "Petr", "Ivan"}},
		{names: nil},
		{errExpected: errQuery},
		{names: []string{"Ivan", "Petr"}, rowError: errRead},
		{names: []string{"Ivan"}, scanError: true},
	}

	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)

	defer mockDB.Close()

	service := db.New(mockDB)

	for i, row := range testTable {
		mock.ExpectQuery("SELECT name FROM users").
			WillReturnRows(mockDBRows(row)).
			WillReturnError(row.errExpected)

		names, err := service.GetNames()
		if row.errExpected != nil {
			require.ErrorIs(t, err, row.errExpected, "row %d", i)
			require.Nil(t, names, "row %d", i)

			continue
		}

		if row.rowError != nil {
			require.ErrorIs(t, err, row.rowError, "row %d", i)
			require.Nil(t, names, "row %d", i)

			continue
		}

		if row.scanError {
			if err == nil {
				t.Errorf("row %d: expected a scan error", i)
			}

			require.Nil(t, names, "row %d", i)

			continue
		}

		require.NoError(t, err, "row %d", i)
		require.Equal(t, row.names, names, "row %d", i)
	}
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	testTable := []rowTestDB{
		{names: []string{"Ivan", "Petr"}},
		{names: nil},
		{errExpected: errQuery},
		{names: []string{"Ivan", "Petr"}, rowError: errRead},
		{names: []string{"Ivan"}, scanError: true},
	}

	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)

	defer mockDB.Close()

	service := db.New(mockDB)

	for i, row := range testTable {
		mock.ExpectQuery("SELECT DISTINCT name FROM users").
			WillReturnRows(mockDBRows(row)).
			WillReturnError(row.errExpected)

		names, err := service.GetUniqueNames()
		if row.errExpected != nil {
			require.ErrorIs(t, err, row.errExpected, "row %d", i)
			require.Nil(t, names, "row %d", i)

			continue
		}

		if row.rowError != nil {
			require.ErrorIs(t, err, row.rowError, "row %d", i)
			require.Nil(t, names, "row %d", i)

			continue
		}

		if row.scanError {
			if err == nil {
				t.Errorf("row %d: expected a scan error", i)
			}

			require.Nil(t, names, "row %d", i)

			continue
		}

		require.NoError(t, err, "row %d", i)
		require.Equal(t, row.names, names, "row %d", i)
	}
}
