package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"my_project/pkd/db"
)

func TestDeleteHandler(t *testing.T) {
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
		id               string
		mockDBSetup      func(mock sqlmock.Sqlmock)
		expectedStatus   int
		expectedResponse map[string]interface{}
	}{
		{
			name: "Успешное удаление подписки",
			id:   "id-12345",
			mockDBSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(`DELETE FROM subscription`).
					WithArgs("id-12345").
					WillReturnResult(sqlmock.NewResult(0, 1)) // 1 row affected
			},
			expectedStatus: http.StatusOK,
			expectedResponse: map[string]interface{}{
				"status": "ok",
			},
		},
		{
			name: "Ошибка (подписка не найдена)",
			id:   "id-123457",
			mockDBSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(`DELETE FROM subscription`).
					WithArgs("id-123457").
					WillReturnResult(sqlmock.NewResult(0, 0)) // 0 rows affected
			},
			expectedStatus: http.StatusNotFound,
			expectedResponse: map[string]interface{}{
				"error": "подписка не найдена",
			},
		},
		{
			name:           "Ошибка (не указан id)",
			id:             "",
			mockDBSetup:    nil,
			expectedStatus: http.StatusBadRequest,
			expectedResponse: map[string]interface{}{
				"error": "идентификатор не указан",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Настраиваем мок БД
			if tt.mockDBSetup != nil {
				tt.mockDBSetup(mock)
			}

			// Создаем запрос с query параметром
			req := httptest.NewRequest(http.MethodDelete, "/api/subscriptions?id="+tt.id, nil)

			// Создаем ResponseRecorder
			w := httptest.NewRecorder()

			// Вызываем хендлер
			deleteHandler(w, req)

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
