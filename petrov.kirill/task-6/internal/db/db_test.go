package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/alphabo1/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

var errr = errors.New("err")

type tst struct {
	nam    string
	rows   *sqlmock.Rows
	moc    error
	exp    []string
	errnee int
}

func TestGN(t *testing.T) {
	t.Parallel()

	var tstLst []tst
	tstLst = append(tstLst, tst{
		nam:  "first",
		rows: sqlmock.NewRows([]string{"name"}).AddRow("R1").AddRow("R2").AddRow("R3"),
		moc:  nil,
		exp:  []string{"R1", "R2", "R3"},
	})
	tstLst = append(tstLst, tst{
		nam:  "second",
		rows: nil,
		moc:  errr,
		exp:  nil,
	})
	tstLst = append(tstLst, tst{
		nam:    "scan",
		rows:   sqlmock.NewRows([]string{"name"}).AddRow(nil),
		moc:    nil,
		errnee: 1,
	})
	tstLst = append(tstLst, tst{
		nam:    "row",
		rows:   sqlmock.NewRows([]string{"name"}).AddRow("R1").RowError(0, errr),
		moc:    nil,
		errnee: 1,
	})

	for _, i := range tstLst {
		t.Run(i.nam, func(t *testing.T) {
			t.Parallel()

			dab, moc, err := sqlmock.New()
			require.NoError(t, err)

			defer dab.Close()
			ser := db.New(dab)
			ret := moc.ExpectQuery("SELECT name FROM users")

			if i.moc != nil {
				ret.WillReturnError(i.moc)
			} else {
				ret.WillReturnRows(i.rows)
			}

			res, err := ser.GetNames()

			switch {
			case i.moc != nil:
				require.ErrorIs(t, err, i.moc)
			case i.errnee == 1:
				require.Error(t, err)
			default:
				require.NoError(t, err)
			}

			require.Equal(t, i.exp, res)
			require.NoError(t, moc.ExpectationsWereMet())
		})
	}
}

func TestGUN(t *testing.T) {
	t.Parallel()

	var tstLst []tst
	tstLst = append(tstLst, tst{
		nam:  "first",
		rows: sqlmock.NewRows([]string{"name"}).AddRow("R1").AddRow("R2").AddRow("R3"),
		moc:  nil,
		exp:  []string{"R1", "R2", "R3"},
	})
	tstLst = append(tstLst, tst{
		nam:  "second",
		rows: nil,
		moc:  errr,
		exp:  nil,
	})
	tstLst = append(tstLst, tst{
		nam:    "scan",
		rows:   sqlmock.NewRows([]string{"name"}).AddRow(nil),
		moc:    nil,
		errnee: 1,
	})
	tstLst = append(tstLst, tst{
		nam:    "row",
		rows:   sqlmock.NewRows([]string{"name"}).AddRow("R1").RowError(0, errr),
		moc:    nil,
		errnee: 1,
	})

	for _, i := range tstLst {
		t.Run(i.nam, func(t *testing.T) {
			t.Parallel()

			dab, moc, err := sqlmock.New()
			require.NoError(t, err)

			defer dab.Close()
			ser := db.New(dab)
			ret := moc.ExpectQuery("SELECT DISTINCT name FROM users")

			if i.moc != nil {
				ret.WillReturnError(i.moc)
			} else {
				ret.WillReturnRows(i.rows)
			}

			res, err := ser.GetUniqueNames()

			switch {
			case i.moc != nil:
				require.ErrorIs(t, err, i.moc)
			case i.errnee == 1:
				require.Error(t, err)
			default:
				require.NoError(t, err)
			}

			require.Equal(t, i.exp, res)
			require.NoError(t, moc.ExpectationsWereMet())
		})
	}
}
