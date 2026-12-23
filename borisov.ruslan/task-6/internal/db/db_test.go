package db_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/RBorisov6/task-6/internal/db"
)

var errQuery = errors.New("query failed")

func TestGetNames(t *testing.T) {
	t.Parallel()

	columns := []string{"name"}
	tests := []struct {
		name     string
		rows     *sqlmock.Rows
		queryErr error
		want     []string
	}{
		{
			name: "names in row order with duplicates",
			rows: sqlmock.NewRows(columns).AddRow("Olga").AddRow("Ivan").AddRow("Olga"),
			want: []string{"Olga", "Ivan", "Olga"},
		},
		{
			name: "no rows",
			rows: sqlmock.NewRows(columns),
		},
		{
			name:     "query error",
			queryErr: errQuery,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			if err != nil {
				t.Fatalf("open mock database: %v", err)
			}

			query := mock.ExpectQuery("SELECT name FROM users")
			if test.queryErr != nil {
				query.WillReturnError(test.queryErr)
			} else {
				query.WillReturnRows(test.rows).RowsWillBeClosed()
			}

			mock.ExpectClose()
			t.Cleanup(func() {
				if err := conn.Close(); err != nil {
					t.Errorf("close mock database: %v", err)
				}

				if err := mock.ExpectationsWereMet(); err != nil {
					t.Errorf("unmet database expectations: %v", err)
				}
			})

			names, err := db.New(conn).GetNames()
			if !errors.Is(err, test.queryErr) {
				t.Fatalf("GetNames error = %v, want %v", err, test.queryErr)
			}

			if !reflect.DeepEqual(names, test.want) {
				t.Errorf("GetNames names = %#v, want %#v", names, test.want)
			}
		})
	}
}
