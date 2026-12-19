package db_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/SmirnovaMarya/task-6/internal/db"
)

func TestGetNames(t *testing.T) {
	testNameLookup(t, "SELECT name FROM users", func(service db.DBService) ([]string, error) {
		return service.GetNames()
	})
}

func TestGetUniqueNames(t *testing.T) {
	testNameLookup(t, "SELECT DISTINCT name FROM users", func(service db.DBService) ([]string, error) {
		return service.GetUniqueNames()
	})
}

func testNameLookup(t *testing.T, query string, lookup func(db.DBService) ([]string, error)) {
	t.Helper()

	queryErr := errors.New("query failed")
	rowErr := errors.New("row iteration failed")
	testCases := []struct {
		name        string
		rows        *sqlmock.Rows
		queryErr    error
		wantNames   []string
		wantErr     error
		wantErrText string
	}{
		{
			name:      "returns names",
			rows:      sqlmock.NewRows([]string{"name"}).AddRow("Ada").AddRow("Grace"),
			wantNames: []string{"Ada", "Grace"},
		},
		{
			name: "returns no names",
			rows: sqlmock.NewRows([]string{"name"}),
		},
		{
			name:     "query error",
			queryErr: queryErr,
			wantErr:  queryErr,
		},
		{
			name:        "scan error",
			rows:        sqlmock.NewRows([]string{"name"}).AddRow(nil),
			wantErrText: "rows scanning",
		},
		{
			name: "row iteration error",
			rows: sqlmock.NewRows([]string{"name"}).AddRow("Ada").RowError(0, rowErr),
			wantErr: rowErr,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			sqlDB, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			if err != nil {
				t.Fatalf("create SQL mock: %v", err)
			}
			t.Cleanup(func() {
				if err := sqlDB.Close(); err != nil {
					t.Errorf("close SQL mock: %v", err)
				}
				if err := mock.ExpectationsWereMet(); err != nil {
					t.Errorf("unmet SQL expectations: %v", err)
				}
			})

			expectation := mock.ExpectQuery(query)
			if tc.queryErr != nil {
				expectation.WillReturnError(tc.queryErr)
			} else {
				expectation.WillReturnRows(tc.rows)
			}
			mock.ExpectClose()

			gotNames, gotErr := lookup(db.New(sqlDB))
			if tc.wantErr != nil {
				if !errors.Is(gotErr, tc.wantErr) {
					t.Fatalf("expected error %v, got %v", tc.wantErr, gotErr)
				}
			} else if tc.wantErrText == "" {
				if gotErr != nil {
					t.Fatalf("unexpected error: %v", gotErr)
				}
			} else if gotErr == nil {
				t.Fatal("expected an error, got nil")
			}
			if tc.wantErrText != "" && (gotErr == nil || !strings.Contains(gotErr.Error(), tc.wantErrText)) {
				t.Fatalf("expected error containing %q, got %v", tc.wantErrText, gotErr)
			}
			if !reflect.DeepEqual(gotNames, tc.wantNames) {
				t.Errorf("expected names %#v, got %#v", tc.wantNames, gotNames)
			}
		})
	}
}
