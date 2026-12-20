package db_test

import (
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
	"github.com/z1u1b/task-6/internal/db"
)

func TestGetNames(t *testing.T) {
	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer mockDB.Close()

	dbService := db.New(mockDB)
	expectedNames := []string{"Ivan", "Anna", "Ivan"}

	rows := sqlmock.NewRows([]string{"name"})
	for _, name := range expectedNames {
		rows.AddRow(name)
	}

	mock.ExpectQuery("SELECT name FROM users").WillReturnRows(rows)

	names, err := dbService.GetNames()
	require.NoError(t, err)
	require.Equal(t, expectedNames, names)
	require.NoError(t, mock.ExpectationsWereMet())
}
