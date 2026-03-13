package db

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

func TestUpdate(t *testing.T) {
	mockDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("ошибка создания mock: %v", err)
	}
	defer mockDB.Close()

	oldDB := DB
	DB = mockDB
	defer func() { DB = oldDB }()

	testID := "123e4567-e89b-12d3-a456-426614174000"
	newPrice := 1299

	t.Run("Успешное обновление цены", func(t *testing.T) {

		mock.ExpectExec(regexp.QuoteMeta(`
            UPDATE subscriptions 
            SET price = $1
            WHERE id = $2
        `)).
			WithArgs(newPrice, testID).
			WillReturnResult(sqlmock.NewResult(0, 1)) // lastInsertId, rowsAffected=1

		err := UpdatePrice(newPrice, testID)
		assert.NoError(t, err)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
	t.Run("Подписка не найдена (rowsAffected = 0)", func(t *testing.T) {
		mock.ExpectExec(regexp.QuoteMeta(`
            UPDATE subscriptions 
            SET price = $1
            WHERE id = $2
        `)).
			WithArgs(newPrice, testID).
			WillReturnResult(sqlmock.NewResult(0, 0)) // rowsAffected = 0

		err := UpdatePrice(newPrice, testID)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "не найдена")
		assert.Contains(t, err.Error(), testID)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
	t.Run("Ошибка при выполнении запроса", func(t *testing.T) {
		mock.ExpectExec(regexp.QuoteMeta(`
            UPDATE subscriptions 
            SET price = $1
            WHERE id = $2
        `)).
			WithArgs(newPrice, testID).
			WillReturnError(fmt.Errorf("connection refused"))

		err := UpdatePrice(newPrice, testID)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "ошибка обновления price")
		assert.NoError(t, mock.ExpectationsWereMet())
	})

}
