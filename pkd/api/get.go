package api

import (
	"fmt"
	"log"
	"net/http"

	"my_project/pkd/db"
)

type RespSub struct {
	ID          string  `json:"id" example:"123e4567-e89b-12d3-a456-426614174000"`
	ServiceName string  `json:"service_name" example:"Netflix"`
	Price       int     `json:"price" example:"299"`
	UserID      string  `json:"user_id" example:"f353ca91-4fc5-49f2-9b9e-304f83d11914"`
	StartDate   string  `json:"start_date" example:"01-2025"`
	EndDate     *string `json:"end_date,omitempty" example:"01-2025"`
}

func FormatMonthYear(year, month string) string {
	return fmt.Sprintf("%s-%s", month, year)
}

// @Summary      Получить подписку по ID
// @Tags         subscriptions
// @Produce      json
// @Param        id   query      string  true  "ID подписки"
// @Failure      400  {object}  map[string]string "ID не указан"
// @Failure      404  {object}  map[string]string "Подписка не найдена"
// @Failure      500  {object}  map[string]string "Внутренняя ошибка сервера"
// @Router       /subscriptions [get]
func getHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		respErrJSON(w, "не указан идентификатор", http.StatusBadRequest)
		return
	}
	sub, err := db.Read(id)
	if err != nil {
		// Проверяем, что это ошибка "не найдено"
		if err.Error() == "подписка с ID "+id+" не найдена" {
			respErrJSON(w, "подписка не найдена", http.StatusNotFound)
			return
		}
		log.Printf("ошибка при чтении подписки %s: %v", id, err)
		respErrJSON(w, "внутренняя ошибка сервера", http.StatusInternalServerError)
		return
	}
	startDate := FormatMonthYear(sub.StartYear, sub.StartMonth)
	var endDate *string
	if sub.EndYear != nil && sub.EndMonth != nil {
		ed := FormatMonthYear(*sub.EndYear, *sub.EndMonth)
		endDate = &ed
	}

	response := RespSub{
		ID:          sub.ID,
		ServiceName: sub.ServiceName,
		Price:       sub.Price,
		UserID:      sub.UserID,
		StartDate:   startDate,
		EndDate:     endDate,
	}
	respJSON(w, response, http.StatusOK)
}
