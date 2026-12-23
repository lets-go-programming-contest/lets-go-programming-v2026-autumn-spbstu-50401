package db_test

import (
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/PodySIN/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

var (
	errQuery = errors.New("query error")
	errRows  = errors.New("rows error")
)

type methodCase struct {
	name   string
	query  string
	method func(db.DBService) ([]string, error)
}

func methods() []methodCase {
	return []methodCase{
		{
			name:   "GetNames",
			query:  "SELECT name FROM users",
			method: db.DBService.GetNames,
		},
		{
			name:   "GetUniqueNames",
			query:  "SELECT DISTINCT name FROM users",
			method: db.DBService.GetUniqueNames,
		},
	}
}

func TestNew(t *testing.T) {
	t.Parallel()

	sqlDB, _, err := sqlmock.New()
	require.NoError(t, err)
	defer sqlDB.Close()

	service := db.New(sqlDB)
	require.Equal(t, sqlDB, service.DB)
}

func TestDBService_Methods(t *testing.T) {
	t.Parallel()

	for _, m := range methods() {
		t.Run(m.name, func(t *testing.T) {
			t.Parallel()

			tests := []struct {
				name    string
				setup   func(mock sqlmock.Sqlmock, query string)
				want    []string
				wantErr string
				errIs   error
			}{
				{
					name: "success",
					setup: func(mock sqlmock.Sqlmock, query string) {
						rows := sqlmock.NewRows([]string{"name"}).
							AddRow("Alice").
							AddRow("Bob")
						mock.ExpectQuery(regexp.QuoteMeta(query)).WillReturnRows(rows)
					},
					want: []string{"Alice", "Bob"},
				},
				{
					name: "success with empty result",
					setup: func(mock sqlmock.Sqlmock, query string) {
						rows := sqlmock.NewRows([]string{"name"})
						mock.ExpectQuery(regexp.QuoteMeta(query)).WillReturnRows(rows)
					},
					want: nil,
				},
				{
					name: "query error",
					setup: func(mock sqlmock.Sqlmock, query string) {
						mock.ExpectQuery(regexp.QuoteMeta(query)).WillReturnError(errQuery)
					},
					wantErr: "db query: query error",
					errIs:   errQuery,
				},
				{
					name: "scan error",
					setup: func(mock sqlmock.Sqlmock, query string) {
						// NULL нельзя сканировать в string.
						rows := sqlmock.NewRows([]string{"name"}).AddRow(nil)
						mock.ExpectQuery(regexp.QuoteMeta(query)).WillReturnRows(rows)
					},
					wantErr: "rows scanning: ",
				},
				{
					name: "rows error",
					setup: func(mock sqlmock.Sqlmock, query string) {
						rows := sqlmock.NewRows([]string{"name"}).
							AddRow("Alice").
							AddRow("Bob").
							RowError(1, errRows)
						mock.ExpectQuery(regexp.QuoteMeta(query)).WillReturnRows(rows)
					},
					wantErr: "rows error: rows error",
					errIs:   errRows,
				},
			}

			for _, tc := range tests {
				t.Run(tc.name, func(t *testing.T) {
					t.Parallel()

					sqlDB, mock, err := sqlmock.New()
					require.NoError(t, err)
					defer sqlDB.Close()

					tc.setup(mock, m.query)

					got, err := m.method(db.New(sqlDB))

					if tc.wantErr != "" {
						require.Error(t, err)
						require.Contains(t, err.Error(), tc.wantErr)

						if tc.errIs != nil {
							require.ErrorIs(t, err, tc.errIs)
						}

						require.Nil(t, got)
						require.NoError(t, mock.ExpectationsWereMet())

						return
					}

					require.NoError(t, err)
					require.Equal(t, tc.want, got)
					require.NoError(t, mock.ExpectationsWereMet())
				})
			}
		})
	}
}
