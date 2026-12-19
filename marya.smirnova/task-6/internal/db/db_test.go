package db_test

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/SmirnovaMarya/task-6/internal/db"
)

var (
	queryErr = errors.New("query failed")
	rowErr   = errors.New("row iteration failed")
)

type mockDB struct {
	database *sql.DB
	mock     sqlmock.Sqlmock
}

func newMock(t *testing.T) *mockDB {
	t.Helper()

	database, mock, err := sqlmock.New(
		sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
	)
	require.NoError(t, err)

	mock.ExpectClose()

	t.Cleanup(func() {
		require.NoError(t, database.Close())
		require.NoError(t, mock.ExpectationsWereMet())
	})

	return &mockDB{
		database: database,
		mock:     mock,
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	handle := newMock(t)

	handle.mock.ExpectQuery("SELECT name FROM users").
		WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow("Ada").AddRow("Grace"))

	names, err := db.New(handle.database).GetNames()

	require.NoError(t, err)
	require.Equal(t, []string{"Ada", "Grace"}, names)
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	handle := newMock(t)

	handle.mock.ExpectQuery("SELECT DISTINCT name FROM users").
		WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow("Ada").AddRow("Grace"))

	names, err := db.New(handle.database).GetUniqueNames()

	require.NoError(t, err)
	require.Equal(t, []string{"Ada", "Grace"}, names)
}

func TestGetNamesQueryError(t *testing.T) {
	t.Parallel()

	handle := newMock(t)

	handle.mock.ExpectQuery("SELECT name FROM users").
		WillReturnError(queryErr)

	names, err := db.New(handle.database).GetNames()

	require.ErrorIs(t, err, queryErr)
	require.Nil(t, names)
}

func TestGetUniqueNamesQueryError(t *testing.T) {
	t.Parallel()

	handle := newMock(t)

	handle.mock.ExpectQuery("SELECT DISTINCT name FROM users").
		WillReturnError(queryErr)

	names, err := db.New(handle.database).GetUniqueNames()

	require.ErrorIs(t, err, queryErr)
	require.Nil(t, names)
}

func TestGetNamesScanFailure(t *testing.T) {
	t.Parallel()

	handle := newMock(t)

	handle.mock.ExpectQuery("SELECT name FROM users").
		WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow(nil))

	names, err := db.New(handle.database).GetNames()

	require.ErrorContains(t, err, "rows scanning")
	require.Nil(t, names)
}

func TestGetNamesRowError(t *testing.T) {
	t.Parallel()

	handle := newMock(t)

	handle.mock.ExpectQuery("SELECT name FROM users").
		WillReturnRows(
			sqlmock.NewRows([]string{"name"}).
				AddRow("Ada").
				RowError(0, rowErr),
		)

	names, err := db.New(handle.database).GetNames()

	require.ErrorIs(t, err, rowErr)
	require.Nil(t, names)
}
