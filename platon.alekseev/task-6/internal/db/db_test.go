package db_test

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/swagainator/task-6/internal/db"
)

var (
	errQuery     = errors.New("query failed")
	errIteration = errors.New("iteration failed")
)

func TestNew(t *testing.T) {
	t.Parallel()

	conn := &sql.DB{}
	require.Same(t, conn, db.New(conn).DB)
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	checkNames(t, db.DBService.GetNames, "SELECT name FROM users", []string{"Anna", "Boris", "Anna"})
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	checkNames(t, db.DBService.GetUniqueNames, "SELECT DISTINCT name FROM users", []string{"Anna", "Boris"})
}

func checkNames(t *testing.T, get func(db.DBService) ([]string, error), query string, names []string) {
	t.Helper()

	const firstRow = 0

	resultRows := func() *sqlmock.Rows {
		return sqlmock.NewRows([]string{"name"})
	}

	tests := []struct {
		name       string
		rows       *sqlmock.Rows
		queryErr   error
		want       []string
		wantErr    error
		errContext string
	}{
		{name: "returns names in row order", rows: resultRows(), want: names},
		{name: "empty result", rows: resultRows()},
		{name: "query failure", queryErr: errQuery, wantErr: errQuery, errContext: "db query"},
		{name: "NULL name fails scan", rows: resultRows().AddRow(nil), errContext: "rows scanning"},
		{
			name:       "iteration failure",
			rows:       resultRows().AddRow("Anna").RowError(firstRow, errIteration),
			wantErr:    errIteration,
			errContext: "rows error",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			require.NoError(t, err)

			t.Cleanup(func() {
				mock.ExpectClose()
				require.NoError(t, conn.Close())
			})

			expected := mock.ExpectQuery(query)

			if tc.queryErr != nil {
				expected.WillReturnError(tc.queryErr)
			} else {
				for _, name := range tc.want {
					tc.rows.AddRow(name)
				}

				expected.WillReturnRows(tc.rows)
			}

			got, err := get(db.New(conn))
			if tc.errContext == "" {
				require.NoError(t, err)
				require.Equal(t, tc.want, got)
			} else {
				require.Nil(t, got)
				require.ErrorContains(t, err, tc.errContext)

				if tc.wantErr != nil {
					require.ErrorIs(t, err, tc.wantErr)
				}
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
