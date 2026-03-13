package db

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

func TestDelete(t *testing.T) {
	mockDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("ошибка создания mock: %v", err)
	}
	defer mockDB.Close()

	oldDB := DB
	DB = mockDB
	defer func() { DB = oldDB }()

	testID := "123e4567-e89b-12d3-a456-426614174000"

	t.Run("Успешное удаление", func(t *testing.T) {

		mock.ExpectExec(regexp.QuoteMeta(`
		    DELETE FROM subscription 
            WHERE id = $1
		`)).
			WithArgs(testID).
			WillReturnResult(sqlmock.NewResult(0, 1))

		err := Delete(testID)
		assert.NoError(t, err)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("Не верный ID (rowsAffected = 0)", func(t *testing.T) {

		mock.ExpectExec(regexp.QuoteMeta(`
		    DELETE FROM subscription 
            WHERE id = $1
		`)).
			WithArgs(testID).
			WillReturnResult(sqlmock.NewResult(0, 0))

		err := Delete(testID)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "подписка с ID "+testID+" не найдена")
		assert.NoError(t, mock.ExpectationsWereMet())
	})
	t.Run("Ошибка при удаление", func(t *testing.T) {
		mock.ExpectExec(regexp.QuoteMeta(`
            DELETE FROM subscription 
            WHERE id = $1
        `)).
			WithArgs(testID).
			WillReturnError(fmt.Errorf("connection refused"))

		err := Delete(testID)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "ошибка удаления записи")
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}
