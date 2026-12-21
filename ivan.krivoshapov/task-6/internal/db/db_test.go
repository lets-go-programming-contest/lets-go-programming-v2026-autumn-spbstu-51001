package db_test

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"

	"github.com/ahahhaha67/lets-go-programming-v2026-autumn-spbstu-51001/ivan.krivoshapov/task-6/internal/db"
)

var (
	errQuery = errors.New("query failed")
	errRow   = errors.New("reading row failed")
)

func TestDBService(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		query    string
		getNames func(db.DBService) ([]string, error)
		names    []string
	}{
		{
			name:     "GetNames",
			query:    "SELECT name FROM users",
			getNames: db.DBService.GetNames,
			names:    []string{"Ivan", "Anna", "Ivan"},
		},
		{
			name:     "GetUniqueNames",
			query:    "SELECT DISTINCT name FROM users",
			getNames: db.DBService.GetUniqueNames,
			names:    []string{"Ivan", "Anna"},
		},
	}

	for _, test := range tests {
		t.Run(test.name+"/rows", func(t *testing.T) {
			t.Parallel()

			service := newService(t, test.query, mockRows(test.names), nil)
			names, err := test.getNames(service)

			require.NoError(t, err)
			require.Equal(t, test.names, names)
		})

		t.Run(test.name+"/empty", func(t *testing.T) {
			t.Parallel()

			service := newService(t, test.query, mockRows(nil), nil)
			names, err := test.getNames(service)

			require.NoError(t, err)
			require.Nil(t, names)
		})

		t.Run(test.name+"/query_error", func(t *testing.T) {
			t.Parallel()

			service := newService(t, test.query, nil, errQuery)
			names, err := test.getNames(service)

			require.ErrorIs(t, err, errQuery)
			require.Nil(t, names)
		})

		t.Run(test.name+"/scan_error", func(t *testing.T) {
			t.Parallel()

			rows := mockRows([]string{"Ivan"}).AddRow(nil)
			service := newService(t, test.query, rows, nil)
			names, err := test.getNames(service)

			require.ErrorContains(t, err, "rows scanning:")
			require.Nil(t, names)
		})

		t.Run(test.name+"/row_error", func(t *testing.T) {
			t.Parallel()

			rows := mockRows(test.names).RowError(1, errRow)
			service := newService(t, test.query, rows, nil)
			names, err := test.getNames(service)

			require.ErrorIs(t, err, errRow)
			require.Nil(t, names)
		})
	}
}

func mockRows(names []string) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{"name"})
	for _, name := range names {
		rows.AddRow(name)
	}

	return rows
}

func newService(t *testing.T, query string, rows *sqlmock.Rows, queryErr error) db.DBService {
	t.Helper()

	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)

	expected := mock.ExpectQuery(query)
	if queryErr != nil {
		expected.WillReturnError(queryErr)
	} else {
		expected.WillReturnRows(rows).RowsWillBeClosed()
	}

	mock.ExpectClose()

	t.Cleanup(func() {
		require.NoError(t, mockDB.Close())
		require.NoError(t, mock.ExpectationsWereMet())
	})

	return db.New(mockDB)
}
