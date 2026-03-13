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

func TestAdd(t *testing.T) {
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
		requestBody      interface{}
		mockDBSetup      func(mock sqlmock.Sqlmock)
		expectedStatus   int
		expectedResponse map[string]interface{}
	}{
		{
			name: "Успешное создание подписки с end_date",
			requestBody: map[string]interface{}{
				"service_name": "Netflix",
				"price":        999,
				"user_id":      "123e4567-e89b-12d3-a456-426614174000",
				"start_date":   "03-2024",
				"end_date":     "12-2024",
			},
			mockDBSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(`INSERT INTO subscription`).
					WithArgs("Netflix", 999, "123e4567-e89b-12d3-a456-426614174000", "2024", "03", "2024", "12").
					WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("new-id-12345"))
			},
			expectedStatus: http.StatusCreated,
			expectedResponse: map[string]interface{}{
				"id": "new-id-12345",
			},
		},
		{
			name: "Успешное создание подписки без end_date",
			requestBody: map[string]interface{}{
				"service_name": "Yandex",
				"price":        299,
				"user_id":      "123e4567-e89b-12d3-a456-426614174000",
				"start_date":   "02-2024",
			},
			mockDBSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(`INSERT INTO subscription`).
					WithArgs("Yandex", 299, "123e4567-e89b-12d3-a456-426614174000", "2024", "02", nil, nil).
					WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("new-id-12345"))
			},
			expectedStatus: http.StatusCreated,
			expectedResponse: map[string]interface{}{
				"id": "new-id-12345",
			},
		},
		{
			name:           "Ошибка (пустое тело запроса)",
			requestBody:    "",
			expectedStatus: http.StatusBadRequest,
			expectedResponse: map[string]interface{}{
				"error": "ошибка десериализации JSON",
			},
		},
		{
			name: "Ошибка (пустой service_name)",
			requestBody: map[string]interface{}{
				"service_name": "",
				"price":        999,
				"user_id":      "123e4567-e89b-12d3-a456-426614174000",
				"start_date":   "03-2024",
			},
			expectedStatus: http.StatusBadRequest,
			expectedResponse: map[string]interface{}{
				"error": "поле service_name обязательно",
			},
		},
		{
			name: "Ошибка (price <= 0)",
			requestBody: map[string]interface{}{
				"service_name": "Netflix",
				"price":        0,
				"user_id":      "123e4567-e89b-12d3-a456-426614174000",
				"start_date":   "03-2024",
			},
			expectedStatus: http.StatusBadRequest,
			expectedResponse: map[string]interface{}{
				"error": "поле price должно быть положительным числом",
			},
		},
		{
			name: "Ошибка(пустой user_id)",
			requestBody: map[string]interface{}{
				"service_name": "Netflix",
				"price":        999,
				"user_id":      "",
				"start_date":   "03-2024",
			},
			expectedStatus: http.StatusBadRequest,
			expectedResponse: map[string]interface{}{
				"error": "поле user_id обязательно",
			},
		},
		{
			name: "Ошибка(не валидный user_id)",
			requestBody: map[string]interface{}{
				"service_name": "Netflix",
				"price":        999,
				"user_id":      "123-id",
				"start_date":   "03-2024",
			},
			expectedStatus: http.StatusBadRequest,
			expectedResponse: map[string]interface{}{
				"error": "поле user_id должно быть валидно UUID",
			},
		},
		{
			name: "Ошибка (пустой start_date)",
			requestBody: map[string]interface{}{
				"service_name": "Netflix",
				"price":        999,
				"user_id":      "123e4567-e89b-12d3-a456-426614174000",
				"start_date":   "",
			},
			expectedStatus: http.StatusBadRequest,
			expectedResponse: map[string]interface{}{
				"error": "поле start_date обязательно",
			},
		},
		{
			name: "Ошибка (неверный формат start_date)",
			requestBody: map[string]interface{}{
				"service_name": "Netflix",
				"price":        999,
				"user_id":      "123e4567-e89b-12d3-a456-426614174000",
				"start_date":   "2024-03",
			},
			expectedStatus: http.StatusBadRequest,
			expectedResponse: map[string]interface{}{
				"error": "некорректный формат start_date. Ожидается MM-YYYY",
			},
		},
		{
			name: "Ошибка (неверный формат end_date)",
			requestBody: map[string]interface{}{
				"service_name": "Netflix",
				"price":        999,
				"user_id":      "123e4567-e89b-12d3-a456-426614174000",
				"start_date":   "03-2024",
				"end_date":     "2024-12",
			},
			expectedStatus: http.StatusBadRequest,
			expectedResponse: map[string]interface{}{
				"error": "некорректный формат end_date. Ожидается MM-YYYY",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Настраиваем мок БД
			if tt.mockDBSetup != nil {
				tt.mockDBSetup(mock)
			}
			// Создаем тело запроса
			var reqBody []byte
			if tt.requestBody != nil {
				switch v := tt.requestBody.(type) {
				case string:
					reqBody = []byte(v)
				default:
					reqBody, _ = json.Marshal(v)
				}
			}
			// Создаем запрос
			req := httptest.NewRequest(http.MethodPost, "/api/subscriptions", bytes.NewReader(reqBody))
			req.Header.Set("Content-Type", "application/json")

			// Создаем ResponseRecorder
			w := httptest.NewRecorder() //???
			// Вызываем хендлер
			andHandler(w, req)
			// Проверяем статус
			assert.Equal(t, tt.expectedStatus, w.Code)
			// Проверяем тело ответа
			var response map[string]interface{}
			err := json.Unmarshal(w.Body.Bytes(), &response)
			require.NoError(t, err)
			if tt.expectedResponse != nil {
				for key, expectedValue := range tt.expectedResponse {
					assert.Equal(t, expectedValue, response[key])

				}
			}
			// Проверяем, что все ожидания мока выполнены
			if tt.mockDBSetup != nil {
				assert.NoError(t, mock.ExpectationsWereMet())
			}
		})
	}
}
