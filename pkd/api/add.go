package api

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"

	"github.com/google/uuid"

	"my_project/pkd/db"
)

type ReqSub struct {
	ServiceName string  `json:"service_name" example:"Netflix"`
	Price       int     `json:"price" example:"299"`
	UserID      string  `json:"user_id" example:"f353ca91-4fc5-49f2-9b9e-304f83d11914"`
	StartDate   string  `json:"start_date" example:"07-2025"`
	EndDate     *string `json:"end_date,omitempty" example:"07-2025"`
}
type RespErr struct {
	Error string `json:"error"`
}

func respErrJSON(w http.ResponseWriter, textErr string, status int) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(RespErr{Error: textErr}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func respJSON(w http.ResponseWriter, data interface{}, status int) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("ошибка при кодировании JSON: %v", err)
	}
}

// AddHandler создает новую подписку
// @Summary      Создать подписку
// @Description  Добавляет новую подписку для пользователя. Даты должны быть в формате MM-YYYY.
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        request body ReqSub true "Данные для создания подписки"
// @Success      201  {object}  map[string]string "Возвращает ID созданной подписки"
// @Failure      400  {object}  map[string]string "Ошибка валидации или некорректный JSON"
// @Failure      500  {object}  map[string]string "Внутренняя ошибка сервера"
// @Router       /subscriptions [post]
func andHandler(w http.ResponseWriter, r *http.Request) {
	var req ReqSub
	//получаем тела
	body, err := io.ReadAll(r.Body)
	if err != nil {
		respErrJSON(w, "ошибка чтения тела", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()
	//анмаршалим json
	if err = json.Unmarshal(body, &req); err != nil {
		respErrJSON(w, "ошибка десериализации JSON", http.StatusBadRequest)
		return
	}
	//проверки переменных
	if req.ServiceName == "" {
		respErrJSON(w, "поле service_name обязательно", http.StatusBadRequest)
		return
	}
	if req.Price <= 0 {
		respErrJSON(w, "поле price должно быть положительным числом", http.StatusBadRequest)
		return
	}
	if req.UserID == "" {
		respErrJSON(w, "поле user_id обязательно", http.StatusBadRequest)
		return
	}
	_, err = uuid.Parse(req.UserID)
	if err != nil {
		respErrJSON(w, "поле user_id должно быть валидно UUID", http.StatusBadRequest)
		return
	}
	if req.StartDate == "" {
		respErrJSON(w, "поле start_date обязательно", http.StatusBadRequest)
		return
	}

	// парсинг start_date
	startYear, startMonth, err := ParseDate(req.StartDate)
	if err != nil {
		respErrJSON(w, "некорректный формат start_date. Ожидается MM-YYYY", http.StatusBadRequest)
		return
	}

	// парсинг end_date (опционально)
	var endYear, endMonth *string
	if req.EndDate != nil {
		year, month, err := ParseDate(*req.EndDate)
		if err != nil {
			respErrJSON(w, "некорректный формат end_date. Ожидается MM-YYYY", http.StatusBadRequest)
			return
		}
		endYear = &year
		endMonth = &month
	}

	// создание структуры для БД
	sub := &db.Subscription{
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      req.UserID,
		StartYear:   startYear,
		StartMonth:  startMonth,
		EndYear:     endYear,
		EndMonth:    endMonth,
	}

	// содаем запись
	id, err := db.Create(sub)
	if err != nil {
		log.Printf("ошибка создания подписки: %v", err)
		respErrJSON(w, "ошибка при сохранении в базу данных", http.StatusInternalServerError)
		return
	}
	respJSON(w, map[string]string{"id": id}, http.StatusCreated)
}

func ParseDate(date string) (year, month string, err error) {
	// Проверка формата регуляркой
	dateRegex := regexp.MustCompile(`^(0[1-9]|1[0-2])-(20[2-9][0-9]|2100)$`) //?????
	if !dateRegex.MatchString(date) {
		return "", "", fmt.Errorf("неверный формат, ожидается MM-YYYY")
	}

	parts := strings.Split(date, "-")

	if len(parts) != 2 {
		return "", "", fmt.Errorf("неверный формат")
	}

	month = parts[0]
	year = parts[1]

	return year, month, nil
}
