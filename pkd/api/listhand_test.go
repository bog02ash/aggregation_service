package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"my_project/pkd/db"
)

func TestListHandler(t *testing.T) {
	mockDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("ошибка создания mock: %v", err)
	}
	defer mockDB.Close()

	oldDB := db.DB
	db.DB = mockDB
	defer func() { db.DB = oldDB }()

	tests := []struct {
		name             string
		userID           string
		mockDBSetup      func(mock sqlmock.Sqlmock)
		expectedStatus   int
		expectedResponse interface{}
	}{
		{
			name:   "Успешное получение списка подписок с end_date",
			userID: "123e4567-e89b-12d3-a456-426614174000",
			mockDBSetup: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{
					"id", "service_name", "price", "user_id", "start_year", "start_month", "end_year", "end_month",
				}).AddRow(
					"id-12345", "Кинопоиск", 999, "123e4567-e89b-12d3-a456-426614174000", "2024", "03", "2024", "12",
				).AddRow(
					"id-12346", "Spotify", 199, "123e4567-e89b-12d3-a456-426614174000", "2024", "01", "2024", "06",
				)

				mock.ExpectQuery(`SELECT .* FROM subscription WHERE user_id = .*`).
					WithArgs("123e4567-e89b-12d3-a456-426614174000").
					WillReturnRows(rows)
			},
			expectedStatus: http.StatusOK,
			expectedResponse: []interface{}{
				map[string]interface{}{
					"id":           "id-12345",
					"service_name": "Кинопоиск",
					"price":        float64(999),
					"user_id":      "123e4567-e89b-12d3-a456-426614174000",
					"start_date":   "03-2024",
					"end_date":     "12-2024",
				},
				map[string]interface{}{
					"id":           "id-12346",
					"service_name": "Spotify",
					"price":        float64(199),
					"user_id":      "123e4567-e89b-12d3-a456-426614174000",
					"start_date":   "01-2024",
					"end_date":     "06-2024",
				},
			},
		},
		{
			name:   "Успешное получение списка подписок без end_date",
			userID: "123e4567-e89b-12d3-a456-426614174001",
			mockDBSetup: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{
					"id", "service_name", "price", "user_id", "start_year", "start_month", "end_year", "end_month",
				}).AddRow(
					"id-12347", "Yandex", 299, "123e4567-e89b-12d3-a456-426614174001", "2024", "02", nil, nil,
				).AddRow(
					"id-12348", "Telegram", 0, "123e4567-e89b-12d3-a456-426614174001", "2024", "03", nil, nil,
				)

				mock.ExpectQuery(`SELECT .* FROM subscription WHERE user_id = .*`).
					WithArgs("123e4567-e89b-12d3-a456-426614174001").
					WillReturnRows(rows)
			},
			expectedStatus: http.StatusOK,
			expectedResponse: []interface{}{
				map[string]interface{}{
					"id":           "id-12347",
					"service_name": "Yandex",
					"price":        float64(299),
					"user_id":      "123e4567-e89b-12d3-a456-426614174001",
					"start_date":   "02-2024",
				},
				map[string]interface{}{
					"id":           "id-12348",
					"service_name": "Telegram",
					"price":        float64(0),
					"user_id":      "123e4567-e89b-12d3-a456-426614174001",
					"start_date":   "03-2024",
				},
			},
		},
		{
			name:   "Успешное получение пустого списка",
			userID: "123e4567-e89b-12d3-a456-426614174002",
			mockDBSetup: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{
					"id", "service_name", "price", "user_id", "start_year", "start_month", "end_year", "end_month",
				})

				mock.ExpectQuery(`SELECT .* FROM subscription WHERE user_id = .*`).
					WithArgs("123e4567-e89b-12d3-a456-426614174002").
					WillReturnRows(rows)
			},
			expectedStatus:   http.StatusOK,
			expectedResponse: []interface{}{}, // Пустой массив
		},
		{
			name:           "Ошибка (не указан user_id)",
			userID:         "",
			mockDBSetup:    nil,
			expectedStatus: http.StatusBadRequest,
			expectedResponse: map[string]interface{}{
				"error": "не указан идентификатор",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.mockDBSetup != nil {
				tt.mockDBSetup(mock)
			}

			req := httptest.NewRequest(http.MethodGet, "/api/subscriptions?user_id="+tt.userID, nil)

			w := httptest.NewRecorder()

			listHandler(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus == http.StatusOK {
				// Для успешных ответов ожидаем массив
				var response []interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				require.NoError(t, err)

				expectedArray, ok := tt.expectedResponse.([]interface{})
				require.True(t, ok, "expectedResponse должен быть массивом подписок")
				assert.Equal(t, len(expectedArray), len(response))

				// Проверяем каждый элемент
				for i, expectedItem := range expectedArray {
					expectedMap, ok := expectedItem.(map[string]interface{})
					require.True(t, ok)

					responseMap, ok := response[i].(map[string]interface{})
					require.True(t, ok)

					for key, expectedValue := range expectedMap {
						assert.Equal(t, expectedValue, responseMap[key])
					}
				}
			} else {
				// Для ошибок ожидаем объект с полем error
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				require.NoError(t, err)

				expectedMap, ok := tt.expectedResponse.(map[string]interface{})
				require.True(t, ok, "expectedResponse должен быть объектом")

				for key, expectedValue := range expectedMap {
					assert.Equal(t, expectedValue, response[key])
				}
			}
			if tt.mockDBSetup != nil {
				assert.NoError(t, mock.ExpectationsWereMet())
			}
		})
	}
}
func TestTotalPriceHandler(t *testing.T) {
	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer mockDB.Close()

	oldDB := db.DB
	db.DB = mockDB
	defer func() { db.DB = oldDB }()

	tests := []struct {
		name             string
		requestBody      interface{}
		mockDBSetup      func(mock sqlmock.Sqlmock)
		expectedStatus   int
		expectedResponse map[string]interface{}
	}{
		{
			name: "Успешный подсчет суммы с end_date",
			requestBody: map[string]interface{}{
				"service_name": "Netflix",
				"user_id":      "123e4567-e89b-12d3-a456-426614174000",
				"start_date":   "01-2024",
				"end_date":     "12-2024",
			},
			mockDBSetup: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{
					"id", "service_name", "price", "user_id", "start_year", "start_month", "end_year", "end_month",
				}).AddRow(
					"id-1", "Netflix", 999, "123e4567-e89b-12d3-a456-426614174000", "2024", "01", "2024", "06",
				).AddRow(
					"id-2", "Netflix", 1299, "123e4567-e89b-12d3-a456-426614174000", "2024", "03", "2024", "12",
				)

				mock.ExpectQuery(`SELECT id, service_name, price, user_id, start_year, start_month, end_year, end_month FROM subscription`).
					WillReturnRows(rows)
			},
			expectedStatus: http.StatusOK,
			expectedResponse: map[string]interface{}{
				"user_id":      "123e4567-e89b-12d3-a456-426614174000",
				"service_name": "Netflix",
				"total_price":  float64(2298),
				"start_date":   "01-2024",
				"end_date":     "12-2024",
			},
		},
		{
			name: "Успешный подсчет суммы без end_date",
			requestBody: map[string]interface{}{
				"service_name": "Spotify",
				"user_id":      "123e4567-e89b-12d3-a456-426614174001",
				"start_date":   "01-2024",
			},
			mockDBSetup: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{
					"id", "service_name", "price", "user_id", "start_year", "start_month", "end_year", "end_month",
				}).AddRow(
					"id-1", "Spotify", 299, "123e4567-e89b-12d3-a456-426614174001", "2024", "01", nil, nil,
				).AddRow(
					"id-2", "Spotify", 199, "123e4567-e89b-12d3-a456-426614174001", "2024", "02", nil, nil,
				)

				mock.ExpectQuery(`SELECT id, service_name, price, user_id, start_year, start_month, end_year, end_month FROM subscription`).
					WillReturnRows(rows)
			},
			expectedStatus: http.StatusOK,
			expectedResponse: map[string]interface{}{
				"user_id":      "123e4567-e89b-12d3-a456-426614174001",
				"service_name": "Spotify",
				"total_price":  float64(498),
				"start_date":   "01-2024",
			},
		},
		{
			name: "Пустой результат (нет подписок)",
			requestBody: map[string]interface{}{
				"service_name": "Netflix",
				"user_id":      "123e4567-e89b-12d3-a456-426614174002",
				"start_date":   "01-2024",
			},
			mockDBSetup: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{
					"id", "service_name", "price", "user_id", "start_year", "start_month", "end_year", "end_month",
				})
				mock.ExpectQuery(`SELECT id, service_name, price, user_id, start_year, start_month, end_year, end_month FROM subscription`).
					WillReturnRows(rows)
			},
			expectedStatus: http.StatusOK,
			expectedResponse: map[string]interface{}{
				"user_id":      "123e4567-e89b-12d3-a456-426614174002",
				"service_name": "Netflix",
				"total_price":  float64(0),
				"start_date":   "01-2024",
			},
		},
		{
			name:           "Ошибка (пустое тело запроса)",
			requestBody:    nil,
			expectedStatus: http.StatusBadRequest,
			expectedResponse: map[string]interface{}{
				"error": "ошибка десериализации JSON",
			},
		},
		{
			name: "Ошибка (пустой service_name)",
			requestBody: map[string]interface{}{
				"service_name": "",
				"user_id":      "123e4567-e89b-12d3-a456-426614174000",
				"start_date":   "01-2024",
			},
			expectedStatus: http.StatusBadRequest,
			expectedResponse: map[string]interface{}{
				"error": "не указано название сервиса",
			},
		},
		{
			name: "Ошибка (пустой user_id)",
			requestBody: map[string]interface{}{
				"service_name": "Netflix",
				"user_id":      "",
				"start_date":   "01-2024",
			},
			expectedStatus: http.StatusBadRequest,
			expectedResponse: map[string]interface{}{
				"error": "не указан идентификатор пользователя",
			},
		},
		{
			name: "Ошибка (невалидный UUID)",
			requestBody: map[string]interface{}{
				"service_name": "Netflix",
				"user_id":      "not-a-uuid",
				"start_date":   "01-2024",
			},
			expectedStatus: http.StatusBadRequest,
			expectedResponse: map[string]interface{}{
				"error": "поле user_id должно быть валидным UUID",
			},
		},
		{
			name: "Ошибка (пустой start_date)",
			requestBody: map[string]interface{}{
				"service_name": "Netflix",
				"user_id":      "123e4567-e89b-12d3-a456-426614174000",
				"start_date":   "",
			},
			expectedStatus: http.StatusBadRequest,
			expectedResponse: map[string]interface{}{
				"error": "поле start_date обязательно",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.mockDBSetup != nil {
				tt.mockDBSetup(mock)
			}

			var reqBody []byte
			if tt.requestBody != nil {
				reqBody, _ = json.Marshal(tt.requestBody)
			}

			req := httptest.NewRequest(http.MethodPost, "/api/subscriptions", bytes.NewReader(reqBody))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()

			totalPriceHandler(w, req)
			assert.Equal(t, tt.expectedStatus, w.Code)

			var response map[string]interface{}
			err := json.Unmarshal(w.Body.Bytes(), &response)
			require.NoError(t, err)

			if tt.expectedResponse != nil {
				for key, expectedValue := range tt.expectedResponse {
					assert.Equal(t, expectedValue, response[key])
				}
			}
			if tt.mockDBSetup != nil {
				assert.NoError(t, mock.ExpectationsWereMet())
			}
		})
	}
}
