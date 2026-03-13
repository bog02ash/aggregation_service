package db

import (
	"database/sql"
	"fmt"
	"log"
)

var DB *sql.DB

// Subscription представляет подписку пользователя
type Subscription struct {
	ID string `json:"id" db:"id" example:"123e4567-e89b-12d3-a456-426614174000"`
	// UUID первичный ключ
	ServiceName string `json:"service_name" db:"service_name" example:"Netflix"`
	// Название сервиса
	Price int `json:"price" db:"price" example:"299"`
	// Цена в рублях
	UserID string `json:"user_id" db:"user_id" example:"f353ca91-4fc5-49f2-9b9e-304f83d11914"`
	// UUID пользователя
	StartYear string `json:"start_year" db:"start_year" example:"2025"`
	// Год начала
	StartMonth string `json:"start_month" db:"start_month" example:"07"`
	// Месяц начала
	EndYear *string `json:"end_year,omitempty" db:"end_year" example:"2026"`
	// Год окончания (может быть nil)
	EndMonth *string `json:"end_month,omitempty" db:"end_month" example:"12"`
	// Месяц окончания (может быть nil)
}

func Create(subsc *Subscription) (string, error) {
	log.Printf("Создание записи в бд")
	var id string
	var endYear interface{}
	var endMonth interface{}
	if subsc.EndYear != nil && subsc.EndMonth != nil {
		endYear = *subsc.EndYear
		endMonth = *subsc.EndMonth
	} else {
		endYear = nil
		endMonth = nil
	}
	query := `
        INSERT INTO subscription (service_name, price, user_id, start_year, start_month, end_year, end_month) 
        VALUES ($1, $2, $3, $4, $5, $6, $7)
        RETURNING id
    `
	err := DB.QueryRow(
		query,
		subsc.ServiceName,
		subsc.Price,
		subsc.UserID,
		subsc.StartYear,
		subsc.StartMonth,
		endYear,
		endMonth).Scan(&id)
	if err != nil {
		log.Printf("ERROR: ошибка создание записи: %v", err)
		return "", fmt.Errorf("ошибка создание записи: %w", err)
	}
	return id, nil
}

func Read(id string) (*Subscription, error) {
	log.Printf("Получение записи по id")
	subsc := &Subscription{}
	query := `
        SELECT id, service_name, price, user_id, start_year, start_month, end_year, end_month
        FROM subscription
        WHERE id = $1
    `
	err := DB.QueryRow(query, id).Scan(
		&subsc.ID,
		&subsc.ServiceName,
		&subsc.Price,
		&subsc.UserID,
		&subsc.StartYear,
		&subsc.StartMonth,
		&subsc.EndYear,
		&subsc.EndMonth)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Printf("ERROR: подписка с ID %s не найдена: %v", id, err)
			return nil, fmt.Errorf("подписка с ID %s не найдена", id)
		}
		log.Printf("ERROR: ошибка получение записи по ID %s: %v", id, err)
		return nil, fmt.Errorf("ошибка получение записи по ID: %w", err)
	}
	return subsc, nil
}

func UpdatePrice(newPrice int, id string) error {
	log.Printf("Изменение prise по ID %s", id)
	query := `
        UPDATE subscriptions 
        SET price = $1
        WHERE id = $2
    `
	res, err := DB.Exec(query, newPrice, id)
	if err != nil {
		log.Printf("ERROR: ошибка обновления price по ID %s: %v", id, err)
		return fmt.Errorf("ошибка обновления price по ID %w", err)
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		log.Printf("ERROR: ошибка получения количества обновленных строк %v", err)
		return fmt.Errorf("ошибка получения количества обновленных строк: %w", err)
	}

	if rowsAffected == 0 {
		log.Printf("ERROR: подписка с ID %s не найдена", id)
		return fmt.Errorf("подписка с ID %s не найдена", id)
	}

	log.Printf("Цена подписки %s успешно изменена на %d руб", id, newPrice)
	return nil
}
func Delete(id string) error {
	query := `
            DELETE FROM subscription 
            WHERE id = $1
         `
	res, err := DB.Exec(query, id)
	if err != nil {
		log.Printf("ERROR: ошибка удаления записи по ID %s: %v", id, err)
		return fmt.Errorf("ошибка удаления записи по ID %w", err)
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		log.Printf("ERROR: ошибка получения количества обновленных строк %v", err)
		return fmt.Errorf("ошибка получения количества обновленных строк: %w", err)
	}
	if rowsAffected == 0 {
		log.Printf("ERROR: подписка с ID %s не найдена: %v", id, err)
		return fmt.Errorf("подписка с ID %s не найдена: %w", id, err)
	}
	return nil
}
func List(userId string) ([]Subscription, error) {
	log.Printf("Получение записей по user_id")
	query := `
        SELECT id, service_name, price, user_id, start_year, start_month, end_year, end_month
        FROM subscription
        WHERE user_id = $1
        ORDER BY start_year DESC, start_month DESC
    `
	rows, err := DB.Query(query, userId)
	if err != nil {
		log.Printf("ERROR: ошибка запроса по user_id: %v", err)
		return nil, fmt.Errorf("ошибка запроса по user_id: %w", err)
	}
	defer rows.Close()
	var subscriptions []Subscription
	for rows.Next() {
		var subsc Subscription
		err := rows.Scan(
			&subsc.ID,
			&subsc.ServiceName,
			&subsc.Price,
			&subsc.UserID,
			&subsc.StartYear,
			&subsc.StartMonth,
			&subsc.EndYear,
			&subsc.EndMonth)
		if err != nil {
			log.Printf("ERROR: ошибка сканирования: %v", err)
			return nil, fmt.Errorf("ошибка сканирования: %w", err)
		}
		subscriptions = append(subscriptions, subsc)
	}
	return subscriptions, nil
}
func ListTotal(userID, serviceName, startYear, startMonth string, endYear, endMonth *string) ([]Subscription, error) {
	log.Printf("Получение записей по user_id и service_name")
	query := `
        SELECT id, service_name, price, user_id, start_year, start_month, end_year, end_month
        FROM subscription
        WHERE user_id = $1
        AND service_name = $2
        AND (start_year::int * 100 + start_month::int) <= ($5::int * 100 + $6::int)
        AND (
            end_year IS NULL 
            OR (COALESCE(end_year, '9999')::int * 100 + COALESCE(end_month, '12')::int) >= ($3::int * 100 + $4::int)
        )
    `
	// Преобразуем *string в interface{} для передачи в SQL
	var endYearArg, endMonthArg interface{}
	if endYear != nil {
		endYearArg = *endYear
	} else {
		endYearArg = nil
	}
	if endMonth != nil {
		endMonthArg = *endMonth
	} else {
		endMonthArg = nil
	}

	rows, err := DB.Query(query, userID, serviceName, startYear, startMonth, endYearArg, endMonthArg)
	if err != nil {
		log.Printf("ERROR: ошибка запроса по по user_id и service_name: %v", err)
		return nil, fmt.Errorf("ошибка запроса по по user_id и service_name: %w", err)
	}
	defer rows.Close()
	var subscriptions []Subscription
	for rows.Next() {
		var subsc Subscription
		err := rows.Scan(
			&subsc.ID,
			&subsc.ServiceName,
			&subsc.Price,
			&subsc.UserID,
			&subsc.StartYear,
			&subsc.StartMonth,
			&subsc.EndYear,
			&subsc.EndMonth)
		if err != nil {
			log.Printf("ERROR: ошибка сканирования: %v", err)
			return nil, fmt.Errorf("ошибка сканирования: %w", err)
		}
		subscriptions = append(subscriptions, subsc)
	}
	return subscriptions, nil
}
