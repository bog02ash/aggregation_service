package db

import (
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"log"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

type Migrator struct {
	srcDriver source.Driver
}

func NewMigrator(sqlFile embed.FS, dirName string) *Migrator {
	log.Printf("Инициализация миграциона с использованием встроенных SQL-файлов из каталога.: %s", dirName)

	d, err := iofs.New(sqlFile, dirName)
	if err != nil {
		log.Printf("ERROR: не удалось создать драйвер iofs : %v", err)
		panic(fmt.Errorf("не удалось создать драйвер iofs: %w", err))
	}
	return &Migrator{srcDriver: d}
}

// ApplyMigrations применяет миграции к базе данных.
func (m *Migrator) ApplyMigrations(db *sql.DB) error {
	log.Printf("Начало процесса подачи заявки на миграцию")
	// Создаем экземпляр драйвера базы данных для PostgreSQL.
	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		log.Printf("ERROR: не удалось создать экземпляр драйвера postgres: %v", err)
		return fmt.Errorf("не удалось создать экземпляр драйвера postgres: %w", err)
	}

	log.Printf("Инициализация миграциона с драйверами источника и базы данных...")
	// Создаем новый экземпляр мигратора с использованием драйвера источника и драйвера базы данных PostgreSQL.
	migrator, err := migrate.NewWithInstance("iofs", m.srcDriver, "psql_db", driver)
	if err != nil {
		log.Printf("ERROR: не удалось создать экземпляр мигратора: %v", err)
		return fmt.Errorf("не удалось создать экземпляр мигратора: %w", err)
	}

	// Закрываем мигратор в конце работы функции.
	defer func() {
		migrator.Close()
	}()
	// Применяем миграции.
	log.Printf("Применение миграций")
	if err := migrator.Up(); err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			log.Printf("INFO: новая миграция не требуется (БД обновлена)")
			return nil
		}
		log.Printf("ERROR: не удалось применить миграцию : %v", err)
		return fmt.Errorf("не удалось применить миграцию : %w", err)
	}

	return nil
}
