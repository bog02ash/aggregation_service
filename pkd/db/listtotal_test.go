package db

import (
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListTotal(t *testing.T) {
	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer mockDB.Close()

	oldDB := DB
	DB = mockDB
	defer func() { DB = oldDB }()

	testUserID := "123e4567-e89b-12d3-a456-426614174000"
	testServiceName := "Netflix"
	testStartYear := "2024"
	testStartMonth := "01"
	testEndYear := "2024"
	testEndMonth := "12"

	t.Run("Успешное получение записей с end_date", func(t *testing.T) {
		endYear1 := "2024"
		endMonth1 := "06"
		endYear2 := "2024"
		endMonth2 := "12"
		expectedSubs := []Subscription{
			{
				ID:          "sub-1",
				ServiceName: testServiceName,
				Price:       999,
				UserID:      testUserID,
				StartYear:   "2024",
				StartMonth:  "01",
				EndYear:     &endYear1,
				EndMonth:    &endMonth1,
			},
			{
				ID:          "sub-2",
				ServiceName: testServiceName,
				Price:       1299,
				UserID:      testUserID,
				StartYear:   "2024",
				StartMonth:  "03",
				EndYear:     &endYear2,
				EndMonth:    &endMonth2,
			},
		}

		// Создаем rows с данными
		rows := sqlmock.NewRows([]string{
			"id", "service_name", "price", "user_id", "start_year", "start_month", "end_year", "end_month",
		})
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

		// Настраиваем мок
		mock.ExpectQuery(regexp.QuoteMeta(`
            SELECT id, service_name, price, user_id, start_year, start_month, end_year, end_month
            FROM subscription
            WHERE user_id = $1
            AND service_name = $2
            AND (start_year::int * 100 + start_month::int) <= ($5::int * 100 + $6::int)
            AND (
                end_year IS NULL 
                OR (COALESCE(end_year, '9999')::int * 100 + COALESCE(end_month, '12')::int) >= ($3::int * 100 + $4::int)
            )
        `)).
			WithArgs(
				testUserID,
				testServiceName,
				testStartYear,
				testStartMonth,
				testEndYear,
				testEndMonth,
			).
			WillReturnRows(rows)

		// Вызываем тестируемую функцию
		subscriptions, err := ListTotal(
			testUserID,
			testServiceName,
			testStartYear,
			testStartMonth,
			&testEndYear,
			&testEndMonth,
		)

		// Проверки
		assert.NoError(t, err)
		assert.Len(t, subscriptions, 2)

		// Проверяем первую подписку
		assert.Equal(t, expectedSubs[0].ID, subscriptions[0].ID)
		assert.Equal(t, expectedSubs[0].Price, subscriptions[0].Price)
		assert.Equal(t, expectedSubs[0].StartYear, subscriptions[0].StartYear)
		assert.Equal(t, expectedSubs[0].EndYear, subscriptions[0].EndYear)

		// Проверяем вторую подписку
		assert.Equal(t, expectedSubs[1].ID, subscriptions[1].ID)
		assert.Equal(t, expectedSubs[1].Price, subscriptions[1].Price)

		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("Успешное получение записей без end_date (бессрочные)", func(t *testing.T) {
		expectedSubs := []Subscription{
			{
				ID:          "sub-3",
				ServiceName: testServiceName,
				Price:       499,
				UserID:      testUserID,
				StartYear:   "2024",
				StartMonth:  "02",
				EndYear:     nil,
				EndMonth:    nil,
			},
		}

		rows := sqlmock.NewRows([]string{
			"id", "service_name", "price", "user_id", "start_year", "start_month", "end_year", "end_month",
		}).AddRow(
			expectedSubs[0].ID,
			expectedSubs[0].ServiceName,
			expectedSubs[0].Price,
			expectedSubs[0].UserID,
			expectedSubs[0].StartYear,
			expectedSubs[0].StartMonth,
			expectedSubs[0].EndYear,
			expectedSubs[0].EndMonth,
		)

		mock.ExpectQuery(regexp.QuoteMeta(`
            SELECT id, service_name, price, user_id, start_year, start_month, end_year, end_month
            FROM subscription
            WHERE user_id = $1
            AND service_name = $2
            AND (start_year::int * 100 + start_month::int) <= ($5::int * 100 + $6::int)
            AND (
                end_year IS NULL 
                OR (COALESCE(end_year, '9999')::int * 100 + COALESCE(end_month, '12')::int) >= ($3::int * 100 + $4::int)
            )
        `)).
			WithArgs(
				testUserID,
				testServiceName,
				testStartYear,
				testStartMonth,
				testEndYear,
				testEndMonth,
			).
			WillReturnRows(rows)

		subscriptions, err := ListTotal(
			testUserID,
			testServiceName,
			testStartYear,
			testStartMonth,
			&testEndYear,
			&testEndMonth,
		)

		assert.NoError(t, err)
		assert.Len(t, subscriptions, 1)
		assert.Nil(t, subscriptions[0].EndYear)
		assert.Nil(t, subscriptions[0].EndMonth)
		assert.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("Пустой результат (нет подписок)", func(t *testing.T) {
		rows := sqlmock.NewRows([]string{
			"id", "service_name", "price", "user_id", "start_year", "start_month", "end_year", "end_month",
		})

		mock.ExpectQuery(regexp.QuoteMeta(`
            SELECT id, service_name, price, user_id, start_year, start_month, end_year, end_month
            FROM subscription
            WHERE user_id = $1
            AND service_name = $2
            AND (start_year::int * 100 + start_month::int) <= ($5::int * 100 + $6::int)
            AND (
                end_year IS NULL 
                OR (COALESCE(end_year, '9999')::int * 100 + COALESCE(end_month, '12')::int) >= ($3::int * 100 + $4::int)
            )
        `)).
			WithArgs(
				testUserID,
				testServiceName,
				testStartYear,
				testStartMonth,
				testEndYear,
				testEndMonth,
			).
			WillReturnRows(rows)

		subscriptions, err := ListTotal(
			testUserID,
			testServiceName,
			testStartYear,
			testStartMonth,
			&testEndYear,
			&testEndMonth,
		)

		assert.NoError(t, err)
		assert.Empty(t, subscriptions)
		assert.Len(t, subscriptions, 0)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}
