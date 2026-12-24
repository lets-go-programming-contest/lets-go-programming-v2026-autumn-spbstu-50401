package db_test

import (
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/RapidMindd/lets-go-programming-v2026-autumn-spbstu-50401/tarasenko.yaroslav/task-6/internal/db"
)

type nameQuery struct {
	label string
	sql   string
	read  func(db.DBService) ([]string, error)
}

func nameQueries() []nameQuery {
	return []nameQuery{
		{label: "all names", sql: "SELECT name FROM users", read: db.DBService.GetNames},
		{label: "unique names", sql: "SELECT DISTINCT name FROM users", read: db.DBService.GetUniqueNames},
	}
}

type databaseFixture struct {
	service db.DBService
	sqlmock.Sqlmock
}

func openMockDatabase(t *testing.T) databaseFixture {
	t.Helper()

	conn, fake, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)

	t.Cleanup(func() {
		require.NoError(t, fake.ExpectationsWereMet())
	})

	t.Cleanup(func() {
		fake.ExpectClose()
		require.NoError(t, conn.Close())
	})

	return databaseFixture{service: db.New(conn), Sqlmock: fake}
}

func TestReadNames(t *testing.T) {
	t.Parallel()

	for _, query := range nameQueries() {
		t.Run(query.label, func(t *testing.T) {
			t.Parallel()

			fixture := openMockDatabase(t)
			rows := sqlmock.NewRows([]string{"name"}).AddRow("Olga").AddRow("Pavel")

			fixture.ExpectQuery(query.sql).WillReturnRows(rows).RowsWillBeClosed()

			names, err := query.read(fixture.service)
			require.NoError(t, err)
			require.Equal(t, []string{"Olga", "Pavel"}, names)
		})
	}
}

func TestReadNamesWithNoRows(t *testing.T) {
	t.Parallel()

	for _, query := range nameQueries() {
		t.Run(query.label, func(t *testing.T) {
			t.Parallel()

			fixture := openMockDatabase(t)
			fixture.ExpectQuery(query.sql).
				WillReturnRows(sqlmock.NewRows([]string{"name"})).
				RowsWillBeClosed()

			names, err := query.read(fixture.service)
			require.NoError(t, err)
			require.Empty(t, names)
		})
	}
}
