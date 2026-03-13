package db

import (
	"database/sql"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

func TestRead(t *testing.T) {
	mockDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("ошибка создания mock: %v", err)
	}
	defer mockDB.Close()

	oldDB := DB
	DB = mockDB
	defer func() { DB = oldDB }()

	testID := "123e4567-e89b-12d3-a456-426614174000"

	t.Run("Успешное получение записи с end_date", func(t *testing.T) {
		endYear := "2024"
		endMonth := "12"

		expectedSub := &Subscription{
			ID:          testID,
			ServiceName: "Netflix",
			Price:       999,
			UserID:      "123e4567-e89b-12d3-a456-426614174000",
			StartYear:   "2024",
			StartMonth:  "03",
			EndYear:     &endYear,
			EndMonth:    &endMonth,
		}
		mock.ExpectQuery(regexp.QuoteMeta(`
            SELECT id, service_name, price, user_id, start_year, start_month, end_year, end_month
            FROM subscription
            WHERE id = $1
        `)).
			WithArgs(testID).
			WillReturnRows(sqlmock.NewRows([]string{
				"id", "service_name", "price", "user_id", "start_year", "start_month", "end_year", "end_month",
			}).AddRow(
				expectedSub.ID,
				expectedSub.ServiceName,
				expectedSub.Price,
				expectedSub.UserID,
				expectedSub.StartYear,
				expectedSub.StartMonth,
				expectedSub.EndYear,
				expectedSub.EndMonth,
			))

		subsc, err := Read(testID)
		assert.NoError(t, err)
		assert.NotNil(t, subsc)
		assert.Equal(t, expectedSub.ID, subsc.ID)
		assert.Equal(t, expectedSub.ServiceName, subsc.ServiceName)
		assert.Equal(t, expectedSub.Price, subsc.Price)
		assert.Equal(t, expectedSub.UserID, subsc.UserID)
		assert.Equal(t, expectedSub.StartYear, subsc.StartYear)
		assert.Equal(t, expectedSub.StartMonth, subsc.StartMonth)
		assert.Equal(t, *expectedSub.EndYear, *subsc.EndYear)
		assert.Equal(t, *expectedSub.EndMonth, *subsc.EndMonth)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("Успешное получение записи без end_date", func(t *testing.T) {
		expectedSub := &Subscription{
			ID:          testID,
			ServiceName: "Кинопоиск",
			Price:       399,
			UserID:      "123e4567-e89b-12d3-a456-426614174000",
			StartYear:   "2025",
			StartMonth:  "03",
			EndYear:     nil,
			EndMonth:    nil,
		}

		mock.ExpectQuery(regexp.QuoteMeta(`
            SELECT id, service_name, price, user_id, start_year, start_month, end_year, end_month
            FROM subscription
            WHERE id = $1
        `)).
			WithArgs(testID).
			WillReturnRows(sqlmock.NewRows([]string{
				"id", "service_name", "price", "user_id", "start_year", "start_month", "end_year", "end_month",
			}).AddRow(
				expectedSub.ID,
				expectedSub.ServiceName,
				expectedSub.Price,
				expectedSub.UserID,
				expectedSub.StartYear,
				expectedSub.StartMonth,
				nil,
				nil,
			))

		subsc, err := Read(testID)
		assert.NoError(t, err)
		assert.NotNil(t, subsc)
		assert.Equal(t, expectedSub.ID, subsc.ID)
		assert.Equal(t, expectedSub.ServiceName, subsc.ServiceName)
		assert.Equal(t, expectedSub.Price, subsc.Price)
		assert.Equal(t, expectedSub.UserID, subsc.UserID)
		assert.Equal(t, expectedSub.StartYear, subsc.StartYear)
		assert.Equal(t, expectedSub.StartMonth, subsc.StartMonth)
		assert.Nil(t, subsc.EndYear)
		assert.Nil(t, subsc.EndMonth)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("Запись не найдена (sql.ErrNoRows)", func(t *testing.T) {

		mock.ExpectQuery(regexp.QuoteMeta(`
            SELECT id, service_name, price, user_id, start_year, start_month, end_year, end_month
            FROM subscription
            WHERE id = $1
        `)).
			WithArgs(testID).
			WillReturnError(sql.ErrNoRows)

		sub, err := Read(testID)

		assert.Error(t, err)
		assert.Nil(t, sub)
		assert.Contains(t, err.Error(), "подписка с ID")
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}
