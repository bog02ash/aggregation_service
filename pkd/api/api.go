package api

import (
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger"
)

func Init() {
	// МАРШРУТ ДЛЯ SWAGGER
	http.Handle("/swagger/", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))
	http.HandleFunc("/api/subscriptions", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			if r.URL.Query().Get("id") != "" {
				getHandler(w, r)
			} else if r.URL.Query().Get("user_id") != "" {
				listHandler(w, r)
			} else {
				respErrJSON(w, "не указан параметр id или user_id", http.StatusBadRequest)
			}
		case http.MethodPost:
			andHandler(w, r)
		case http.MethodDelete:
			deleteHandler(w, r)
		case http.MethodPut:
			updateHandler(w, r)
		default:
			respErrJSON(w, "метод не поддерживается", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/api/total", totalPriceHandler)
}
