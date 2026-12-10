package db_test

import (
	"database/sql"
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/ArtConion/task-6/internal/db"
)

const (
	namesQuery  = "SELECT name FROM users"
	uniqueQuery = "SELECT DISTINCT name FROM users"
)

var (
	errQuery = errors.New("query failed")
	errRows  = errors.New("rows failed")
)

func newMock(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()

	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)

	t.Cleanup(func() { _ = sqlDB.Close() })

	return sqlDB, mock
}

func TestGetNamesSuccess(t *testing.T) {
	t.Parallel()

	service, mock := newMock(t)

	mock.ExpectQuery(regexp.QuoteMeta(namesQuery)).
		WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow("alice").AddRow("bob"))

	names, err := db.New(service).GetNames()

	require.NoError(t, err)
	require.Equal(t, []string{"alice", "bob"}, names)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetNamesQueryError(t *testing.T) {
	t.Parallel()

	service, mock := newMock(t)

	mock.ExpectQuery(regexp.QuoteMeta(namesQuery)).WillReturnError(errQuery)

	names, err := db.New(service).GetNames()

	require.ErrorContains(t, err, "db query")
	require.Nil(t, names)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetNamesScanError(t *testing.T) {
	t.Parallel()

	service, mock := newMock(t)

	mock.ExpectQuery(regexp.QuoteMeta(namesQuery)).
		WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow(nil))

	names, err := db.New(service).GetNames()

	require.ErrorContains(t, err, "rows scanning")
	require.Nil(t, names)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetNamesRowsError(t *testing.T) {
	t.Parallel()

	service, mock := newMock(t)

	mock.ExpectQuery(regexp.QuoteMeta(namesQuery)).
		WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow("alice").RowError(0, errRows))

	names, err := db.New(service).GetNames()

	require.ErrorContains(t, err, "rows error")
	require.Nil(t, names)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetUniqueNamesSuccess(t *testing.T) {
	t.Parallel()

	service, mock := newMock(t)

	mock.ExpectQuery(regexp.QuoteMeta(uniqueQuery)).
		WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow("alice").AddRow("carol"))

	names, err := db.New(service).GetUniqueNames()

	require.NoError(t, err)
	require.Equal(t, []string{"alice", "carol"}, names)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetUniqueNamesQueryError(t *testing.T) {
	t.Parallel()

	service, mock := newMock(t)

	mock.ExpectQuery(regexp.QuoteMeta(uniqueQuery)).WillReturnError(errQuery)

	names, err := db.New(service).GetUniqueNames()

	require.ErrorContains(t, err, "db query")
	require.Nil(t, names)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetUniqueNamesScanError(t *testing.T) {
	t.Parallel()

	service, mock := newMock(t)

	mock.ExpectQuery(regexp.QuoteMeta(uniqueQuery)).
		WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow(nil))

	names, err := db.New(service).GetUniqueNames()

	require.ErrorContains(t, err, "rows scanning")
	require.Nil(t, names)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetUniqueNamesRowsError(t *testing.T) {
	t.Parallel()

	service, mock := newMock(t)

	mock.ExpectQuery(regexp.QuoteMeta(uniqueQuery)).
		WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow("alice").RowError(0, errRows))

	names, err := db.New(service).GetUniqueNames()

	require.ErrorContains(t, err, "rows error")
	require.Nil(t, names)
	require.NoError(t, mock.ExpectationsWereMet())
}
