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

func TestUpdatePrice(t *testing.T) {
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
			name: "Успешное изменение price c end_date",
			requestBody: map[string]interface{}{
				"id":    "id-12345",
				"price": 499,
			},
			mockDBSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(`UPDATE subscription`).
					WithArgs(499, "id-12345").
					WillReturnResult(sqlmock.NewResult(0, 1))
			},
			expectedStatus: http.StatusOK,
			expectedResponse: map[string]interface{}{
				"status": "ok",
			},
		},
		{
			name:           "Ошибка (пустое тело запроса)",
			requestBody:    nil,
			mockDBSetup:    nil,
			expectedStatus: http.StatusBadRequest,
			expectedResponse: map[string]interface{}{
				"error": "ошибка десериализации JSON",
			},
		},
		{
			name: "Ошибка (пустой id)",
			requestBody: map[string]interface{}{
				"id":    "",
				"price": 499,
			},
			mockDBSetup:    nil,
			expectedStatus: http.StatusBadRequest,
			expectedResponse: map[string]interface{}{
				"error": "поле id обязательно",
			},
		},
		{
			name: "Ошибка (price <= 0)",
			requestBody: map[string]interface{}{
				"id":    "id-12345",
				"price": 0,
			},
			mockDBSetup:    nil,
			expectedStatus: http.StatusBadRequest,
			expectedResponse: map[string]interface{}{
				"error": "поле price должно быть положительным числом",
			},
		},
		{
			name: "Ошибка (подписка не найдена)",
			requestBody: map[string]interface{}{
				"id":    "id-123457",
				"price": 499,
			},
			mockDBSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(`UPDATE subscription`).
					WithArgs(499, "id-123457").
					WillReturnResult(sqlmock.NewResult(0, 0)) // 0 rows affected
			},
			expectedStatus: http.StatusNotFound,
			expectedResponse: map[string]interface{}{
				"error": "подписка не найдена",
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
				switch v := tt.requestBody.(type) {
				case string:
					reqBody = []byte(v)
				default:
					reqBody, _ = json.Marshal(v)
				}
			}
			req := httptest.NewRequest(http.MethodPut, "/api/subscriptions", bytes.NewReader(reqBody))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()

			updateHandler(w, req)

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
