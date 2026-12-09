package db_test

import (
	"database/sql"
	"io"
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

	queryErr := sql.ErrConnDone
	rowErr := io.ErrUnexpectedEOF

	cases := []struct {
		name     string
		rows     *sqlmock.Rows
		queryErr error
		want     []string
		wantErr  error
		wantText string
	}{
		{
			name: "success",
			rows: sqlmock.NewRows([]string{"name"}).AddRow("Ada").AddRow("Linus"),
			want: []string{"Ada", "Linus"},
		},
		{name: "empty", rows: sqlmock.NewRows([]string{"name"})},
		{name: "query error", queryErr: queryErr, wantErr: queryErr, wantText: "db query"},
		{
			name:     "scan error",
			rows:     sqlmock.NewRows([]string{"name"}).AddRow(nil),
			wantText: "rows scanning",
		},
		{
			name:     "row error",
			rows:     sqlmock.NewRows([]string{"name"}).AddRow("Ada").AddRow("Linus").RowError(1, rowErr),
			wantErr:  rowErr,
			wantText: "rows error",
		},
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

			query := mock.ExpectQuery(statement)
			if tc.queryErr != nil {
				query.WillReturnError(tc.queryErr)
			} else {
				query.WillReturnRows(tc.rows).RowsWillBeClosed()
			}

			mock.ExpectClose()

			names, err := call(db.New(conn))
			require.Equal(t, tc.want, names)

			if tc.wantText == "" {
				require.NoError(t, err)

				return
			}

			require.ErrorContains(t, err, tc.wantText)

			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
			}
		})
	}
}
