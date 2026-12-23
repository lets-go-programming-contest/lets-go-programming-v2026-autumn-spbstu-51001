package db_test

import (
	"errors"
	"testing"

	"github.com/CWSHBR/task-6/internal/db"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

const (
	queryNames       = "SELECT name FROM users"
	queryUniqueNames = "SELECT DISTINCT name FROM users"
)

var (
	errQuery = errors.New("query failed")
	errRows  = errors.New("rows failed")
)

type testCase struct {
	name        string
	rows        *sqlmock.Rows
	queryErr    error
	expected    []string
	errExpected error
	errContains string
}

func testCases() []testCase {
	return []testCase{
		{
			name:        "several rows",
			rows:        mockDBRows("Ivan", "Anna", "Ivan"),
			queryErr:    nil,
			expected:    []string{"Ivan", "Anna", "Ivan"},
			errExpected: nil,
			errContains: "",
		},
		{
			name:        "single row",
			rows:        mockDBRows("Bulat"),
			queryErr:    nil,
			expected:    []string{"Bulat"},
			errExpected: nil,
			errContains: "",
		},
		{
			name:        "no rows",
			rows:        mockDBRows(),
			queryErr:    nil,
			expected:    nil,
			errExpected: nil,
			errContains: "",
		},
		{
			name:        "query error",
			rows:        nil,
			queryErr:    errQuery,
			expected:    nil,
			errExpected: errQuery,
			errContains: "db query",
		},
		{
			name:        "scan error",
			rows:        sqlmock.NewRows([]string{"name"}).AddRow(nil),
			queryErr:    nil,
			expected:    nil,
			errExpected: nil,
			errContains: "rows scanning",
		},
		{
			name:        "rows error",
			rows:        mockDBRows("Ivan", "Anna").RowError(1, errRows),
			queryErr:    nil,
			expected:    nil,
			errExpected: errRows,
			errContains: "rows error",
		},
	}
}

func TestNew(t *testing.T) {
	t.Parallel()

	mockDB, _, err := sqlmock.New()
	require.NoError(t, err)

	t.Cleanup(func() { _ = mockDB.Close() })

	service := db.New(mockDB)

	require.Equal(t, mockDB, service.DB)
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	runCases(t, queryNames, func(service db.DBService) ([]string, error) {
		return service.GetNames()
	})
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	runCases(t, queryUniqueNames, func(service db.DBService) ([]string, error) {
		return service.GetUniqueNames()
	})
}

func runCases(t *testing.T, query string, call func(db.DBService) ([]string, error)) {
	t.Helper()

	for _, row := range testCases() {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			require.NoError(t, err)

			t.Cleanup(func() { _ = mockDB.Close() })

			expectation := mock.ExpectQuery(query)
			if row.queryErr != nil {
				expectation.WillReturnError(row.queryErr)
			} else {
				expectation.WillReturnRows(row.rows)
			}

			actual, err := call(db.New(mockDB))

			if row.errContains != "" {
				require.Error(t, err)
				require.ErrorContains(t, err, row.errContains)

				if row.errExpected != nil {
					require.ErrorIs(t, err, row.errExpected)
				}

				require.Nil(t, actual)
			} else {
				require.NoError(t, err)
				require.Equal(t, row.expected, actual)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func mockDBRows(names ...string) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{"name"})

	for _, name := range names {
		rows.AddRow(name)
	}

	return rows
}
