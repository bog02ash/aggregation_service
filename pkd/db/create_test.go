package db

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

func TestCreate(t *testing.T) {
	mockDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("ошибка создания mock: %v", err)
	}
	defer mockDB.Close()

	oldDB := DB
	DB = mockDB
	defer func() { DB = oldDB }()

	t.Run("Успешное создание с end_date", func(t *testing.T) {
		// Подготовка данных
		endYear := "2024"
		endMonth := "12"
		subsc := &Subscription{
			ServiceName: "Netflix",
			Price:       999,
			UserID:      "123e4567-e89b-12d3-a456-426614174000",
			StartYear:   "2024",
			StartMonth:  "03",
			EndYear:     &endYear,
			EndMonth:    &endMonth,
		}
		expectedID := "553e4567-e89b-12d3-a456-426614174555"

		// Настраиваем ожидание запроса
		mock.ExpectQuery(regexp.QuoteMeta(`
            INSERT INTO subscription (service_name, price, user_id, start_year, start_month, end_year, end_month) 
            VALUES ($1, $2, $3, $4, $5, $6, $7)
            RETURNING id
        `)).
			WithArgs(subsc.ServiceName, subsc.Price, subsc.UserID, subsc.StartYear, subsc.StartMonth, endYear, endMonth).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(expectedID))

		id, err := Create(subsc)
		assert.NoError(t, err)
		assert.Equal(t, expectedID, id)
		// Проверяем, что все ожидания мока выполнены
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("Успешное создание без end_date", func(t *testing.T) {
		subsc := &Subscription{
			ServiceName: "Кинопоиск",
			Price:       399,
			UserID:      "123e4567-e89b-12d3-a456-426614174000",
			StartYear:   "2024",
			StartMonth:  "03",
			EndYear:     nil,
			EndMonth:    nil,
		}
		expectedID := "553e4567-e89b-12d3-a456-426614174555"
		mock.ExpectQuery(regexp.QuoteMeta(`
            INSERT INTO subscription (service_name, price, user_id, start_year, start_month, end_year, end_month) 
            VALUES ($1, $2, $3, $4, $5, $6, $7)
            RETURNING id
        `)).
			WithArgs(subsc.ServiceName, subsc.Price, subsc.UserID, subsc.StartYear, subsc.StartMonth, nil, nil).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(expectedID))

		id, err := Create(subsc)
		assert.NoError(t, err)
		assert.Equal(t, expectedID, id)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("Ошибка при NULL в обязательном поле", func(t *testing.T) {
		subsc := &Subscription{
			ServiceName: "",
			Price:       999,
			UserID:      "123e4567-e89b-12d3-a456-426614174000",
			StartYear:   "2023",
			StartMonth:  "10",
			EndYear:     nil,
			EndMonth:    nil,
		}

		mock.ExpectQuery(regexp.QuoteMeta(`
            INSERT INTO subscription (service_name, price, user_id, start_year, start_month, end_year, end_month) 
            VALUES ($1, $2, $3, $4, $5, $6, $7)
            RETURNING id
        `)).
			WithArgs(subsc.ServiceName, subsc.Price, subsc.UserID, subsc.StartYear, subsc.StartMonth, nil, nil).
			WillReturnError(fmt.Errorf("pq: null value in column service_name violates not-null constraint"))

		id, err := Create(subsc)
		assert.Error(t, err)
		assert.Empty(t, id)
		assert.Contains(t, err.Error(), "ошибка создание записи")
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("Ошибка при некоретнои user_id", func(t *testing.T) {
		subsc := &Subscription{
			ServiceName: "Netflix",
			Price:       999,
			UserID:      "несуществующий-uuid",
			StartYear:   "2023",
			StartMonth:  "10",
			EndYear:     nil,
			EndMonth:    nil,
		}

		mock.ExpectQuery(regexp.QuoteMeta(`
            INSERT INTO subscription (service_name, price, user_id, start_year, start_month, end_year, end_month) 
            VALUES ($1, $2, $3, $4, $5, $6, $7)
            RETURNING id
        `)).
			WithArgs(subsc.ServiceName, subsc.Price, subsc.UserID, subsc.StartYear, subsc.StartMonth, nil, nil).
			WillReturnError(fmt.Errorf("pq: insert or update on table violates foreign key constraint"))

		id, err := Create(subsc)

		assert.Error(t, err)
		assert.Empty(t, id)
		assert.Contains(t, err.Error(), "ошибка создание записи")
		assert.NoError(t, mock.ExpectationsWereMet())
	})

}
