package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/pollinnshh/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

var (
	errQuery = errors.New("query failed")
	errRow   = errors.New("row failed")
)

type namesCase struct {
	name      string
	rows      *sqlmock.Rows
	queryErr  error
	wantNames []string
	wantIs    error
	wantText  string
}

func namesCases() []namesCase {
	return []namesCase{
		{
			name:      "success",
			rows:      sqlmock.NewRows([]string{"name"}).AddRow("Ivan").AddRow("Gena"),
			queryErr:  nil,
			wantNames: []string{"Ivan", "Gena"},
			wantIs:    nil,
			wantText:  "",
		},
		{
			name:      "no rows",
			rows:      sqlmock.NewRows([]string{"name"}),
			queryErr:  nil,
			wantNames: nil,
			wantIs:    nil,
			wantText:  "",
		},
		{
			name:      "query error",
			rows:      nil,
			queryErr:  errQuery,
			wantNames: nil,
			wantIs:    errQuery,
			wantText:  "db query",
		},
		{
			name:      "scan error",
			rows:      sqlmock.NewRows([]string{"name"}).AddRow(nil),
			queryErr:  nil,
			wantNames: nil,
			wantIs:    nil,
			wantText:  "rows scanning",
		},
		{
			name:      "rows error",
			rows:      sqlmock.NewRows([]string{"name"}).AddRow("Ivan").AddRow("Gena").RowError(1, errRow),
			queryErr:  nil,
			wantNames: nil,
			wantIs:    errRow,
			wantText:  "rows error",
		},
	}
}

func runNamesTests(t *testing.T, query string, call func(db.DBService) ([]string, error)) {
	t.Helper()

	for _, testCase := range namesCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockDB, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			require.NoError(t, err)

			t.Cleanup(func() { _ = mockDB.Close() })

			expectation := mock.ExpectQuery(query)
			if testCase.queryErr != nil {
				expectation.WillReturnError(testCase.queryErr)
			} else {
				expectation.WillReturnRows(testCase.rows)
			}

			names, err := call(db.New(mockDB))

			if testCase.wantText != "" {
				require.ErrorContains(t, err, testCase.wantText)
				require.Nil(t, names)

				if testCase.wantIs != nil {
					require.ErrorIs(t, err, testCase.wantIs)
				}
			} else {
				require.NoError(t, err)
				require.Equal(t, testCase.wantNames, names)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestDBService_GetNames(t *testing.T) {
	t.Parallel()

	runNamesTests(t, "SELECT name FROM users", func(service db.DBService) ([]string, error) {
		return service.GetNames()
	})
}

func TestDBService_GetUniqueNames(t *testing.T) {
	t.Parallel()

	runNamesTests(t, "SELECT DISTINCT name FROM users", func(service db.DBService) ([]string, error) {
		return service.GetUniqueNames()
	})
}
