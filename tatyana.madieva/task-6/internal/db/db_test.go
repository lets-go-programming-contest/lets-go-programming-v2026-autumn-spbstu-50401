package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/lulliloo-ui/task-6/internal/db"
)

type rowTestDb struct {
	names       []string
	errExpected error
}

var testTable = []rowTestDb{
	{
		names: []string{"Ivan", "Gena"},
	},
	{
		names:       nil,
		errExpected: errors.New("ExpectedError"),
	},
}

func TestGetNames(t *testing.T) {
	for i, row := range testTable {
		t.Run("", func(t *testing.T) {
			mockDB, mock, err := sqlmock.New()
			if err != nil {
				t.Fatalf("an error '%s' was not expected when marshaling expected json data", err)
			}
			defer mockDB.Close()

			dbService := db.New(mockDB)

			mock.ExpectQuery("SELECT name FROM users").
				WillReturnRows(mockDbRows(row.names)).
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

func TestGetUniqueNames(t *testing.T) {
	for i, row := range testTable {
		t.Run("", func(t *testing.T) {
			mockDB, mock, err := sqlmock.New()
			if err != nil {
				t.Fatalf("an error '%s' was not expected when marshaling expected json data", err)
			}
			defer mockDB.Close()

			dbService := db.New(mockDB)

			mock.ExpectQuery("SELECT DISTINCT name FROM users").
				WillReturnRows(mockDbRows(row.names)).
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

func mockDbRows(names []string) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{"name"})
	for _, name := range names {
		rows = rows.AddRow(name)
	}
	return rows
}
