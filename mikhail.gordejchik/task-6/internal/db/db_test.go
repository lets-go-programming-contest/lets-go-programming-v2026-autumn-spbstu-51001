package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/uncharted-bread/task-6/internal/db"
)

var (
	errQuery = errors.New("query error")
	errRows  = errors.New("rows error")
)

type rowTestDB struct {
	rows        *sqlmock.Rows
	queryErr    error
	names       []string
	errExpected error
	errText     string
}

func testTable() []rowTestDB {
	return []rowTestDB{
		{
			rows:  mockDBRows([]string{"Ivan", "Gena228"}),
			names: []string{"Ivan", "Gena228"},
		},
		{
			queryErr:    errQuery,
			errExpected: errQuery,
			errText:     "db query",
		},
		{
			rows:    sqlmock.NewRows([]string{"name"}).AddRow(nil),
			errText: "rows scanning",
		},
		{
			rows:        mockDBRows([]string{"Ivan"}).RowError(0, errRows),
			errExpected: errRows,
			errText:     "rows error",
		},
	}
}

func TestGetNames(t *testing.T) {
	runTests(t, "SELECT name FROM users", db.DBService.GetNames)
}

func TestGetUniqueNames(t *testing.T) {
	runTests(t, "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames)
}

func runTests(t *testing.T, query string, get func(db.DBService) ([]string, error)) {
	t.Helper()

	mockDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer mockDB.Close()

	dbService := db.New(mockDB)

	for i, row := range testTable() {
		expected := mock.ExpectQuery(query)
		if row.queryErr != nil {
			expected.WillReturnError(row.queryErr)
		} else {
			expected.WillReturnRows(row.rows)
		}

		names, err := get(dbService)

		if row.errText != "" {
			require.ErrorContains(t, err, row.errText, "row: %d", i)
			require.Nil(t, names, "row: %d", i)

			if row.errExpected != nil {
				require.ErrorIs(t, err, row.errExpected, "row: %d", i)
			}

			continue
		}

		require.NoError(t, err, "row: %d", i)
		require.Equal(t, row.names, names, "row: %d", i)
	}
}

func mockDBRows(names []string) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{"name"})
	for _, name := range names {
		rows = rows.AddRow(name)
	}

	return rows
}
