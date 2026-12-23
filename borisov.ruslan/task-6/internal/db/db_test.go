package db_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/RBorisov6/task-6/internal/db"
)

var (
	errQuery = errors.New("query failed")
	errRows  = errors.New("reading rows failed")
)

func TestGetNames(t *testing.T) {
	t.Parallel()

	testNameQuery(t, "SELECT name FROM users", db.DBService.GetNames, []string{"Olga", "Ivan", "Olga"})
}

func TestGetUniqueNames(t *testing.T) {
	t.Parallel()

	testNameQuery(t, "SELECT DISTINCT name FROM users", db.DBService.GetUniqueNames, []string{"Olga", "Ivan"})
}

func testNameQuery(t *testing.T, statement string, readNames func(db.DBService) ([]string, error), wantNames []string) {
	t.Helper()

	columns := []string{"name"}
	rows := sqlmock.NewRows(columns)

	for _, name := range wantNames {
		rows.AddRow(name)
	}

	tests := []struct {
		name          string
		rows          *sqlmock.Rows
		queryErr      error
		want          []string
		wantErr       error
		wantErrPrefix string
	}{
		{
			name: "names in row order",
			rows: rows,
			want: wantNames,
		},
		{
			name: "no rows",
			rows: sqlmock.NewRows(columns),
		},
		{
			name:     "query error",
			queryErr: errQuery,
			wantErr:  errQuery,
		},
		{
			name:          "scan error",
			rows:          sqlmock.NewRows(columns).AddRow("Olga").AddRow(nil),
			wantErrPrefix: "rows scanning: ",
		},
		{
			name:    "row iteration error",
			rows:    sqlmock.NewRows(columns).AddRow("Olga").AddRow("Ivan").RowError(1, errRows),
			wantErr: errRows,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			if err != nil {
				t.Fatalf("open mock database: %v", err)
			}

			query := mock.ExpectQuery(statement)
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

			names, err := readNames(db.New(conn))
			if test.wantErrPrefix != "" {
				if err == nil || !strings.HasPrefix(err.Error(), test.wantErrPrefix) {
					t.Fatalf("error = %v, want prefix %q", err, test.wantErrPrefix)
				}
			} else if !errors.Is(err, test.wantErr) {
				t.Fatalf("error = %v, want %v", err, test.wantErr)
			}

			if !reflect.DeepEqual(names, test.want) {
				t.Errorf("names = %#v, want %#v", names, test.want)
			}
		})
	}
}
