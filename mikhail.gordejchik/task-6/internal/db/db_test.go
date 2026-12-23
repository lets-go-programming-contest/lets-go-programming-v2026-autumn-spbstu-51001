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
	name        string
	rows        *sqlmock.Rows
	queryErr    error
	names       []string
	errExpected error
	errText     string
}

func testTable() []rowTestDB {
	return []rowTestDB{
		{
			name:  "names",
			rows:  mockDBRows([]string{"Ivan", "Gena228"}),
			names: []string{"Ivan", "Gena228"},
		},
		{
			name:  "no rows",
			rows:  mockDBRows(nil),
			names: nil,
		},
		{
			name:        "query error",
			queryErr:    errQuery,
			errExpected: errQuery,
			errText:     "db query",
		},
		{
			name:    "scan error",
			rows:    sqlmock.NewRows([]string{"name"}).AddRow(nil),
			errText: "rows scanning",
		},
		{
			name:        "rows error",
			rows:        mockDBRows([]string{"Ivan"}).RowError(0, errRows),
			errExpected: errRows,
			errText:     "rows error",
		},
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	runTests(t, "SELECT name FROM users", db.DBService.GetNames)
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	runTests(t, "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames)
}

func runTests(t *testing.T, query string, get func(db.DBService) ([]string, error)) {
	t.Helper()

	for _, row := range testTable() {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New()
			require.NoError(t, err)

			defer mockDB.Close()

			expected := mock.ExpectQuery(query)
			if row.queryErr != nil {
				expected.WillReturnError(row.queryErr)
			} else {
				expected.WillReturnRows(row.rows)
			}

			names, err := get(db.New(mockDB))

			require.NoError(t, mock.ExpectationsWereMet())

			if row.errText != "" {
				require.ErrorContains(t, err, row.errText)
				require.Nil(t, names)

				if row.errExpected != nil {
					require.ErrorIs(t, err, row.errExpected)
				}

				return
			}

			require.NoError(t, err)
			require.Equal(t, row.names, names)
		})
	}
}

func mockDBRows(names []string) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{"name"})
	for _, name := range names {
		rows = rows.AddRow(name)
	}

	return rows
}
