package api

import (
	"encoding/json"
	"io"
	"log"
	"net/http"

	"github.com/google/uuid"

	"my_project/pkd/db"
)

// @Summary      Получить все подписки пользователя
// @Description  Возвращает список всех подписок пользователя по его ID
// @Tags         subscriptions
// @Produce      json
// @Param        user_id query string true "ID пользователя (UUID)"
// @Success      200  {array}   RespSub  "Список подписок"
// @Failure      400  {object} map[string]string "Не указан ID пользователя"
// @Failure      500  {object} map[string]string "Внутренняя ошибка сервера"
// @Router       /subscriptions [get]
func listHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		respErrJSON(w, "не указан идентификатор", http.StatusBadRequest)
		return
	}
	subscriptions, err := db.List(userID)
	if err != nil {
		log.Printf("ошибка при получении подписок пользователя %s: %v", userID, err)
		respErrJSON(w, "внутренняя ошибка сервера", http.StatusInternalServerError)
		return
	}

	// 3. Преобразуем в формат для ответа
	response := make([]RespSub, 0, len(subscriptions))

	for _, sub := range subscriptions {
		startDate := FormatMonthYear(sub.StartYear, sub.StartMonth)

		var endDate *string
		if sub.EndYear != nil && sub.EndMonth != nil {
			ed := FormatMonthYear(*sub.EndYear, *sub.EndMonth)
			endDate = &ed
		}

		response = append(response, RespSub{
			ID:          sub.ID,
			ServiceName: sub.ServiceName,
			Price:       sub.Price,
			UserID:      sub.UserID,
			StartDate:   startDate,
			EndDate:     endDate,
		})
	}

	respJSON(w, response, http.StatusOK)
}

type TotalPriceResp struct {
	UserID      string  `json:"user_id" example:"f353ca91-4fc5-49f2-9b9e-304f83d11914"`
	ServiceName string  `json:"service_name" example:"Netflix"`
	TotalPrice  int     `json:"total_price" example:"799"`
	StartDate   string  `json:"start_date" example:"01-2025"`
	EndDate     *string `json:"end_date,omitempty" example:"01-2025"`
}

type ReqTotalList struct {
	ServiceName string  `json:"service_name" example:"Netflix"`
	UserID      string  `json:"user_id" example:"f353ca91-4fc5-49f2-9b9e-304f83d11914"`
	StartDate   string  `json:"start_date" example:"01-2025"`
	EndDate     *string `json:"end_date,omitempty" example:"01-2025"`
}

// @Summary      Рассчитать общую стоимость подписок
// @Description  Считает сумму цен всех подписок пользователя по заданному сервису и периоду
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        request body ReqTotalList true "Параметры для расчета (service_name, user_id, start_date, end_date опционально)"
// @Success      200  {object}  TotalPriceResp "Успешный расчет стоимости"
// @Failure      400  {object}  map[string]string "Ошибка валидации или неверный формат"
// @Failure      500  {object}  map[string]string "Внутренняя ошибка сервера"
// @Router       /total [post]
func totalPriceHandler(w http.ResponseWriter, r *http.Request) {
	var reqTotal ReqTotalList

	body, err := io.ReadAll(r.Body)
	if err != nil {
		respErrJSON(w, "ошибка чтения тела", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if err = json.Unmarshal(body, &reqTotal); err != nil {
		respErrJSON(w, "ошибка десериализации JSON", http.StatusBadRequest)
		return
	}
	if reqTotal.ServiceName == "" {
		respErrJSON(w, "не указано название сервиса", http.StatusBadRequest)
		return
	}
	if reqTotal.UserID == "" {
		respErrJSON(w, "не указан идентификатор пользователя", http.StatusBadRequest)
		return
	}
	if _, err = uuid.Parse(reqTotal.UserID); err != nil {
		respErrJSON(w, "поле user_id должно быть валидным UUID", http.StatusBadRequest)
		return
	}
	if reqTotal.StartDate == "" {
		respErrJSON(w, "поле start_date обязательно", http.StatusBadRequest)
		return
	}

	startYear, startMonth, err := ParseDate(reqTotal.StartDate)
	if err != nil {
		respErrJSON(w, "некорректный формат start_date. Ожидается MM-YYYY", http.StatusBadRequest)
		return
	}

	var endYear, endMonth *string
	if reqTotal.EndDate != nil {
		year, month, err := ParseDate(*reqTotal.EndDate)
		if err != nil {
			respErrJSON(w, "некорректный формат end_date. Ожидается MM-YYYY", http.StatusBadRequest)
			return
		}
		endYear = &year
		endMonth = &month
	}

	subscriptions, err := db.ListTotal(reqTotal.ServiceName, reqTotal.UserID, startYear, startMonth, endYear, endMonth)
	if err != nil {
		log.Printf("ошибка при получении подписок пользователя %s: %v", reqTotal.UserID, err)
		respErrJSON(w, "внутренняя ошибка сервера", http.StatusInternalServerError)
		return
	}

	totalPrice := 0
	for _, sub := range subscriptions {
		totalPrice += sub.Price
	}

	response := TotalPriceResp{
		UserID:      reqTotal.UserID,
		ServiceName: reqTotal.ServiceName,
		TotalPrice:  totalPrice,
		StartDate:   reqTotal.StartDate,
		EndDate:     reqTotal.EndDate,
	}

	respJSON(w, response, http.StatusOK)
}
