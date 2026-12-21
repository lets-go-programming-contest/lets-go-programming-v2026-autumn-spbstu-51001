package db_test

import (
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/dassrm/task-6/internal/db"
)

func TestGetNames(t *testing.T) {
	testNames(t, db.DBService.GetNames, "SELECT name FROM users", []string{"Anna", "Max", "Anna"})
}

func TestGetUniqueNames(t *testing.T) {
	testNames(t, db.DBService.GetUniqueNames, "SELECT DISTINCT name FROM users", []string{"Anna", "Max"})
}

func testNames(t *testing.T, get func(db.DBService) ([]string, error), query string, want []string) {
	t.Helper()

	t.Run("returns names in query order", func(t *testing.T) {
		service, expected := setupQuery(t, query)
		rows := sqlmock.NewRows([]string{"name"})
		for _, name := range want {
			rows.AddRow(name)
		}
		expected.WillReturnRows(rows).RowsWillBeClosed()

		names, err := get(service)
		require.NoError(t, err)
		require.Equal(t, want, names)
	})

	t.Run("empty result", func(t *testing.T) {
		service, expected := setupQuery(t, query)
		expected.WillReturnRows(sqlmock.NewRows([]string{"name"})).RowsWillBeClosed()

		names, err := get(service)
		require.NoError(t, err)
		require.Nil(t, names)
	})
}

func setupQuery(t *testing.T, query string) (db.DBService, *sqlmock.ExpectedQuery) {
	t.Helper()
	conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)
	t.Cleanup(func() {
		mock.ExpectClose()
		require.NoError(t, conn.Close())
		require.NoError(t, mock.ExpectationsWereMet())
	})

	return db.New(conn), mock.ExpectQuery(query).WithoutArgs()
}
