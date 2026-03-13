package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"my_project/pkd/db"
)

func TestGet(t *testing.T) {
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
			name: "Успешное получение записи по id c end_date",
			id:   "id-12345",
			mockDBSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(`SELECT .* FROM subscription`).
					WithArgs("id-12345").
					WillReturnRows(sqlmock.NewRows([]string{"id", "service_name", "price", "user_id", "start_year", "start_month", "end_year", "end_month"}).AddRow("id-12345", "Netflix", 999, "123e4567-e89b-12d3-a456-426614174000", "2024", "03", "2024", "12"))
			},
			expectedStatus: http.StatusOK,
			expectedResponse: map[string]interface{}{
				"id":           "id-12345",
				"service_name": "Netflix",
				"price":        float64(999),
				"user_id":      "123e4567-e89b-12d3-a456-426614174000",
				"start_date":   "03-2024",
				"end_date":     "12-2024",
			},
		},
		{
			name: "Успешное получение записи по id без end_date",
			id:   "id-12345",
			mockDBSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(`SELECT .* FROM subscription`).
					WithArgs("id-12345").
					WillReturnRows(sqlmock.NewRows([]string{"id", "service_name", "price", "user_id", "start_year", "start_month", "end_year", "end_month"}).AddRow("id-12345", "Yandex", 299, "123e4567-e89b-12d3-a456-426614174000", "2024", "02", nil, nil))
			},
			expectedStatus: http.StatusOK,
			expectedResponse: map[string]interface{}{
				"id":           "id-12345",
				"service_name": "Yandex",
				"price":        float64(299),
				"user_id":      "123e4567-e89b-12d3-a456-426614174000",
				"start_date":   "02-2024",
			},
		},
		{
			name:           "Ошибка (не указан id)",
			id:             "",
			expectedStatus: http.StatusBadRequest,
			expectedResponse: map[string]interface{}{
				"error": "не указан идентификатор",
			},
		},
		{name: "Ошибка (Подписка с данным id не найдена)",
			id: "id-123457",
			mockDBSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(`SELECT .* FROM subscription`).
					WithArgs("id-123457").
					WillReturnError(sql.ErrNoRows)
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

			req := httptest.NewRequest(http.MethodGet, "/api/subscriptions?id="+tt.id, nil)

			w := httptest.NewRecorder() //???

			getHandler(w, req)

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
