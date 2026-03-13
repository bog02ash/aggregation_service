// Package main
//
// @title           Subscription API
// @version         1.0
// @description     API для управления подписками пользователей.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /api
package main

import (
	"database/sql"
	"embed"
	"fmt"
	"log"
	"os"

	_ "my_project/docs"

	"github.com/joho/godotenv"

	"my_project/pkd/api"
	"my_project/pkd/db"
	"my_project/pkd/server"
)

//go:embed migrations/*.sql
var MigtionsFS embed.FS

func main() {
	_ = godotenv.Load()
	port := os.Getenv("PORT")
	migrationDir := os.Getenv("MIGRATION_DIR")
	connectStr := os.Getenv("CONNECT_STR")

	migrator := db.NewMigrator(MigtionsFS, migrationDir)

	fmt.Printf("Получаем экземпляр БД")
	conn, err := sql.Open("postgres", connectStr)
	if err != nil {
		log.Printf("ERROR: не удалось установить соединение с БД: %v", err)
		panic(fmt.Errorf("не удалось установить соединение с БД:: %w", err))
	}

	defer conn.Close()

	fmt.Printf("Применяем играцию")
	err = migrator.ApplyMigrations(conn)
	if err != nil {
		log.Printf("ERROR: не удалось приенить миграцию к БД: %v", err)
		panic(fmt.Errorf("не удалось приенить миграцию к БД: %w", err))
	}
	api.Init()

	server.StartServer(port)

}
