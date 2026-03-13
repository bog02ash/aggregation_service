package server

import (
	"fmt"
	"log"
	"net/http"
)

func StartServer(port string) {
	log.Printf("Запуск сервера..")
	if port == "" {
		port = "8088"
	}
	log.Printf("Сервер запущен на порту %s", port)
	port = ":" + port
	err := http.ListenAndServe(port, nil)
	if err != nil {
		log.Printf("ERROR: failed to start server: %v", err)
		panic(fmt.Errorf("failed to start server: %w", err))
	}
}
