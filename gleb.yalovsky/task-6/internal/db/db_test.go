package db_test

import (
	"database/sql"
	"io"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Degr3e/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

func newTestService(t *testing.T) (db.DBService, sqlmock.Sqlmock) {
	t.Helper()

	conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)

	t.Cleanup(func() {
		mock.ExpectClose()
		require.NoError(t, conn.Close())
		require.NoError(t, mock.ExpectationsWereMet())
	})

	return db.New(conn), mock
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	const query = "SELECT name FROM users"

	t.Run("keeps order and duplicates", func(t *testing.T) {
		t.Parallel()

		service, mock := newTestService(t)
		rows := sqlmock.NewRows([]string{"name"}).AddRow("Ivan").AddRow("Anna").AddRow("Ivan")
		mock.ExpectQuery(query).WillReturnRows(rows).RowsWillBeClosed()

		names, err := service.GetNames()
		require.NoError(t, err)
		require.Equal(t, []string{"Ivan", "Anna", "Ivan"}, names)
	})

	testNameQueries(t, query, db.DBService.GetNames)
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	const query = "SELECT DISTINCT name FROM users"

	t.Run("returns distinct names", func(t *testing.T) {
		t.Parallel()

		service, mock := newTestService(t)
		rows := sqlmock.NewRows([]string{"name"}).AddRow("Ivan").AddRow("Anna")
		mock.ExpectQuery(query).WillReturnRows(rows).RowsWillBeClosed()

		names, err := service.GetUniqueNames()
		require.NoError(t, err)
		require.Equal(t, []string{"Ivan", "Anna"}, names)
	})

	testNameQueries(t, query, db.DBService.GetUniqueNames)
}

func testNameQueries(t *testing.T, query string, getNames func(db.DBService) ([]string, error)) {
	t.Helper()

	t.Run("empty result", func(t *testing.T) {
		t.Parallel()

		service, mock := newTestService(t)
		rows := sqlmock.NewRows([]string{"name"})
		mock.ExpectQuery(query).WillReturnRows(rows).RowsWillBeClosed()

		names, err := getNames(service)
		require.NoError(t, err)
		require.Empty(t, names)
	})

	t.Run("query error", func(t *testing.T) {
		t.Parallel()

		service, mock := newTestService(t)
		mock.ExpectQuery(query).WillReturnError(sql.ErrConnDone)

		names, err := getNames(service)
		require.ErrorIs(t, err, sql.ErrConnDone)
		require.ErrorContains(t, err, "db query:")
		require.Nil(t, names)
	})

	t.Run("scan error", func(t *testing.T) {
		t.Parallel()

		service, mock := newTestService(t)
		rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
		mock.ExpectQuery(query).WillReturnRows(rows).RowsWillBeClosed()

		names, err := getNames(service)
		require.ErrorContains(t, err, "rows scanning:")
		require.Nil(t, names)
	})

	t.Run("row error", func(t *testing.T) {
		t.Parallel()

		service, mock := newTestService(t)
		rows := sqlmock.NewRows([]string{"name"}).AddRow("Ivan").AddRow("Anna")
		rows.RowError(1, io.ErrUnexpectedEOF)
		mock.ExpectQuery(query).WillReturnRows(rows).RowsWillBeClosed()

		names, err := getNames(service)
		require.ErrorIs(t, err, io.ErrUnexpectedEOF)
		require.ErrorContains(t, err, "rows error:")
		require.Nil(t, names)
	})
}
