// cmd/api/main.go
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/SoySergo/backend/internal/app"
)

func main() {
	// Парсинг флагов командной строки
	configPath := flag.String("config", "", "путь к файлу конфигурации")
	flag.Parse()

	// Создание экземпляра приложения
	application, err := app.New(*configPath)
	if err != nil {
		fmt.Printf("Ошибка при инициализации приложения: %v\n", err)
		os.Exit(1)
	}

	// Запуск приложения
	if err := application.Run(); err != nil {
		fmt.Printf("Ошибка при выполнении приложения: %v\n", err)
		os.Exit(1)
	}
}
