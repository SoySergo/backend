package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	migrationsDir = "../internal/database/migrations" // Директория для хранения миграций
)

func main() {
	// Определение флагов командной строки
	createCmd := flag.NewFlagSet("create", flag.ExitOnError)
	namePtr := createCmd.String("name", "", "Название миграции (обязательно)")

	// Проверка наличия команды
	if len(os.Args) < 2 {
		fmt.Println("Использование: migrate create -name <название_миграции>")
		os.Exit(1)
	}

	// Обработка команды
	switch os.Args[1] {
	case "create":
		err := createCmd.Parse(os.Args[2:])
		if err != nil {
			fmt.Println("Ошибка парсинга аргументов:", err)
			os.Exit(1)
		}

		if *namePtr == "" {
			fmt.Println("Необходимо указать название миграции с помощью флага -name")
			createCmd.PrintDefaults()
			os.Exit(1)
		}

		err = createMigration(*namePtr)
		if err != nil {
			fmt.Println("Ошибка создания миграции:", err)
			os.Exit(1)
		}
	default:
		fmt.Printf("Неизвестная команда: %s\n", os.Args[1])
		fmt.Println("Использование: migrate create -name <название_миграции>")
		os.Exit(1)
	}
}

// createMigration генерирует файлы миграции с правильной нумерацией
func createMigration(name string) error {
	// Создаем директорию для миграций, если она не существует
	if err := os.MkdirAll(migrationsDir, 0755); err != nil {
		return fmt.Errorf("не удалось создать директорию миграций: %w", err)
	}

	// Определение номер следующей миграции
	nextVersion, err := getNextVersion()
	if err != nil {
		return err
	}

	// Формирование имен файлов
	versionStr := fmt.Sprintf("%06d", nextVersion)
	sanitizedName := strings.ReplaceAll(name, " ", "_")

	upFilename := filepath.Join(migrationsDir, fmt.Sprintf("%s_%s.up.sql", versionStr, sanitizedName))
	downFilename := filepath.Join(migrationsDir, fmt.Sprintf("%s_%s.down.sql", versionStr, sanitizedName))

	// Шаблоны содержимого для файлов миграций
	upContent := fmt.Sprintf(`-- Миграция: %s
-- Создана: %s
-- Описание: %s

-- Ваш SQL-код для миграции вперед

`, sanitizedName, time.Now().Format("2006-01-02 15:04:05"), name)

	downContent := fmt.Sprintf(`-- Миграция: %s (откат)
-- Создана: %s
-- Описание: %s

-- Ваш SQL-код для отката миграции

`, sanitizedName, time.Now().Format("2006-01-02 15:04:05"), name)

	// Создание файлов миграций
	if err := os.WriteFile(upFilename, []byte(upContent), 0644); err != nil {
		return fmt.Errorf("не удалось создать файл up-миграции: %w", err)
	}

	if err := os.WriteFile(downFilename, []byte(downContent), 0644); err != nil {
		return fmt.Errorf("не удалось создать файл down-миграции: %w", err)
	}

	fmt.Printf("Созданы файлы миграции:\n%s\n%s\n", upFilename, downFilename)
	return nil
}

// getNextVersion определяет номер следующей миграции на основе существующих файлов
func getNextVersion() (int, error) {
	// Проверка существования директории
	if _, err := os.Stat(migrationsDir); os.IsNotExist(err) {
		return 1, nil // Если директория не существует, начинаем с 1
	}

	files, err := os.ReadDir(migrationsDir)
	if err != nil {
		return 0, fmt.Errorf("не удалось прочитать директорию миграций: %w", err)
	}

	maxVersion := 0
	for _, file := range files {
		if file.IsDir() {
			continue
		}

		filename := file.Name()
		parts := strings.Split(filename, "_")
		if len(parts) < 2 {
			continue
		}

		versionStr := parts[0]
		version, err := strconv.Atoi(versionStr)
		if err == nil && version > maxVersion {
			maxVersion = version
		}
	}

	return maxVersion + 1, nil
}
