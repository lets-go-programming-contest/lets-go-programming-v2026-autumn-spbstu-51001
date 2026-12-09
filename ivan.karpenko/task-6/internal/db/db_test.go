package db_test

import (
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/restorte/task-6/internal/db"
)

func TestNamesQueries(t *testing.T) {
	t.Parallel()

	queries := []struct {
		name string
		sql  string
		call func(db.DBService) ([]string, error)
	}{
		{name: "all", sql: "SELECT name FROM users", call: db.DBService.GetNames},
		{name: "unique", sql: "SELECT DISTINCT name FROM users", call: db.DBService.GetUniqueNames},
	}

	for _, query := range queries {
		t.Run(query.name, func(t *testing.T) {
			t.Parallel()

			testNamesQuery(t, query.sql, query.call)
		})
	}
}

func testNamesQuery(t *testing.T, statement string, call func(db.DBService) ([]string, error)) {
	t.Helper()

	cases := []struct {
		name string
		rows *sqlmock.Rows
		want []string
	}{
		{
			name: "success",
			rows: sqlmock.NewRows([]string{"name"}).AddRow("Ada").AddRow("Linus"),
			want: []string{"Ada", "Linus"},
		},
		{name: "empty", rows: sqlmock.NewRows([]string{"name"})},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			require.NoError(t, err)

			t.Cleanup(func() {
				require.NoError(t, conn.Close())
				require.NoError(t, mock.ExpectationsWereMet())
			})

			mock.ExpectQuery(statement).WillReturnRows(tc.rows).RowsWillBeClosed()
			mock.ExpectClose()

			names, err := call(db.New(conn))
			require.NoError(t, err)
			require.Equal(t, tc.want, names)
		})
	}
}
