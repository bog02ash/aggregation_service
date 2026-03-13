package db

import (
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

func TestList(t *testing.T) {
	mockDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("ошибка создания mock: %v", err)
	}
	defer mockDB.Close()

	oldDB := DB
	DB = mockDB
	defer func() { DB = oldDB }()

	testUserID := "123e4567-e89b-12d3-a456-426614174000"

	t.Run("Успешное получение списка подписок (несколько записей)", func(t *testing.T) {
		endYear := "2024"
		endMonth := "12"

		expectedSubs := []Subscription{
			{
				ID:          "id-1",
				ServiceName: "Netflix",
				Price:       999,
				UserID:      testUserID,
				StartYear:   "2024",
				StartMonth:  "03",
				EndYear:     &endYear,
				EndMonth:    &endMonth,
			},
			{
				ID:          "id-12",
				ServiceName: "Yandex",
				Price:       299,
				UserID:      testUserID,
				StartYear:   "2024",
				StartMonth:  "02",
				EndYear:     nil,
				EndMonth:    nil,
			},
			{
				ID:          "id-123",
				ServiceName: "Кинопоиск",
				Price:       399,
				UserID:      testUserID,
				StartYear:   "2023",
				StartMonth:  "12",
				EndYear:     nil,
				EndMonth:    nil,
			},
		}

		rows := sqlmock.NewRows([]string{"id", "service_name", "price", "user_id", "start_year", "start_month", "end_year", "end_month"})

		for _, sub := range expectedSubs {
			rows.AddRow(
				sub.ID,
				sub.ServiceName,
				sub.Price,
				sub.UserID,
				sub.StartYear,
				sub.StartMonth,
				sub.EndYear,
				sub.EndMonth,
			)
		}

		mock.ExpectQuery(regexp.QuoteMeta(`
            SELECT id, service_name, price, user_id, start_year, start_month, end_year, end_month
            FROM subscription
            WHERE user_id = $1
            ORDER BY start_year DESC, start_month DESC
        `)).
			WithArgs(testUserID).
			WillReturnRows(rows)

		subscriptions, err := List(testUserID)

		assert.NoError(t, err)
		assert.Len(t, subscriptions, 3)
		// Netflix
		assert.Equal(t, "id-1", subscriptions[0].ID)
		assert.Equal(t, "Netflix", subscriptions[0].ServiceName)
		assert.Equal(t, 999, subscriptions[0].Price)
		assert.Equal(t, "2024", subscriptions[0].StartYear)
		assert.Equal(t, "03", subscriptions[0].StartMonth)
		assert.Equal(t, "2024", *subscriptions[0].EndYear)
		assert.Equal(t, "12", *subscriptions[0].EndMonth)
		// Yandex
		assert.Equal(t, "id-12", subscriptions[1].ID)
		assert.Equal(t, "Yandex", subscriptions[1].ServiceName)
		assert.Equal(t, 299, subscriptions[1].Price)
		assert.Nil(t, subscriptions[1].EndYear)
		assert.Nil(t, subscriptions[1].EndMonth)
		// Кинопоиск
		assert.Equal(t, "id-123", subscriptions[2].ID)
		assert.Equal(t, "Кинопоиск", subscriptions[2].ServiceName)
		assert.Equal(t, 399, subscriptions[2].Price)
		assert.Nil(t, subscriptions[2].EndYear)
		assert.Nil(t, subscriptions[2].EndMonth)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

}
