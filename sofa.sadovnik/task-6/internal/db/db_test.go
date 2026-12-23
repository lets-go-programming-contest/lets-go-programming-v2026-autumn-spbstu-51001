package db_test

import (
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sonnesso/task-6/internal/db"
)

var (
	errConnection = errors.New("connection lost")
	errBrokenRow  = errors.New("broken row")
)

type queryCase struct {
	name      string
	prepare   func(expect *sqlmock.ExpectedQuery)
	want      []string
	wantErr   error
	errSubstr string
}

func runQueryCases(
	t *testing.T,
	query string,
	call func(service db.DBService) ([]string, error),
	cases []queryCase,
) {
	t.Helper()

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			conn, mock, err := sqlmock.New()
			require.NoError(t, err)

			defer conn.Close()

			testCase.prepare(mock.ExpectQuery(regexp.QuoteMeta(query)))

			result, err := call(db.New(conn))

			if testCase.errSubstr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), testCase.errSubstr)

				if testCase.wantErr != nil {
					require.ErrorIs(t, err, testCase.wantErr)
				}

				assert.Nil(t, result)
			} else {
				require.NoError(t, err)
				assert.Equal(t, testCase.want, result)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func commonCases(rows []string) []queryCase {
	return []queryCase{
		{
			name: "success",
			prepare: func(expect *sqlmock.ExpectedQuery) {
				result := sqlmock.NewRows([]string{"name"})
				for _, row := range rows {
					result.AddRow(row)
				}

				expect.WillReturnRows(result)
			},
			want: rows,
		},
		{
			name: "no rows",
			prepare: func(expect *sqlmock.ExpectedQuery) {
				expect.WillReturnRows(sqlmock.NewRows([]string{"name"}))
			},
			want: nil,
		},
		{
			name: "query error",
			prepare: func(expect *sqlmock.ExpectedQuery) {
				expect.WillReturnError(errConnection)
			},
			wantErr:   errConnection,
			errSubstr: "db query",
		},
		{
			name: "scan error",
			prepare: func(expect *sqlmock.ExpectedQuery) {
				expect.WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow(nil))
			},
			errSubstr: "rows scanning",
		},
		{
			name: "rows error",
			prepare: func(expect *sqlmock.ExpectedQuery) {
				expect.WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow("Alice").RowError(0, errBrokenRow))
			},
			wantErr:   errBrokenRow,
			errSubstr: "rows error",
		},
	}
}

func TestNewStoresDatabase(t *testing.T) {
	t.Parallel()

	conn, _, err := sqlmock.New()
	require.NoError(t, err)

	defer conn.Close()

	assert.Same(t, conn, db.New(conn).DB)
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	runQueryCases(t, "SELECT name FROM users", db.DBService.GetNames,
		commonCases([]string{"Alice", "Bob", "Alice"}))
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	runQueryCases(t, "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames,
		commonCases([]string{"Alice", "Bob"}))
}
