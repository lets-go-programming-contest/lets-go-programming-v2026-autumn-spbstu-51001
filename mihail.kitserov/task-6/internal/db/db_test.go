package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/Kreniker/task-6/internal/db"
)

var (
	errQueryFailure = errors.New("query failed")
	errRowFailure   = errors.New("row failed")
)

func TestNamesQueries(t *testing.T) {
	t.Parallel()

	methods := []struct {
		name  string
		query string
		read  func(db.DBService) ([]string, error)
	}{
		{name: "GetNames", query: "SELECT name FROM users", read: db.DBService.GetNames},
		{name: "GetUniqueNames", query: "SELECT DISTINCT name FROM users", read: db.DBService.GetUniqueNames},
	}

	for _, method := range methods {
		t.Run(method.name, func(t *testing.T) {
			t.Parallel()

			tests := []struct {
				name      string
				expect    func(*sqlmock.ExpectedQuery)
				want      []string
				errorText string
				cause     error
			}{
				{
					name: "names",
					expect: func(query *sqlmock.ExpectedQuery) {
						query.WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow("Anna").AddRow("Boris")).RowsWillBeClosed()
					},
					want: []string{"Anna", "Boris"},
				},
				{
					name: "empty result",
					expect: func(query *sqlmock.ExpectedQuery) {
						query.WillReturnRows(sqlmock.NewRows([]string{"name"})).RowsWillBeClosed()
					},
				},
				{
					name: "query error",
					expect: func(query *sqlmock.ExpectedQuery) {
						query.WillReturnError(errQueryFailure)
					},
					errorText: "db query:",
					cause:     errQueryFailure,
				},
				{
					name: "scan error",
					expect: func(query *sqlmock.ExpectedQuery) {
						query.WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow(nil)).RowsWillBeClosed()
					},
					errorText: "rows scanning:",
				},
				{
					name: "iteration error",
					expect: func(query *sqlmock.ExpectedQuery) {
						rows := sqlmock.NewRows([]string{"name"}).AddRow("Anna").AddRow("Boris").RowError(1, errRowFailure)
						query.WillReturnRows(rows).RowsWillBeClosed()
					},
					errorText: "rows error:",
					cause:     errRowFailure,
				},
			}

			for _, testCase := range tests {
				t.Run(testCase.name, func(t *testing.T) {
					t.Parallel()

					connection, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
					require.NoError(t, err)
					t.Cleanup(func() {
						mock.ExpectClose()
						require.NoError(t, connection.Close())
						require.NoError(t, mock.ExpectationsWereMet())
					})

					testCase.expect(mock.ExpectQuery(method.query).WithoutArgs())
					names, err := method.read(db.New(connection))

					if testCase.errorText != "" {
						require.ErrorContains(t, err, testCase.errorText)
						require.Nil(t, names)

						if testCase.cause != nil {
							require.ErrorIs(t, err, testCase.cause)
						}

						return
					}

					require.NoError(t, err)
					require.Equal(t, testCase.want, names)
				})
			}
		})
	}
}
