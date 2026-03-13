package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseDate(t *testing.T) {
	tests := []struct {
		name          string
		input         string
		expectedYear  string
		expectedMonth string
		expectedError string
	}{
		// Корректные форматы
		{
			name:          "Успешный парсинг - январь 2025",
			input:         "01-2025",
			expectedYear:  "2025",
			expectedMonth: "01",
			expectedError: "",
		},
		{
			name:          "Успешный парсинг - декабрь 2025",
			input:         "12-2025",
			expectedYear:  "2025",
			expectedMonth: "12",
			expectedError: "",
		},
		// Неверные форматы месяцев
		{
			name:          "Ошибка (месяц 00)",
			input:         "00-2025",
			expectedError: "неверный формат, ожидается MM-YYYY",
		},
		{
			name:          "Ошибка (месяц 13)",
			input:         "13-2025",
			expectedError: "неверный формат, ожидается MM-YYYY",
		},
		{
			name:          "Ошибка (месяц с одной цифрой)",
			input:         "1-2025",
			expectedError: "неверный формат, ожидается MM-YYYY",
		},
		// Неверные форматы годов
		{
			name:          "Ошибка (год больше 2100)",
			input:         "03-2101",
			expectedError: "неверный формат, ожидается MM-YYYY",
		},
		{
			name:          "Ошибка (год буквами)",
			input:         "03-20ab",
			expectedError: "неверный формат, ожидается MM-YYYY",
		},
		// Неверные разделители и форматы
		{
			name:          "Ошибка (разделитель точка)",
			input:         "03.2025",
			expectedError: "неверный формат, ожидается MM-YYYY",
		},
		{
			name:          "Ошибка (разделитель)",
			input:         "03/2025",
			expectedError: "неверный формат, ожидается MM-YYYY",
		},
		{
			name:          "Ошибка (разделитель пробел)",
			input:         "03 2025",
			expectedError: "неверный формат, ожидается MM-YYYY",
		},
		{
			name:          "Ошибка - (без разделителя)",
			input:         "032025",
			expectedError: "неверный формат, ожидается MM-YYYY",
		},
		// Пустые и некорректные входные данные
		{
			name:          "Ошибка (пустая строка)",
			input:         "",
			expectedError: "неверный формат, ожидается MM-YYYY",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			year, month, err := ParseDate(tt.input)
			if tt.expectedError != "" {
				// Ожидаем ошибку
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Empty(t, year)
				assert.Empty(t, month)
			} else {
				// Ожидаем успех
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedYear, year)
				assert.Equal(t, tt.expectedMonth, month)
			}
		})
	}
}
