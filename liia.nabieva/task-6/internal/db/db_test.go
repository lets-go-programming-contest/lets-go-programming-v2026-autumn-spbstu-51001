package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/kirilich/task-6/internal/db"
)

var (
	errQueryFailed = errors.New("query failed")
	errRowRead     = errors.New("row read failed")
)

type testService struct {
	service db.DBService
	mock    sqlmock.Sqlmock
}

func newTestService(t *testing.T) testService {
	t.Helper()

	connection, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)

	t.Cleanup(func() {
		mock.ExpectClose()
		require.NoError(t, connection.Close())
		require.NoError(t, mock.ExpectationsWereMet())
	})

	return testService{
		service: db.New(connection),
		mock:    mock,
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	testNameQueries(t, "SELECT name FROM users", db.DBService.GetNames, []string{"Anna", "Pavel", "Anna"})
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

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
		t.Parallel()

		fixture := newTestService(t)
		rows := sqlmock.NewRows([]string{"name"})

		for _, name := range expectedNames {
			rows.AddRow(name)
		}

		fixture.mock.ExpectQuery(query).WillReturnRows(rows).RowsWillBeClosed()

		names, err := getNames(fixture.service)
		require.NoError(t, err)
		require.Equal(t, expectedNames, names)
	})

	t.Run("empty result", func(t *testing.T) {
		t.Parallel()

		fixture := newTestService(t)
		fixture.mock.ExpectQuery(query).WillReturnRows(sqlmock.NewRows([]string{"name"})).RowsWillBeClosed()

		names, err := getNames(fixture.service)
		require.NoError(t, err)
		require.Nil(t, names)
	})

	t.Run("query error", func(t *testing.T) {
		t.Parallel()

		fixture := newTestService(t)
		fixture.mock.ExpectQuery(query).WillReturnError(errQueryFailed)

		names, err := getNames(fixture.service)
		require.ErrorIs(t, err, errQueryFailed)
		require.ErrorContains(t, err, "db query:")
		require.Nil(t, names)
	})

	t.Run("scan error", func(t *testing.T) {
		t.Parallel()

		fixture := newTestService(t)
		rows := sqlmock.NewRows([]string{"name"}).AddRow("Anna").AddRow(nil)
		fixture.mock.ExpectQuery(query).WillReturnRows(rows).RowsWillBeClosed()

		names, err := getNames(fixture.service)
		require.ErrorContains(t, err, "rows scanning:")
		require.Nil(t, names)
	})

	t.Run("row error", func(t *testing.T) {
		t.Parallel()

		fixture := newTestService(t)
		rows := sqlmock.NewRows([]string{"name"}).AddRow("Anna").AddRow("Pavel").RowError(1, errRowRead)
		fixture.mock.ExpectQuery(query).WillReturnRows(rows).RowsWillBeClosed()

		names, err := getNames(fixture.service)
		require.ErrorIs(t, err, errRowRead)
		require.ErrorContains(t, err, "rows error:")
		require.Nil(t, names)
	})
}
