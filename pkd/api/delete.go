package api

import (
	"log"
	"net/http"
	"strings"

	"my_project/pkd/db"
)

// @Summary      Удаляет запись о подписки
// @Description  Удаляет подписки по заданному индентификатору записи
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]string "Подписка успешно удалена"
// @Failure      400  {object}  map[string]string "Идентификатор не указан"
// @Failure      404  {object}  map[string]string "Подписка не найдена"
// @Failure      500  {object}  map[string]string "Внутренняя ошибка сервера"
// @Router       /subscriptions [delete]
func deleteHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		respErrJSON(w, "идентификатор не указан", http.StatusBadRequest)
		return
	}

	err := db.Delete(id)
	if err != nil {
		if strings.Contains(err.Error(), "не найдена") {
			respErrJSON(w, "подписка не найдена", http.StatusNotFound)
			return
		}
		log.Printf("ошибка при изменение записи %s: %v", id, err)
		respErrJSON(w, "внутренняя ошибка сервера", http.StatusInternalServerError)
		return
	}

	respJSON(w, map[string]string{"status": "ok"}, http.StatusOK)

}
