package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/kirilich/task-6/internal/db"
)

func newTestService(t *testing.T) (db.DBService, sqlmock.Sqlmock) {
	t.Helper()

	connection, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)

	t.Cleanup(func() {
		mock.ExpectClose()
		require.NoError(t, connection.Close())
		require.NoError(t, mock.ExpectationsWereMet())
	})

	return db.New(connection), mock
}

func TestGetNames(t *testing.T) {
	testNameQueries(t, "SELECT name FROM users", db.DBService.GetNames, []string{"Anna", "Pavel", "Anna"})
}

func TestGetUniqueNames(t *testing.T) {
	testNameQueries(t, "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames, []string{"Anna", "Pavel"})
}

func testNameQueries(
	t *testing.T,
	query string,
	getNames func(db.DBService) ([]string, error),
	expectedNames []string,
) {
	t.Helper()

	t.Run("success", func(t *testing.T) {
		service, mock := newTestService(t)
		rows := sqlmock.NewRows([]string{"name"})

		for _, name := range expectedNames {
			rows.AddRow(name)
		}

		mock.ExpectQuery(query).WillReturnRows(rows).RowsWillBeClosed()

		names, err := getNames(service)
		require.NoError(t, err)
		require.Equal(t, expectedNames, names)
	})

	t.Run("empty result", func(t *testing.T) {
		service, mock := newTestService(t)
		mock.ExpectQuery(query).WillReturnRows(sqlmock.NewRows([]string{"name"})).RowsWillBeClosed()

		names, err := getNames(service)
		require.NoError(t, err)
		require.Nil(t, names)
	})

	t.Run("query error", func(t *testing.T) {
		service, mock := newTestService(t)
		queryErr := errors.New("query failed")
		mock.ExpectQuery(query).WillReturnError(queryErr)

		names, err := getNames(service)
		require.ErrorIs(t, err, queryErr)
		require.ErrorContains(t, err, "db query:")
		require.Nil(t, names)
	})

	t.Run("scan error", func(t *testing.T) {
		service, mock := newTestService(t)
		rows := sqlmock.NewRows([]string{"name"}).AddRow("Anna").AddRow(nil)
		mock.ExpectQuery(query).WillReturnRows(rows).RowsWillBeClosed()

		names, err := getNames(service)
		require.ErrorContains(t, err, "rows scanning:")
		require.Nil(t, names)
	})

	t.Run("row error", func(t *testing.T) {
		service, mock := newTestService(t)
		rowErr := errors.New("row read failed")
		rows := sqlmock.NewRows([]string{"name"}).AddRow("Anna").AddRow("Pavel").RowError(1, rowErr)
		mock.ExpectQuery(query).WillReturnRows(rows).RowsWillBeClosed()

		names, err := getNames(service)
		require.ErrorIs(t, err, rowErr)
		require.ErrorContains(t, err, "rows error:")
		require.Nil(t, names)
	})
}
