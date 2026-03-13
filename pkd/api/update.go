package api

import (
	"encoding/json"
	"io"
	"log"
	"net/http"

	"my_project/pkd/db"
)

type ReqUpPrice struct {
	ID    string `json:"id" example:"123e4567-e89b-12d3-a456-426614174000"`
	Price int    `json:"price" example:"299"` // Новая цена
}

// @Summary      Обновить цену подписки
// @Description  Изменяет стоимость подписки по указанному ID
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        request body ReqUpPrice true "Данные для обновления цены (ID и новая цена)"
// @Success      200  {object}  map[string]string "Цена успешно обновлена"
// @Failure      400  {object}  map[string]string "Неверный запрос (пустой ID, цена <= 0 или неверный JSON)"
// @Failure      404  {object}  map[string]string "Подписка с указанным ID не найдена"
// @Failure      500  {object}  map[string]string "Внутренняя ошибка сервера"
// @Router       /subscriptions [put]
func updateHandler(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		respErrJSON(w, "ошибка чтения тела запроса", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var req ReqUpPrice

	if err = json.Unmarshal(body, &req); err != nil {
		respErrJSON(w, "ошибка десериализации JSON", http.StatusBadRequest)
		return
	}

	if req.Price <= 0 {
		respErrJSON(w, "поле price должно быть положительным числом", http.StatusBadRequest)
		return
	}
	if req.ID == "" {
		respErrJSON(w, "поле id обязательно", http.StatusBadRequest)
		return
	}

	// делаем запрос на изменение price
	err = db.UpdatePrice(req.Price, req.ID)
	if err != nil {
		if err.Error() == "подписка с ID "+req.ID+" не найдена" {
			respErrJSON(w, "подписка не найдена", http.StatusNotFound)
			return
		}
		log.Printf("ошибка при изменение записи %s: %v", req.ID, err)
		respErrJSON(w, "внутренняя ошибка сервера", http.StatusInternalServerError)
		return
	}
	// собираем ответ в json
	respJSON(w, map[string]string{"status": "ok"}, http.StatusOK)
}
