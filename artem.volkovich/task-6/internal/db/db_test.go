package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/electricbayan/task-6/internal/db"
	"github.com/stretchr/testify/require"
)

var errTest = errors.New("test error")

func TestDBService(t *testing.T) {
	t.Parallel()

	t.Run("testGetNames", func(t *testing.T) {
		t.Parallel()
		checkNames(t, "SELECT name FROM users", db.DBService.GetNames)
	})
	t.Run("testGetUniqueNames", func(t *testing.T) {
		t.Parallel()
		checkNames(t, "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames)
	})
}

func checkNames(t *testing.T, query string, testFunc func(db.DBService) ([]string, error)) {
	t.Helper()

	tests := []struct {
		name string
		rows *sqlmock.Rows
		want []string
		queryErr error
		wantErr  string
	}{
		{
			name: "default data",
			rows: sqlmock.NewRows([]string{"name"}).AddRow("Ivan").AddRow("Egor"),
			want: []string{"Ivan", "Egor"},
		},
		{
			name: "empty db",
			rows: sqlmock.NewRows([]string{"name"}),
		},
		{
			name:    "nil in raw data",
			rows:    sqlmock.NewRows([]string{"name"}).AddRow(nil),
			wantErr: "rows scanning",
		},
		{
			name:     "query error",
			queryErr: errTest,
			wantErr:  "db query",
		},
		{
			name:    "row error",
			rows:    sqlmock.NewRows([]string{"name"}).AddRow("Ivan").AddRow("Egor").RowError(1, errTest),
			wantErr: "rows error",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			
			t.Parallel()
			conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			
			require.NoError(t, err)

			t.Cleanup(func() {
				mock.ExpectClose()
				require.NoError(t, conn.Close())
				require.NoError(t, mock.ExpectationsWereMet())
			})

			expectedQuery := mock.ExpectQuery(query)

			if test.queryErr == nil {
				expectedQuery.WillReturnRows(test.rows)
			} else {
				expectedQuery.WillReturnError(test.queryErr)
			}

			got, err := testFunc(db.New(conn))

			if test.wantErr != "" {
				require.ErrorContains(t, err, test.wantErr)
				
				if test.queryErr != nil {
					require.ErrorIs(t, err, test.queryErr)
				}
				
				require.Nil(t, got)
				
				return
			}

			require.NoError(t, err)
			require.Equal(t, test.want, got)
		})
	}
}
